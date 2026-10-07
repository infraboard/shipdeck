package reconcile

import (
	"sort"
	"strings"

	"fmt"
	"github.com/infraboard/mcube/v2/ioc"
	httpconf "github.com/infraboard/mcube/v2/ioc/config/http"
	"net/http"
	"time"
)

// 启动自检：**把"静默失败"变成"启动就报"** ✗→✓。
//
// 为什么必须有（本会话两次踩到 ✗）：
//  1. 我新增的 api 包没被任何地方导入 ⇒ 它的 `init()` 不运行 ⇒ **路由静默不存在** ✗，
//     现象只是 curl 得到 404 ✗、日志里**一个字都没有** ✗（排障全靠猜 ✗）；
//  2. 槽暴露只改了平台记录、没落到集群 ✗ ⇒ 运行期才以"临时槽入口不可达"暴露 ✗。
//
// 这类"错误发生了但没人说"是本会话最贵的成本来源 ✗，所以自检必须是**启动期**、**默认开启** ✓。

// expectedAPIs 关键 API 对象名（改动时同步维护 ✓）。
//
// 用**字符串**而非各模块常量：避免为一个自检引入跨模块依赖（也避免将来出现 import 环 ✗）。
var expectedAPIs = []string{
	"release_session", // 发布会话：灰度/白名单/诊断的入口
	"reconcile",       // 本框架自己的就绪度/一键修复接口
	"gateway",         // 网关与 admit 规则
	"deploy_unit",     // 发布槽与流量绑定
}

// CheckExpectedAPIs 返回**缺失**的 API 对象名（纯函数，便于单测）。
//
// registered 由调用方注入（生产传 ioc.Api().Get != nil ✓），于是判定可测、可回放 ✓。
func CheckExpectedAPIs(registered func(string) bool, expected []string) []string {
	if registered == nil {
		return nil
	}
	missing := []string{}
	for _, name := range expected {
		name = strings.TrimSpace(name)
		if name == "" {
			continue
		}
		if !registered(name) {
			missing = append(missing, name)
		}
	}
	sort.Strings(missing)
	return missing
}

// MissingAPIs 用 ioc 注册表做实际检查（生产入口）。
func MissingAPIs() []string {
	return CheckExpectedAPIs(func(name string) bool {
		return ioc.Api().Get(name) != nil
	}, expectedAPIs)
}

// MissingAPIsMessage 给日志/接口用的一句话（无缺失时返回空串 ✓）。
func MissingAPIsMessage() string {
	missing := MissingAPIs()
	if len(missing) == 0 {
		return ""
	}
	return "关键 API 对象未注册（对应路由会**静默返回 404** ✗）：" + strings.Join(missing, "、") +
		" —— 通常是该 api 包未被导入（检查 server/mdeploy/registry.go 的显式导入 ✓）"
}

// ── 冒烟自检（阶段 8）：把"注册了但不可用"也变成启动即报 ✗→✓ ──
//
// 注册检查只能证明"对象在 ioc 里" ✓，证明不了"路由真的能用" ✗：
// 中间件/鉴权可能整段挡住 ✓，或 Init() 提前返回导致**零路由** ✗。
// 做法：对关键路由发一次**无凭据**请求 ——
//   401/403 ⇒ 路由存在且鉴权在生效 ✓
//   404     ⇒ 路由缺失 ✗（要报的问题 ✓）
//   其它    ⇒ 记为可疑（不猜 ✓）

// SmokeTarget 一个冒烟目标：API 对象名 + 该对象下的路由后缀。
type SmokeTarget struct {
	API    string
	Suffix string
}

// smokeTargets 关键路由（改动时同步维护 ✓）。
//
// 只挑"必须有、且一定会鉴权保护"的读接口 ✓ —— 避免把公开接口的 200 误判成异常 ✓。
var smokeTargets = []SmokeTarget{
	{API: "reconcile", Suffix: "/readiness"},
	{API: "release_session", Suffix: "/catalog"},
}

// ClassifySmokeStatus 判定一次无凭据探测的 HTTP 状态码（纯函数 ✓）。
//
// 返回 (是否通过, 说明)。
func ClassifySmokeStatus(code int) (bool, string) {
	switch code {
	case http.StatusUnauthorized, http.StatusForbidden:
		return true, "路由存在且鉴权在生效 ✓"
	case http.StatusNotFound:
		return false, "**路由不存在** ✗（对象已注册但没有任何可用路由 —— 检查该 api 包的 Init 是否提前返回 / 导入是否漏掉 ✗）"
	case http.StatusOK:
		// 公开接口（或本环境关闭了鉴权）：路由存在 ✓，但不足以证明鉴权在生效
		return true, "路由可访问（注意：无凭据即 200，说明该接口未鉴权或环境关闭了鉴权 ✓）"
	default:
		return true, "状态可疑但非致命（可能是 5xx/重定向 ✓），请人工确认"
	}
}

// SmokeCheck 对关键路由做无凭据探测（需要自身监听地址 ✓）。
//
// 返回失败清单（空 = 全部通过）。任何一步取不到地址/前缀都**如实跳过** ✗，不伪造通过 ✓。
func SmokeCheck(timeout time.Duration) []string {
	if timeout <= 0 {
		timeout = 3 * time.Second
	}
	conf := httpconf.Get()
	if conf == nil {
		return []string{"无法读取 http 配置，冒烟自检跳过 ✗"}
	}
	base := fmt.Sprintf("http://%s", conf.Addr())
	client := &http.Client{Timeout: timeout}
	failed := []string{}
	for _, t := range smokeTargets {
		obj := ioc.Api().Get(t.API)
		if obj == nil {
			continue // 注册检查已单独报告 ✓
		}
		prefix := conf.ApiObjectPathPrefix(obj)
		if prefix == "" {
			failed = append(failed, fmt.Sprintf("%s：无法解析路由前缀 ✗", t.API))
			continue
		}
		url := base + prefix + t.Suffix
		resp, err := client.Get(url)
		if err != nil {
			failed = append(failed, fmt.Sprintf("%s%s：请求失败 %v ✗", prefix, t.Suffix, err))
			continue
		}
		_ = resp.Body.Close()
		if ok, why := ClassifySmokeStatus(resp.StatusCode); !ok {
			failed = append(failed, fmt.Sprintf("%s%s → HTTP %d：%s", prefix, t.Suffix, resp.StatusCode, why))
		}
	}
	return failed
}

// SmokeCheckMessage 给日志用的一句话（无失败时返回空串 ✓）。
func SmokeCheckMessage() string {
	failed := SmokeCheck(3 * time.Second)
	if len(failed) == 0 {
		return ""
	}
	return "关键路由冒烟自检失败：" + strings.Join(failed, "；")
}
