package releasesession

import (
	"fmt"
	"sort"
	"strings"
)

// GRAY_LINK_ISSUE 灰度链路不变量不满足的类型。
//
// 灰度能不能测，取决于"路由 + 插件 + 上游实例 + 标记"是否一致。
// 现状是没有任何一处做过这项对账，于是用户看到的现象是"白名单配了没用/必然 502"，
// 却无法判断该修什么（真实案例：白名单已生效，/version 仍 502）。
type GRAY_LINK_ISSUE string

const (
	// GRAY_ISSUE_ROUTE_WITHOUT_ADMIT 入口路由没挂 admit 插件 ⇒ 白名单永不被求值。
	GRAY_ISSUE_ROUTE_WITHOUT_ADMIT GRAY_LINK_ISSUE = "route_without_admit"
	// GRAY_ISSUE_MISSING_GRAY_ROUTE 服务没有 -gray 路由 ⇒ 命中也不分流。
	GRAY_ISSUE_MISSING_GRAY_ROUTE GRAY_LINK_ISSUE = "missing_gray_route"
	// GRAY_ISSUE_TAG_MISMATCH 发版单内各会话的标记不一致 ⇒ 各服务各走各的，串不成链路。
	GRAY_ISSUE_TAG_MISMATCH GRAY_LINK_ISSUE = "tag_mismatch"
	// GRAY_ISSUE_GRAY_UPSTREAM_EMPTY 灰度槽上游没有就绪实例 ⇒ 灰度请求 502。
	GRAY_ISSUE_GRAY_UPSTREAM_EMPTY GRAY_LINK_ISSUE = "gray_upstream_empty"
	// GRAY_ISSUE_SERVING_UPSTREAM_EMPTY 正式槽上游没有就绪实例 ⇒ 非灰度流量 502。
	GRAY_ISSUE_SERVING_UPSTREAM_EMPTY GRAY_LINK_ISSUE = "serving_upstream_empty"
	// GRAY_ISSUE_WHITELIST_NOT_SHARED 名单不是发版单级统一 ⇒ 同名 uid 在不同服务命中不一致。
	GRAY_ISSUE_WHITELIST_NOT_SHARED GRAY_LINK_ISSUE = "whitelist_not_shared"
	// GRAY_ISSUE_MISSING_MANAGED_LABELS 灰度资源缺少平台托管标签。
	//
	// 真实事故：我手工建的灰度上游没带 `managed-by=mdeploy`，
	// 平台判定"不属于 mdeploy"而拒绝使用 ⇒ 同步失败、白名单永远不生效。
	// 平台自己创建时一定会带标签 —— 所以"缺标签"就是"资源不是平台建的"的可靠信号。
	GRAY_ISSUE_MISSING_MANAGED_LABELS GRAY_LINK_ISSUE = "missing_managed_labels"
	// GRAY_ISSUE_MISSING_GATEWAY_REF 槽的流量绑定缺 gateway_ref ⇒ 解析不出 APISIX 路由。
	//
	// 真实事故：灰度槽的 binding 没有 gateway_ref（也没有 lane_id），
	// `RouteID()` 直接报 "APISIX route id is empty" ⇒ 永远选不中灰度槽。
	GRAY_ISSUE_MISSING_GATEWAY_REF GRAY_LINK_ISSUE = "missing_gateway_ref"
	// GRAY_ISSUE_SLOT_NOT_REACHABLE 灰度槽对网关不可达 ⇒ 平台建不出灰度上游/路由。
	//
	// 真实案例：灰度槽 Service 是 ClusterIP，而网关跑在**集群外** ——
	// 平台拿不到可达地址，于是只建出了 Pod，灰度上游与 `-gray` 路由根本没建，
	// 结果就是"白名单配了也没用，测试必然 502"。
	GRAY_ISSUE_SLOT_NOT_REACHABLE GRAY_LINK_ISSUE = "gray_slot_not_reachable"
)

// GrayRoute 一条网关路由的观测（只保留判定需要的字段）。
type GrayRoute struct {
	Id       string
	Service  string
	HasAdmit bool   // 是否挂了 admit 插件（白名单求值入口）
	IsGray   bool   // 是否是 -gray 路由
	MatchTag string // -gray 路由匹配的 release tag（非 gray 路由为空）
	// ManagedByMdeploy 是否带平台托管标签（缺它说明这条资源不是平台建的）。
	ManagedByMdeploy bool
}

