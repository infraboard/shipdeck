package releaseprogram

import (
	"fmt"
	"strings"

	"github.com/infraboard/mcube/v2/exception"
)

func ComputeOrderBlock(members []ProgramMemberProgress, target ProgramMemberProgress) (blocked bool, reason string) {
	if target.Order <= 0 {
		return false, ""
	}
	for _, m := range members {
		if m.Order <= 0 || m.Order >= target.Order {
			continue
		}
		if memberNeedsVerification(m) {
			return true, fmt.Sprintf("顺序 %d 的成员需先完成验证", m.Order)
		}
	}
	return false, ""
}

func memberNeedsVerification(m ProgramMemberProgress) bool {
	if m.Verified {
		return false
	}
	if m.MemberStatus == MEMBER_STATUS_CANCELLED {
		return false
	}
	return true
}

func ComputeCompleteBlockReason(members []ProgramMemberProgress, force bool, entryConfigured, entrySynced bool) string {
	if force {
		return ""
	}
	for _, m := range members {
		if m.MemberStatus == MEMBER_STATUS_FAILED {
			return fmt.Sprintf("成员 %s/%s 已失败，请先处理失败会话或取消全链路", m.ServiceId, m.LaneId)
		}
	}
	var pending []string
	for _, m := range members {
		if m.MemberStatus == MEMBER_STATUS_CANCELLED {
			continue
		}
		if !m.Verified {
			pending = append(pending, fmt.Sprintf("%s/%s", m.ServiceId, m.LaneId))
		}
	}
	if len(pending) > 0 {
		if len(pending) == 1 {
			return fmt.Sprintf("成员 %s 尚未验证，请先在发布会话内完成验证", pending[0])
		}
		return fmt.Sprintf("仍有 %d 个成员未验证，请先在各发布会话内完成验证", len(pending))
	}
	// 全员已验证：办结前要求入口至少同步过一次染色（force 可跳过）
	if entryConfigured && !entrySynced {
		return "入口网关尚未注入染色，请先点「同步入口染色」后再办结（或强制办结）"
	}
	return ""
}

// ComputeMemberNextHint 矩阵「建议下一步」软指引。
func ComputeMemberNextHint(m ProgramMemberProgress, isEntry bool) string {
	if m.OrderBlocked {
		if m.OrderBlockReason != "" {
			return m.OrderBlockReason
		}
		return "等待前置顺序成员验证"
	}
	switch m.MemberStatus {
	case MEMBER_STATUS_PENDING:
		return "等待创建发布会话"
	case MEMBER_STATUS_COMPLETED:
		return "已办结"
	case MEMBER_STATUS_FAILED:
		return "会话失败，请打开会话处理或取消全链路"
	case MEMBER_STATUS_CANCELLED:
		return "已取消"
	case MEMBER_STATUS_VERIFIED:
		if isEntry && !m.GatewayTagSynced {
			return "入口：同步网关染色后可办结全链路"
		}
		return "已验证，等待办结全链路"
	default:
		if !m.Verified {
			return "打开发布会话：部署 → 切流 → 验证"
		}
		return "继续推进发布会话"
	}
}

func ValidateEntryMember(entryServiceID, entryLaneID string, members []ProgramMemberSpec) error {
	entryServiceID = strings.TrimSpace(entryServiceID)
	entryLaneID = strings.TrimSpace(entryLaneID)
	if entryServiceID == "" && entryLaneID == "" {
		return nil
	}
	if entryServiceID == "" || entryLaneID == "" {
		return exception.NewBadRequest("entry_service_id and entry_lane_id must be set together")
	}
	for _, m := range members {
		if m.ServiceId == entryServiceID && m.LaneId == entryLaneID {
			return nil
		}
	}
	return exception.NewBadRequest("entry member must exist in members list")
}

func FindEntrySessionID(program *ReleaseProgram) string {
	if program == nil {
		return ""
	}
	entryServiceID := strings.TrimSpace(program.EntryServiceId)
	entryLaneID := strings.TrimSpace(program.EntryLaneId)
	if entryServiceID == "" || entryLaneID == "" {
		return ""
	}
	for _, m := range program.Members {
		if m.ServiceId == entryServiceID && m.LaneId == entryLaneID {
			return strings.TrimSpace(m.SessionId)
		}
	}
	return ""
}

func EntryGatewaySynced(program *ReleaseProgram, members []ProgramMemberProgress) bool {
	if program == nil || strings.TrimSpace(program.EntryServiceId) == "" {
		return false
	}
	for _, m := range members {
		if m.ServiceId == program.EntryServiceId && m.LaneId == program.EntryLaneId {
			return m.GatewayTagSynced
		}
	}
	return false
}
