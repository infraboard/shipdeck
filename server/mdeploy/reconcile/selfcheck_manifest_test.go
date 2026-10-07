package reconcile

import (
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"
)

// nonCriticalAPIs 已确认**不需要**纳入启动自检的 API（每条都写清原因 ✓）。
//
// 说明：本检查刻意**只覆盖 mdeploy 自检清单里的条目** ✓（见下面注释），
// 平台其余 ~40 个 API 对象不在此清单内 —— 过宽的检查会变成噪声 ✗（阶段 10 实测教训 ✓）。
// 目前为空 ✓ —— 曾经的 `apidoc` 条目被本检查自己抓到并删除 ✗→✓：
// 那是我在 v1 设计时**臆想**的名字（真实对象名来自常量 `mcubeapidoc.AppName` ✗，
// 源码里根本没有 `"apidoc"` 这个字面量 ✓）⇒ 正是本检查要防的"清单里混进未经验证的条目" ✓。
var nonCriticalAPIs = map[string]string{}

// 清单防腐烂（收窄版 ✓）。
//
// 教训（阶段 10 的第一版 ✗）：我最初想"要求**所有**注册的 API 都被归类" ✓，
// 实测发现平台有 ~40 个 API 对象、且多数 `Name()` 返回**常量**（正则解析不出 ✗）⇒
// 该检查会变成一张巨大的、跨越多个职责域的清单 ✗ —— **过宽的检查等于噪声** ✗（同源教训第三次 ✗）。
//
// 收窄为**真正有价值的那个方向**：清单里的每一条**必须仍然存在** ✓
// —— 它能抓到"对象被删/改名但清单没同步" ✗（这才是清单腐烂 ✗），且零噪声 ✓。
func TestSelfCheckManifestHasNoStaleEntries(t *testing.T) {
	root := filepath.Join("..", "..", "..")
	if _, err := os.Stat(filepath.Join(root, "server")); err != nil {
		t.Skipf("找不到仓库根（%s）：跳过清单检查 ✓", root)
	}

	// 把 server/ 下所有 .go 源码读成一个大字符串（够用的"存在性"检查 ✓）。
	//
	// **必须排除清单自己所在的包** ✗→✓：第一版没排除 ⇒ 假条目在清单文件里就能被"找到" ✗
	// ⇒ 检查**永远通过**（空洞 ✗）—— 反向验证（注入一条不存在的项）当场抓到 ✓。
	// 这正是本会话反复出现的"看起来绿、其实什么都没证明" ✗。
	manifestDir := filepath.Join(root, "server", "mdeploy", "reconcile")
	var sb strings.Builder
	err := filepath.Walk(filepath.Join(root, "server"), func(p string, info os.FileInfo, err error) error {
		if err != nil || info.IsDir() || !strings.HasSuffix(p, ".go") {
			return nil
		}
		// 只排除**清单文件自己**与测试文件 ✗→✓：
		// 第一版排除了整个包 ⇒ 把 api/api.go（`"reconcile"` 名字的所在 ✓）也排除 ✗
		// ⇒ 真条目被误判为"腐烂" ✓（反向验证又抓到一次 ✓）。
		base := filepath.Base(p)
		if strings.HasPrefix(p, manifestDir) && (base == "selfcheck.go" || strings.HasSuffix(base, "_test.go")) {
			return nil
		}
		if b, rerr := os.ReadFile(p); rerr == nil {
			sb.Write(b)
			sb.WriteString("\n")
		}
		return nil
	})
	if err != nil {
		t.Fatalf("遍历失败: %v", err)
	}
	all := sb.String()
	if len(all) < 1000 {
		t.Skip("源码读取异常（内容过少）⇒ 跳过而非误报 ✓")
	}

	names := append([]string{}, expectedAPIs...)
	for n := range nonCriticalAPIs {
		names = append(names, n)
	}
	sort.Strings(names)

	stale := []string{}
	for _, n := range names {
		if n == "" {
			continue
		}
		// 名字必须在源码里以**字符串字面量**出现过（ioc 对象名就是它 ✓）
		if !strings.Contains(all, `"`+n+`"`) {
			stale = append(stale, n)
		}
	}
	if len(stale) > 0 {
		t.Fatalf("自检清单里有**已不存在**的条目（清单腐烂 ✗，请同步或删除）：\n  %s",
			strings.Join(stale, "\n  "))
	}
	// 反向提示：关键清单不应为空（空了等于自检失效 ✗）
	if len(expectedAPIs) == 0 {
		t.Fatal("expectedAPIs 为空 ⇒ 启动自检会形同虚设 ✗")
	}
}
