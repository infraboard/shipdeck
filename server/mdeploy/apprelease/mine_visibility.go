package apprelease

import "strings"

// MineVisibilityInput 个人待办可见性判断输入（纯逻辑，便于单测）。
type MineVisibilityInput struct {
	TicketStatus    APPROVAL_TICKET_STATUS
	HasApproverRole bool
	ReleaseCreator  string
	Operator        string
	ForbidSelf      bool
	AdminBypass     bool
}

// VisibleInMineInbox 当前用户是否应看到该 Ticket（mine=true）。
//
// 规则：须具备审批角色；pending 且禁自批时，发版单创建人不可见（超管 bypass 除外）。
func VisibleInMineInbox(in MineVisibilityInput) bool {
	if !in.HasApproverRole {
		return false
	}
	if in.TicketStatus != APPROVAL_TICKET_PENDING {
		return true
	}
	op := strings.TrimSpace(in.Operator)
	creator := strings.TrimSpace(in.ReleaseCreator)
	if in.ForbidSelf && op != "" && creator != "" && op == creator && !in.AdminBypass {
		return false
	}
	return true
}

// PaginateItems 对已过滤切片做内存分页（1-based page）。
func PaginateItems[T any](items []T, pageNumber, pageSize uint) (total int64, page []T) {
	total = int64(len(items))
	if pageSize == 0 {
		pageSize = 20
	}
	if pageNumber == 0 {
		pageNumber = 1
	}
	start := int((pageNumber - 1) * pageSize)
	if start >= len(items) {
		return total, items[:0]
	}
	end := start + int(pageSize)
	if end > len(items) {
		end = len(items)
	}
	return total, items[start:end]
}
