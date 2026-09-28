package trigger

import "strings"

// EVENT_PROVIDER Webhook / 策略事件来源。
type EVENT_PROVIDER string

const (
	EVENT_PROVIDER_CUSTOM EVENT_PROVIDER = "custom"
	EVENT_PROVIDER_GITLAB EVENT_PROVIDER = "gitlab"
	EVENT_PROVIDER_GITHUB EVENT_PROVIDER = "github"
)

func (p EVENT_PROVIDER) String() string { return string(p) }

func (p EVENT_PROVIDER) Validate() error {
	switch p {
	case EVENT_PROVIDER_CUSTOM, EVENT_PROVIDER_GITLAB, EVENT_PROVIDER_GITHUB:
		return nil
	default:
		return errInvalid("event_provider", string(p))
	}
}

// EVENT_TYPE 主事件类型（custom 可为任意非空字符串）。
type EVENT_TYPE string

const (
	EVENT_TYPE_PUSH_REQUEST   EVENT_TYPE = "push_request"
	EVENT_TYPE_MERGE_REQUEST  EVENT_TYPE = "merge_request"
	EVENT_TYPE_ADD_TAG        EVENT_TYPE = "add_tag"
)

func (t EVENT_TYPE) String() string { return string(t) }

// SUB_EVENT_TYPE 子事件（如 MR open/merge）。
type SUB_EVENT_TYPE string

const (
	SUB_EVENT_MR_OPEN   SUB_EVENT_TYPE = "mr_open"
	SUB_EVENT_MR_UPDATE SUB_EVENT_TYPE = "mr_update"
	SUB_EVENT_MR_MERGE  SUB_EVENT_TYPE = "mr_merge"
	SUB_EVENT_MR_CLOSE  SUB_EVENT_TYPE = "mr_close"
)

func (t SUB_EVENT_TYPE) String() string { return string(t) }

// TRIGGER_TYPE 触发方式。
type TRIGGER_TYPE string

const (
	TRIGGER_TYPE_WEBHOOK TRIGGER_TYPE = "webhook"
	TRIGGER_TYPE_MANUAL  TRIGGER_TYPE = "manual"
	TRIGGER_TYPE_CRON    TRIGGER_TYPE = "cron"
)

func (t TRIGGER_TYPE) String() string { return string(t) }

// TRIGGER_RECORD_STATUS 触发记录状态。
type TRIGGER_RECORD_STATUS string

const (
	TRIGGER_RECORD_STATUS_RECEIVED   TRIGGER_RECORD_STATUS = "received"
	TRIGGER_RECORD_STATUS_MATCHED    TRIGGER_RECORD_STATUS = "matched"
	TRIGGER_RECORD_STATUS_UNMATCHED  TRIGGER_RECORD_STATUS = "unmatched"
	TRIGGER_RECORD_STATUS_DISPATCHED TRIGGER_RECORD_STATUS = "dispatched"
	TRIGGER_RECORD_STATUS_FAILED     TRIGGER_RECORD_STATUS = "failed"
	TRIGGER_RECORD_STATUS_SKIPPED    TRIGGER_RECORD_STATUS = "skipped"
)

func (s TRIGGER_RECORD_STATUS) String() string { return string(s) }

// EventParamDescription 事件注入参数说明（供前端/文档展示）。
type EventParamDescription struct {
	Name        string `json:"name" description:"名称"`
	Description string `json:"description,omitempty" description:"描述"`
	Example     string `json:"example,omitempty"`
}

// EventParams 各事件类型默认注入的流水线参数键说明。
var EventParams = map[EVENT_TYPE][]EventParamDescription{
	EVENT_TYPE_MERGE_REQUEST: {
		{Name: "git_branch", Description: "源分支", Example: "feature/x"},
		{Name: "mr_target_branch", Description: "目标分支", Example: "main"},
		{Name: "git_commit", Description: "源分支 tip SHA"},
		{Name: "base_ref", Description: "增量覆盖基线（MR base SHA 或 origin/<target>）", Example: "abc123"},
		{Name: "compare_ref", Description: "增量覆盖对比 tip", Example: "def456"},
		{Name: "pr_id", Description: "MR/PR 编号"},
		{Name: "app_id", Description: "应用 ID"},
	},
	EVENT_TYPE_PUSH_REQUEST: {
		{Name: "git_branch", Description: "推送分支", Example: "main"},
		{Name: "git_commit", Description: "提交 SHA", Example: "abc123"},
		{Name: "base_ref", Description: "增量覆盖基线（push before SHA）", Example: "abc000"},
		{Name: "compare_ref", Description: "增量覆盖对比 tip", Example: "abc123"},
		{Name: "repo_path", Description: "仓库路径", Example: "group/proj"},
		{Name: "app_id", Description: "应用 ID"},
	},
	EVENT_TYPE_ADD_TAG: {
		{Name: "git_tag", Description: "Tag 名", Example: "v1.0.0"},
		{Name: "git_commit", Description: "Tag 指向提交"},
		{Name: "app_id", Description: "应用 ID"},
	},
}

func errInvalid(field, value string) error {
	return &validationError{msg: field + " invalid: " + strings.TrimSpace(value)}
}

type validationError struct{ msg string }

func (e *validationError) Error() string { return e.msg }