// GrayUpstream 上游观测。
type GrayUpstream struct {
	Service    string
	Gray       bool
	ReadyNodes int // 权重>0 且实例就绪的节点数
}

// GraySlotReachability 灰度槽对网关的可达性观测。
type GraySlotReachability struct {
	Service string
	// Kind 槽的 Service 类型（cluster_ip / node_port / load_balancer）。
	Kind string
	// ExternallyReachable 网关能否到达它（NodePort/LoadBalancer 可达；
	// ClusterIP 仅在**网关位于集群内**时可达）。
	ExternallyReachable bool
	// GatewayRef 该槽流量绑定里的 gateway_ref（解析 APISIX 路由用；空则解析不出）。
	GatewayRef string
}

// GrayLinkInput 自检输入：**全部来自观测**，便于单测与回放。
type GrayLinkInput struct {
	// ReleaseTag 本发版单的统一标记（期望所有服务都用它）。
	ReleaseTag string
	// SessionTags 本发版单内各会话实际使用的标记。
	SessionTags []string
	// Services 本次被灰度覆盖的服务。
	Services []string
	// Routes / Upstreams 网关侧观测。
	Routes    []GrayRoute
	Upstreams []GrayUpstream
	// ServingEmptyAllowed 本阶段是否允许正式槽为空（首次发布 = 允许）。
	ServingEmptyAllowed bool
	// WhitelistShared 名单是否已提到发版单级统一。
	WhitelistShared bool
	// GatewayOutsideCluster 网关是否部署在集群外（决定灰度槽必须外部可达）。
	GatewayOutsideCluster bool
	// Slots 灰度槽可达性观测。
	Slots []GraySlotReachability
}

// GrayLinkFinding 一条自检结论。
type GrayLinkFinding struct {
	Issue   GRAY_LINK_ISSUE
	Service string
	Detail  string
	// Fatal 是否阻断"灰度可测"。
	Fatal bool
	// Expected 是否属于阶段预期（例如首次发布时正式槽为空）。
	Expected bool
}

