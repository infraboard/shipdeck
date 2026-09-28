package trigger

import (
	"context"
	"strings"
)

// ExtractedEvent HTTP Webhook 解析后的规范化事件。
type ExtractedEvent struct {
	Provider  EVENT_PROVIDER `json:"event_provider" description:"事件提供方"`
	EventType EVENT_TYPE     `json:"event_type" description:"事件类型"`
	SubEvent  SUB_EVENT_TYPE `json:"sub_event,omitempty"`
	RepoPath  string         `json:"repo_path,omitempty"`
	AppId     string         `json:"app_id,omitempty"`
	AppName   string         `json:"app_name,omitempty"`
	// Service*：按 AppService.Path 解析后的构建单元（monorepo 多服务）。
	ServiceId        string `json:"service_id,omitempty"`
	ServiceName      string `json:"service_name,omitempty"`
	ServicePath      string `json:"service_path,omitempty"`
	ServiceLanguage  string `json:"service_language,omitempty"`
	ServiceTechStack string `json:"service_tech_stack,omitempty"`
	Branch           string `json:"branch,omitempty"`
	Tag              string `json:"tag,omitempty"`
	Commit           string `json:"git_commit,omitempty"`
	// ChangedPaths 变更文件路径（相对仓库根）；空表示事件未提供，path filter 跳过。
	ChangedPaths []string `json:"changed_paths,omitempty"`

	MRSourceBranch string `json:"mr_source_branch,omitempty"`
	MRTargetBranch string `json:"mr_target_branch,omitempty"`
	MRSourceCommit string `json:"mr_source_commit,omitempty"`
	MRTargetCommit string `json:"mr_target_commit,omitempty"`
	// BeforeCommit push 事件的 before tip（用于增量覆盖 base_ref）。
	BeforeCommit string `json:"before_commit,omitempty"`

	PullRequestID       int    `json:"pr_id,omitempty"`
	PullRequestTitle    string `json:"pr_title,omitempty"`
	PRAuthorEmail       string `json:"pr_author_email,omitempty"`
	PRAuthorDisplayName string `json:"pr_author_display_name,omitempty"`

	TriggerUser     string `json:"trigger_user,omitempty"`
	ProviderEventID string `json:"provider_event_id,omitempty"`
	Raw             any    `json:"-"`
}

// EventExtractor 从 Header + Body 解析 ExtractedEvent。
type EventExtractor interface {
	Provider() EVENT_PROVIDER
	Extract(ctx context.Context, headers map[string][]string, body []byte) (*ExtractedEvent, error)
}

// ParamBuilder 将事件转为参数 map（供 MergePipelineRunParams）。
type ParamBuilder interface {
	Provider() EVENT_PROVIDER
	EventType() EVENT_TYPE
	BuildParams(ctx context.Context, ev *ExtractedEvent, rawPayload any) (map[string]any, error)
}

// DefaultEventParams 从 ExtractedEvent 生成通用注入参数。
func DefaultEventParams(ev *ExtractedEvent) map[string]any {
	if ev == nil {
		return map[string]any{}
	}
	out := map[string]any{}
	set := func(k, v string) {
		if strings.TrimSpace(v) != "" {
			out[k] = v
		}
	}
	set("app_id", ev.AppId)
	set("app_name", ev.AppName)
	set("service_id", ev.ServiceId)
	set("service_name", ev.ServiceName)
	set("service_path", ev.ServicePath)
	set("service_language", ev.ServiceLanguage)
	set("service_tech_stack", ev.ServiceTechStack)
	set("repo_path", ev.RepoPath)
	set("git_branch", ev.Branch)
	set("git_tag", ev.Tag)
	set("git_commit", ev.Commit)
	if len(ev.ChangedPaths) > 0 {
		out["changed_paths"] = append([]string(nil), ev.ChangedPaths...)
	}
	set("mr_source_branch", ev.MRSourceBranch)
	set("mr_target_branch", ev.MRTargetBranch)
	set("mr_source_commit", ev.MRSourceCommit)
	set("mr_target_commit", ev.MRTargetCommit)
	set("before_commit", ev.BeforeCommit)
	set("pr_title", ev.PullRequestTitle)
	set("trigger_user", ev.TriggerUser)
	if ev.PullRequestID > 0 {
		out["pr_id"] = ev.PullRequestID
	}

	// 增量覆盖专用：优先 MR/PR base SHA → push before → origin/<target_branch>
	baseRef := strings.TrimSpace(ev.MRTargetCommit)
	if baseRef == "" {
		baseRef = strings.TrimSpace(ev.BeforeCommit)
	}
	if baseRef == "" && strings.TrimSpace(ev.MRTargetBranch) != "" {
		baseRef = "origin/" + strings.TrimSpace(ev.MRTargetBranch)
	}
	compareRef := strings.TrimSpace(ev.MRSourceCommit)
	if compareRef == "" {
		compareRef = strings.TrimSpace(ev.Commit)
	}
	if compareRef == "" {
		compareRef = "HEAD"
	}
	set("base_ref", baseRef)
	set("compare_ref", compareRef)

	return out
}
