package apprelease

import "fmt"

// FullLinkTrafficText 发版单上的全链路放量摘要。只读：切流和调权重仍在会话 / 工作台。
// 金丝雀以成员最低权重判断是否到 100%。蓝绿和灰度以是否已切到主流量槽判断。
func FullLinkTrafficText(programStatus, sessionType string, members []MemberExecutionView) string {
	body := trafficBody(sessionType, members)
	switch programStatus {
	case "completed":
		return joinTraffic("已办结", body)
	case "cancelled":
		return joinTraffic("已取消", body)
	case "failed":
		return joinTraffic("已失败", body)
	default:
		return body
	}
}

func joinTraffic(head, body string) string {
	if body == "" {
		return head
	}
	return head + " · " + body
}

func trafficBody(sessionType string, members []MemberExecutionView) string {
	switch sessionType {
	case "canary":
		return canaryTraffic(members)
	case "blue_green", "gray":
		return slotTraffic(members)
	default:
		return ""
	}
}

func canaryTraffic(members []MemberExecutionView) string {
	open := activeMembers(members)
	if len(members) == 0 || len(open) == 0 {
		if len(members) > 0 {
			return "会话已取消"
		}
		return "尚未放量"
	}
	minWeight := 100
	for _, m := range open {
		if m.SessionId == "" {
			return "还有服务没开会话"
		}
		if m.CanaryWeight < minWeight {
			minWeight = m.CanaryWeight
		}
	}
	if minWeight >= 100 {
		return "已切全量"
	}
	return fmt.Sprintf("尚未切全量，最低权重 %d%%", minWeight)
}

func slotTraffic(members []MemberExecutionView) string {
	open := activeMembers(members)
	if len(members) == 0 || len(open) == 0 {
		if len(members) > 0 {
			return "会话已取消"
		}
		return "尚未放量"
	}
	for _, m := range open {
		if m.SessionId == "" {
			return "还有服务没开会话"
		}
		if m.ActiveSlotRole == "" {
			return "尚未切流"
		}
	}
	return "已切流"
}

func activeMembers(members []MemberExecutionView) []MemberExecutionView {
	out := make([]MemberExecutionView, 0, len(members))
	for _, m := range members {
		if m.SessionStatus == "cancelled" {
			continue
		}
		out = append(out, m)
	}
	return out
}
