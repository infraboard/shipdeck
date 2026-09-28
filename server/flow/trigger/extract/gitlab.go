package extract

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/infraboard/shipdeck/server/flow/trigger"
)

// GitLabExtractor 解析 GitLab push / Merge Request Hook。
type GitLabExtractor struct{}

func (e *GitLabExtractor) Provider() trigger.EVENT_PROVIDER {
	return trigger.EVENT_PROVIDER_GITLAB
}

func (e *GitLabExtractor) Extract(ctx context.Context, headers map[string][]string, body []byte) (*trigger.ExtractedEvent, error) {
	eventHeader := headerFirst(headers, "X-Gitlab-Event")
	var raw map[string]any
	if err := json.Unmarshal(body, &raw); err != nil {
		return nil, fmt.Errorf("gitlab payload json: %w", err)
	}

	objectKind, _ := raw["object_kind"].(string)
	if objectKind == "" {
		objectKind = strings.ToLower(strings.TrimSpace(eventHeader))
	}

	ev := &trigger.ExtractedEvent{
		Provider:        trigger.EVENT_PROVIDER_GITLAB,
		ProviderEventID: headerFirst(headers, "X-Gitlab-Event-UUID"),
		Raw:             raw,
	}
	if project, ok := raw["project"].(map[string]any); ok {
		ev.RepoPath = strAny(project["path_with_namespace"])
	}

	switch {
	case objectKind == "push" || strings.Contains(strings.ToLower(eventHeader), "push"):
		ev.EventType = trigger.EVENT_TYPE_PUSH_REQUEST
		ref := strAny(raw["ref"])
		if strings.HasPrefix(ref, "refs/tags/") {
			ev.EventType = trigger.EVENT_TYPE_ADD_TAG
			ev.Tag = strings.TrimPrefix(ref, "refs/tags/")
		} else {
			ev.Branch = strings.TrimPrefix(ref, "refs/heads/")
		}
		ev.Commit = strAny(raw["after"])
		if ev.Commit == "" || ev.Commit == "0000000000000000000000000000000000000000" {
			ev.Commit = strAny(raw["checkout_sha"])
		}
		if user, ok := raw["user_username"].(string); ok {
			ev.TriggerUser = user
		}
		ev.ChangedPaths = collectGitLabPushChangedPaths(raw)
		if before := strAny(raw["before"]); before != "" && before != "0000000000000000000000000000000000000000" {
			ev.BeforeCommit = before
		}
	case objectKind == "merge_request" || strings.Contains(strings.ToLower(eventHeader), "merge request"):
		ev.EventType = trigger.EVENT_TYPE_MERGE_REQUEST
		attrs, _ := raw["object_attributes"].(map[string]any)
		if attrs == nil {
			return nil, fmt.Errorf("merge_request missing object_attributes")
		}
		ev.MRSourceBranch = strAny(attrs["source_branch"])
		ev.MRTargetBranch = strAny(attrs["target_branch"])
		ev.Branch = ev.MRSourceBranch
		ev.Commit = strAny(attrs["last_commit"])
		if lc, ok := attrs["last_commit"].(map[string]any); ok {
			ev.Commit = strAny(lc["id"])
			ev.MRSourceCommit = ev.Commit
		}
		// GitLab MR：优先 diff_refs.base_sha（与源分支 tip 的真正分叉点），否则用 target_branch 作 ref
		if dr, ok := attrs["diff_refs"].(map[string]any); ok {
			ev.MRTargetCommit = strAny(dr["base_sha"])
			if head := strAny(dr["head_sha"]); head != "" {
				ev.MRSourceCommit = head
				if ev.Commit == "" {
					ev.Commit = head
				}
			}
		}
		if ev.MRTargetCommit == "" {
			// 部分 Hook 无 diff_refs：退化为目标分支名，流水线侧仍可 git diff origin/main...HEAD
			ev.MRTargetCommit = ""
		}
		ev.PullRequestTitle = strAny(attrs["title"])
		if id, ok := attrs["iid"].(float64); ok {
			ev.PullRequestID = int(id)
		}
		action := strAny(attrs["action"])
		ev.SubEvent = mapGitLabMRAction(action)
		if user, ok := raw["user"].(map[string]any); ok {
			ev.TriggerUser = strAny(user["username"])
			ev.PRAuthorDisplayName = strAny(user["name"])
		}
	default:
		return nil, fmt.Errorf("unsupported gitlab object_kind/event: %s / %s", objectKind, eventHeader)
	}

	if ev.ProviderEventID == "" {
		ev.ProviderEventID = fmt.Sprintf("gitlab-%s-%s-%s", ev.EventType, ev.RepoPath, ev.Commit)
	}
	return ev, nil
}

func mapGitLabMRAction(action string) trigger.SUB_EVENT_TYPE {
	switch strings.ToLower(strings.TrimSpace(action)) {
	case "open":
		return trigger.SUB_EVENT_MR_OPEN
	case "update", "reopen":
		return trigger.SUB_EVENT_MR_UPDATE
	case "merge":
		return trigger.SUB_EVENT_MR_MERGE
	case "close":
		return trigger.SUB_EVENT_MR_CLOSE
	default:
		return trigger.SUB_EVENT_TYPE(action)
	}
}

func collectGitLabPushChangedPaths(raw map[string]any) []string {
	commits, _ := raw["commits"].([]any)
	if len(commits) == 0 {
		return nil
	}
	seen := map[string]struct{}{}
	var out []string
	add := func(v any) {
		s := strings.TrimSpace(strings.TrimPrefix(strAny(v), "/"))
		if s == "" {
			return
		}
		if _, ok := seen[s]; ok {
			return
		}
		seen[s] = struct{}{}
		out = append(out, s)
	}
	for _, c := range commits {
		cm, ok := c.(map[string]any)
		if !ok || cm == nil {
			continue
		}
		for _, key := range []string{"added", "modified", "removed"} {
			arr, _ := cm[key].([]any)
			for _, item := range arr {
				add(item)
			}
		}
	}
	return out
}

func strAny(v any) string {
	switch t := v.(type) {
	case string:
		return t
	case float64:
		return fmt.Sprintf("%.0f", t)
	case json.Number:
		return t.String()
	default:
		if v == nil {
			return ""
		}
		return fmt.Sprint(v)
	}
}
