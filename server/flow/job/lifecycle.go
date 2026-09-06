package job

import (
	"fmt"
	"strings"
	"time"

	"github.com/infraboard/mcube/v2/exception"
)

// AllowedStatusTransitions Job 三态合法下一跳。
//
//	draft ──发布──► published ──废弃──► deprecated
//	  ▲                 │                    │
//	  └── 撤回编辑 ◄────┘                    │
//	                    ◄──── 恢复发布 ───────┘
var AllowedStatusTransitions = map[STATUS][]STATUS{
	STATUS_DRAFT:      {STATUS_PUBLISHED},
	STATUS_PUBLISHED:  {STATUS_DRAFT, STATUS_DEPRECATED},
	STATUS_DEPRECATED: {STATUS_PUBLISHED},
}

// NormalizeStatus 归一状态编码。
func NormalizeStatus(s STATUS) STATUS {
	return STATUS(strings.ToLower(strings.TrimSpace(string(s))))
}

func isValidStatus(s STATUS) bool {
	switch NormalizeStatus(s) {
	case STATUS_DRAFT, STATUS_PUBLISHED, STATUS_DEPRECATED:
		return true
	default:
		return false
	}
}

// CanTransitionStatus 是否允许 from → to（同状态视为允许）。
func CanTransitionStatus(from, to STATUS) bool {
	from = NormalizeStatus(from)
	to = NormalizeStatus(to)
	if from == "" || to == "" {
		return false
	}
	if from == to {
		return true
	}
	for _, next := range AllowedStatusTransitions[from] {
		if next == to {
			return true
		}
	}
	return false
}

// NextStatuses 返回合法下一跳（不含自身）。
func NextStatuses(from STATUS) []STATUS {
	from = NormalizeStatus(from)
	if from == "" {
		from = STATUS_DRAFT
	}
	out := AllowedStatusTransitions[from]
	if out == nil {
		return []STATUS{}
	}
	return append([]STATUS(nil), out...)
}

// ValidateStatusTransition 校验状态转移；发布进入 published 时要求 version。
func ValidateStatusTransition(from, to STATUS, version, changeDescribe string) error {
	from = NormalizeStatus(from)
	to = NormalizeStatus(to)
	if from == "" {
		from = STATUS_DRAFT
	}
	if !isValidStatus(to) {
		return exception.NewBadRequest("status 无效，可选: draft/published/deprecated")
	}
	if !CanTransitionStatus(from, to) {
		return exception.NewBadRequest(
			"非法状态转移: %s → %s（合法: draft↔published，published→deprecated，deprecated→published）",
			from, to,
		)
	}
	if from == to {
		return nil
	}
	if to == STATUS_PUBLISHED {
		if strings.TrimSpace(version) == "" {
			return exception.NewBadRequest("发布 Job 请填写 version")
		}
	}
	_ = changeDescribe
	return nil
}

// CanEditDefinition 仅草案可改定义。
func CanEditDefinition(s STATUS) bool {
	return NormalizeStatus(s) == STATUS_DRAFT || NormalizeStatus(s) == ""
}

// CanDeleteJob 已发布不可直接删除，需先撤回或废弃。
func CanDeleteJob(s STATUS) bool {
	st := NormalizeStatus(s)
	return st == STATUS_DRAFT || st == STATUS_DEPRECATED || st == ""
}

// CanUseInPipeline 流水线/定时调度仅可用已发布 Job。
func CanUseInPipeline(s STATUS) bool {
	return NormalizeStatus(s) == STATUS_PUBLISHED
}

// ApplyStatusChange 写入状态与发布元数据。
func ApplyStatusChange(ins *Job, to STATUS, version, changeDescribe, operator string) {
	if ins == nil {
		return
	}
	from := NormalizeStatus(ins.Status)
	to = NormalizeStatus(to)
	ins.Status = to
	ins.ChangeAt = time.Now().Unix()
	ins.ChangeBy = strings.TrimSpace(operator)
	if d := strings.TrimSpace(changeDescribe); d != "" {
		ins.ChangeDescribe = d
	} else {
		ins.ChangeDescribe = defaultChangeDescribe(from, to)
	}
	if to == STATUS_PUBLISHED {
		ins.Version = strings.TrimSpace(version)
	}
}

func defaultChangeDescribe(from, to STATUS) string {
	switch {
	case to == STATUS_PUBLISHED && from == STATUS_DRAFT:
		return "发布 Job"
	case to == STATUS_PUBLISHED && from == STATUS_DEPRECATED:
		return "恢复发布"
	case to == STATUS_DRAFT:
		return "撤回为草案以便编辑"
	case to == STATUS_DEPRECATED:
		return "废弃 Job"
	default:
		return fmt.Sprintf("%s → %s", from, to)
	}
}

// StatusLabel 中文文案（服务端消息用）。
func StatusLabel(s STATUS) string {
	switch NormalizeStatus(s) {
	case STATUS_DRAFT:
		return "草案"
	case STATUS_PUBLISHED:
		return "已发布"
	case STATUS_DEPRECATED:
		return "已废弃"
	default:
		return string(s)
	}
}

// StatusChangeEventType 按状态转移映射更可读的事件类型。
func StatusChangeEventType(from, to STATUS) string {
	from = NormalizeStatus(from)
	to = NormalizeStatus(to)
	switch to {
	case STATUS_PUBLISHED:
		return "job.published"
	case STATUS_DRAFT:
		return "job.withdrawn"
	case STATUS_DEPRECATED:
		return "job.deprecated"
	default:
		return "job.status_changed"
	}
}

// StatusChangeEventMessage 操作记录主文案（发布 / 撤回 / 废弃）。
func StatusChangeEventMessage(from, to STATUS, changeDescribe string) string {
	from = NormalizeStatus(from)
	to = NormalizeStatus(to)
	var action string
	switch {
	case to == STATUS_PUBLISHED && from == STATUS_DRAFT:
		action = "发布 Job"
	case to == STATUS_PUBLISHED && from == STATUS_DEPRECATED:
		action = "恢复发布 Job"
	case to == STATUS_DRAFT:
		action = "撤回 Job"
	case to == STATUS_DEPRECATED:
		action = "废弃 Job"
	default:
		action = "变更 Job 状态"
	}
	msg := fmt.Sprintf("%s：%s → %s", action, StatusLabel(from), StatusLabel(to))
	if d := strings.TrimSpace(changeDescribe); d != "" {
		msg = fmt.Sprintf("%s（%s）", msg, d)
	}
	return msg
}
