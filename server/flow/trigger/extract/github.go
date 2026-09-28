package extract

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/infraboard/shipdeck/server/flow/trigger"
)

// GitHubExtractor 解析 GitHub push / pull_request / create(tag) Hook。
type GitHubExtractor struct{}

func (e *GitHubExtractor) Provider() trigger.EVENT_PROVIDER {
	return trigger.EVENT_PROVIDER_GITHUB
}

func (e *GitHubExtractor) Extract(ctx context.Context, headers map[string][]string, body []byte) (*trigger.ExtractedEvent, error) {
	eventHeader := strings.ToLower(strings.TrimSpace(headerFirst(headers, "X-GitHub-Event")))
	var raw map[string]any
	if err := json.Unmarshal(body, &raw); err != nil {
		return nil, fmt.Errorf("github payload json: %w", err)
	}

	ev := &trigger.ExtractedEvent{
		Provider:        trigger.EVENT_PROVIDER_GITHUB,
		ProviderEventID: headerFirst(headers, "X-GitHub-Delivery"),
		Raw:             raw,
	}
	if repo, ok := raw["repository"].(map[string]any); ok {
		ev.RepoPath = strAny(repo["full_name"])
	}
	if sender, ok := raw["sender"].(map[string]any); ok {
		ev.TriggerUser = strAny(sender["login"])
	}

	switch eventHeader {
	case "push":
		ref := strAny(raw["ref"])
		if strings.HasPrefix(ref, "refs/tags/") {
			ev.EventType = trigger.EVENT_TYPE_ADD_TAG
			ev.Tag = strings.TrimPrefix(ref, "refs/tags/")
		} else {
			ev.EventType = trigger.EVENT_TYPE_PUSH_REQUEST
			ev.Branch = strings.TrimPrefix(ref, "refs/heads/")
		}
		ev.Commit = strAny(raw["after"])
		if head, ok := raw["head_commit"].(map[string]any); ok {
			if ev.Commit == "" || ev.Commit == "0000000000000000000000000000000000000000" {
				ev.Commit = strAny(head["id"])
			}
		}
		ev.ChangedPaths = collectGitHubPushChangedPaths(raw)
		if before := strAny(raw["before"]); before != "" && before != "0000000000000000000000000000000000000000" {
			ev.BeforeCommit = before
		}
	case "pull_request":
		ev.EventType = trigger.EVENT_TYPE_MERGE_REQUEST
		pr, _ := raw["pull_request"].(map[string]any)
		if pr == nil {
			return nil, fmt.Errorf("pull_request missing pull_request object")
		}
		if head, ok := pr["head"].(map[string]any); ok {
			ev.MRSourceBranch = strAny(head["ref"])
			ev.Branch = ev.MRSourceBranch
			ev.Commit = strAny(head["sha"])
			ev.MRSourceCommit = ev.Commit
		}
		if base, ok := pr["base"].(map[string]any); ok {
			ev.MRTargetBranch = strAny(base["ref"])
			ev.MRTargetCommit = strAny(base["sha"])
		}
		ev.PullRequestTitle = strAny(pr["title"])
		if n, ok := pr["number"].(float64); ok {
			ev.PullRequestID = int(n)
		}
		action := strAny(raw["action"])
		merged := false
		if b, ok := pr["merged"].(bool); ok {
			merged = b
		}
		ev.SubEvent = mapGitHubPRAction(action, merged)
		if user, ok := pr["user"].(map[string]any); ok {
			if ev.TriggerUser == "" {
				ev.TriggerUser = strAny(user["login"])
			}
			ev.PRAuthorDisplayName = strAny(user["login"])
		}
	case "create":
		refType := strings.ToLower(strAny(raw["ref_type"]))
		if refType != "tag" {
			return nil, fmt.Errorf("unsupported github create ref_type: %s", refType)
		}
		ev.EventType = trigger.EVENT_TYPE_ADD_TAG
		ev.Tag = strAny(raw["ref"])
	default:
		return nil, fmt.Errorf("unsupported github event: %s", eventHeader)
	}

	if ev.ProviderEventID == "" {
		ev.ProviderEventID = fmt.Sprintf("github-%s-%s-%s", ev.EventType, ev.RepoPath, firstNonEmpty(ev.Commit, ev.Tag))
	}
	return ev, nil
}

func mapGitHubPRAction(action string, merged bool) trigger.SUB_EVENT_TYPE {
	a := strings.ToLower(strings.TrimSpace(action))
	if a == "closed" && merged {
		return trigger.SUB_EVENT_MR_MERGE
	}
	switch a {
	case "opened", "reopened":
		return trigger.SUB_EVENT_MR_OPEN
	case "synchronize", "edited":
		return trigger.SUB_EVENT_MR_UPDATE
	case "closed":
		return trigger.SUB_EVENT_MR_CLOSE
	default:
		return trigger.SUB_EVENT_TYPE(a)
	}
}

func collectGitHubPushChangedPaths(raw map[string]any) []string {
	seen := map[string]struct{}{}
	var out []string
	addList := func(arr any) {
		items, _ := arr.([]any)
		for _, item := range items {
			s := strings.TrimSpace(strings.TrimPrefix(strAny(item), "/"))
			if s == "" {
				continue
			}
			if _, ok := seen[s]; ok {
				continue
			}
			seen[s] = struct{}{}
			out = append(out, s)
		}
	}
	if head, ok := raw["head_commit"].(map[string]any); ok && head != nil {
		addList(head["added"])
		addList(head["modified"])
		addList(head["removed"])
	}
	commits, _ := raw["commits"].([]any)
	for _, c := range commits {
		cm, ok := c.(map[string]any)
		if !ok || cm == nil {
			continue
		}
		addList(cm["added"])
		addList(cm["modified"])
		addList(cm["removed"])
	}
	return out
}

func firstNonEmpty(vals ...string) string {
	for _, v := range vals {
		if strings.TrimSpace(v) != "" {
			return v
		}
	}
	return ""
}