// EvaluateGrayLink 判定灰度链路是否可测（纯函数）。
//
// 设计要点：**把 502 分类**。"灰度槽不可达"是真故障，
// "正式槽 0 副本"在首次发布阶段是预期 —— 两者必须给出不同结论，
// 否则用户无法判断该不该处理（真实困惑："灰度白名单配了为啥还是 502"）。
func EvaluateGrayLink(in GrayLinkInput) []GrayLinkFinding {
	out := []GrayLinkFinding{}

	// I3/I6：标记与名单必须发版单级统一
	tag := strings.TrimSpace(in.ReleaseTag)
	for _, t := range in.SessionTags {
		if strings.TrimSpace(t) != tag {
			out = append(out, GrayLinkFinding{
				Issue: GRAY_ISSUE_TAG_MISMATCH, Fatal: true,
				Detail: fmt.Sprintf("会话标记 %q 与发版单统一标记 %q 不一致：各服务各走各的，串不成链路", strings.TrimSpace(t), tag),
			})
		}
	}
	if !in.WhitelistShared {
		out = append(out, GrayLinkFinding{
			Issue: GRAY_ISSUE_WHITELIST_NOT_SHARED, Fatal: true,
			Detail: "名单仍是按服务各配一份：同一个 uid 在不同服务可能命中不一致，无法做全链路灰度",
		})
	}

	for _, svc := range in.Services {
		svc = strings.TrimSpace(svc)
		// I1：该服务的**每条入口路由**都必须有 admit 插件
		var entryRoutes, grayRoutes int
		for _, r := range in.Routes {
			if strings.TrimSpace(r.Service) != svc {
				continue
			}
			if r.IsGray {
				grayRoutes++
				if strings.TrimSpace(r.MatchTag) != tag {
					out = append(out, GrayLinkFinding{
						Issue: GRAY_ISSUE_TAG_MISMATCH, Service: svc, Fatal: true,
						Detail: fmt.Sprintf("灰度白名单路由 %s 匹配的标记是 %q，不是发版单统一标记 %q", r.Id, r.MatchTag, tag),
					})
				}
				continue
			}
			entryRoutes++
			if !r.HasAdmit {
				out = append(out, GrayLinkFinding{
					Issue: GRAY_ISSUE_ROUTE_WITHOUT_ADMIT, Service: svc, Fatal: true,
					Detail: fmt.Sprintf("入口路由 %s 没挂 admit 插件：白名单不会被求值，灰度分流不会生效", r.Id),
				})
			}
		}
		// I2：必须有灰度路由
		if grayRoutes == 0 {
			out = append(out, GrayLinkFinding{
				Issue: GRAY_ISSUE_MISSING_GRAY_ROUTE, Service: svc, Fatal: true,
				Detail: fmt.Sprintf("服务 %s 没有灰度白名单路由：即使命中白名单也无处分流", svc),
			})
		}
	}

	// I8：资源齐备性 —— 灰度资源必须是平台托管、且槽的绑定能解析出路由
	for _, r := range in.Routes {
		if r.IsGray && !r.ManagedByMdeploy {
			out = append(out, GrayLinkFinding{
				Issue: GRAY_ISSUE_MISSING_MANAGED_LABELS, Service: strings.TrimSpace(r.Service), Fatal: true,
				Detail: fmt.Sprintf("灰度白名单路由 %s 缺少平台托管标签：平台会判定它「不属于 mdeploy」而拒绝使用（这条资源不是平台建的）", r.Id),
			})
		}
	}
	for _, slot := range in.Slots {
		if strings.TrimSpace(slot.GatewayRef) == "" {
			out = append(out, GrayLinkFinding{
				Issue: GRAY_ISSUE_MISSING_GATEWAY_REF, Service: strings.TrimSpace(slot.Service), Fatal: true,
				Detail: fmt.Sprintf("灰度槽「%s」的流量绑定缺 gateway_ref（也没有 lane_id）：平台解析不出 APISIX 路由，永远选不中灰度槽", strings.TrimSpace(slot.Service)),
			})
		}
	}

	// I7：灰度槽必须对网关可达（否则平台连上游/路由都建不出来）
	for _, slot := range in.Slots {
		if slot.ExternallyReachable {
			continue
		}
		detail := fmt.Sprintf("灰度槽「%s」对网关不可达（Service 类型 %s）", strings.TrimSpace(slot.Service), strings.TrimSpace(slot.Kind))
		if in.GatewayOutsideCluster {
			detail += "：网关在集群外，ClusterIP 不可达 ⇒ 平台建不出灰度白名单上游与 `-gray` 路由，灰度白名单测试必然 502"
		} else {
			detail += "：请检查槽的暴露方式与网络策略"
		}
		out = append(out, GrayLinkFinding{
			Issue: GRAY_ISSUE_SLOT_NOT_REACHABLE, Service: strings.TrimSpace(slot.Service), Fatal: true, Detail: detail,
		})
	}

	// I4/I5：上游实例
	for _, u := range in.Upstreams {
		switch {
		case u.Gray && u.ReadyNodes == 0:
			out = append(out, GrayLinkFinding{
				Issue: GRAY_ISSUE_GRAY_UPSTREAM_EMPTY, Service: u.Service, Fatal: true,
				Detail: "灰度槽上游没有就绪实例：灰度请求会 502（真故障）",
			})
		case !u.Gray && u.ReadyNodes == 0:
			out = append(out, GrayLinkFinding{
				Issue:    GRAY_ISSUE_SERVING_UPSTREAM_EMPTY,
				Service:  u.Service,
				Fatal:    !in.ServingEmptyAllowed,
				Expected: in.ServingEmptyAllowed,
				Detail: fmt.Sprintf("正式槽上游没有就绪实例：非灰度流量会 502（%s）",
					expectedText(in.ServingEmptyAllowed)),
			})
		}
	}

	sort.SliceStable(out, func(i, j int) bool {
		if out[i].Service != out[j].Service {
			return out[i].Service < out[j].Service
		}
		return out[i].Issue < out[j].Issue
	})
	return out
}

func expectedText(allowed bool) string {
	if allowed {
		return "本阶段属预期，不影响灰度白名单链路结论"
	}
	return "本阶段不允许，属故障"
}

// GrayLinkReady 是否满足"灰度可测"（无 fatal 结论）。
func GrayLinkReady(findings []GrayLinkFinding) bool {
	for _, f := range findings {
		if f.Fatal {
			return false
		}
	}
	return true
}
