package executor

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

// 结构性守卫：**执行器里不得再出现 k8s 策略字面量**。
//
// 为什么需要（真实代价 ✓）：本仓库曾把"平台策略 → k8s 策略"写在**三处** ——
// `manifest.go` 与 `deployment.go` 各一份"单副本 ⇒ Recreate"的默认值 ✗，
// 执行器里两份**显式**映射 ✗ —— 而唯一真正执行的是那份显式映射 ✗
// ⇒ 同一规则改两处都不生效 ✗，定位花了 5 轮 ✓。
//
// 现在策略判定收口在 `kube.ResolveDeploymentStrategyType`（唯一一处 ✓），
// 执行器只允许在 `k8sStrategyHint` 里表达"平台显式要求" ✓。
// 这条守卫的作用：**将来有人在执行器别处再写第三份策略字面量时，用例直接失败** ✓。
func TestExecutorHasNoStrayK8sStrategyLiterals(t *testing.T) {
	violations := scanStrategyLiterals(t, ".")
	if len(violations) > 0 {
		t.Fatalf("执行器里只允许 `k8sStrategyHint` 出现 k8s 策略字面量（策略判定统一走 kube.ResolveDeploymentStrategyType ✓）；"+
			"以下位置违规 ✗：\n  %s", strings.Join(violations, "\n  "))
	}
}

// 守卫自身的反例验证：喂一份"违规"源码，必须能报出来 ✓。
// 没有这条，守卫可能是个永远绿的假断言 ✗（纪律：守卫要用反例验证过 ✓）。
func TestStrategyLiteralGuardDetectsViolation(t *testing.T) {
	dir := t.TempDir()
	bad := `package executor

import appsv1 "k8s.io/api/apps/v1"

func strategy() appsv1.DeploymentStrategyType {
	return appsv1.RollingUpdateDeploymentStrategyType
}
`
	if err := os.WriteFile(filepath.Join(dir, "bad.go"), []byte(bad), 0o600); err != nil {
		t.Fatalf("write temp: %v", err)
	}
	if got := scanStrategyLiterals(t, dir); len(got) == 0 {
		t.Fatal("守卫没抓到显式策略字面量 ⇒ 守卫无效（写了个永远绿的断言 ✗）")
	}
}

// scanStrategyLiterals 扫描目录下**非测试**的 .go 文件：
// 除 `k8sStrategyHint` 函数体外，任何 k8s 策略字面量都算违规。
func scanStrategyLiterals(t *testing.T, dir string) []string {
	t.Helper()
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("read dir %s: %v", dir, err)
	}
	var out []string
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".go") || strings.HasSuffix(e.Name(), "_test.go") {
			continue
		}
		path := filepath.Join(dir, e.Name())
		raw, err := os.ReadFile(path)
		if err != nil {
			t.Fatalf("read %s: %v", path, err)
		}
		lines := strings.Split(string(raw), "\n")
		allowed := allowedLiteralLines(lines)
		for i, line := range lines {
			if allowed[i] {
				continue
			}
			if strings.Contains(line, "appsv1.RecreateDeploymentStrategyType") ||
				strings.Contains(line, "appsv1.RollingUpdateDeploymentStrategyType") {
				out = append(out, path+":"+strconv.Itoa(i+1)+": "+strings.TrimSpace(line))
			}
		}
	}
	return out
}

// allowedLiteralLines 标出 `k8sStrategyHint` 函数体所在的行（那"唯一一处映射" ✓）。
func allowedLiteralLines(lines []string) map[int]bool {
	allowed := map[int]bool{}
	inFn := false
	depth := 0
	for i, line := range lines {
		if !inFn && strings.Contains(line, "func k8sStrategyHint(") {
			inFn = true
		}
		if !inFn {
			continue
		}
		allowed[i] = true
		depth += strings.Count(line, "{") - strings.Count(line, "}")
		if depth <= 0 {
			inFn = false
		}
	}
	return allowed
}
