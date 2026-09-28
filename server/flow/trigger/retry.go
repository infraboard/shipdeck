package trigger

import "strings"

// RecordCanRetry failed / unmatched 可重投；dispatched 等终态成功不再次派发。
func RecordCanRetry(status TRIGGER_RECORD_STATUS) bool {
	switch status {
	case TRIGGER_RECORD_STATUS_FAILED, TRIGGER_RECORD_STATUS_UNMATCHED:
		return true
	default:
		return false
	}
}

// EventFromRecord 从触发记录快照重建规范化事件（用于重投匹配）。
func EventFromRecord(rec *TriggerRecord) *ExtractedEvent {
	if rec == nil {
		return &ExtractedEvent{}
	}
	ev := &ExtractedEvent{
		Provider:        rec.EventProvider,
		EventType:       rec.EventType,
		SubEvent:        rec.SubEvent,
		RepoPath:        rec.RepoPath,
		AppId:           rec.AppId,
		AppName:         rec.AppName,
		ServiceId:       rec.ServiceId,
		ServiceName:     rec.ServiceName,
		ServicePath:     rec.ServicePath,
		Branch:          rec.GitBranch,
		Tag:             rec.GitTag,
		Commit:          rec.GitCommit,
		TriggerUser:     rec.TriggerUser,
		ProviderEventID: rec.ProviderEventID,
		Raw:             rec.EventData,
	}
	if params := rec.ExtractedParams; params != nil {
		if v, ok := params["mr_source_branch"].(string); ok {
			ev.MRSourceBranch = v
		}
		if v, ok := params["mr_target_branch"].(string); ok {
			ev.MRTargetBranch = v
		}
		if v, ok := params["mr_source_commit"].(string); ok {
			ev.MRSourceCommit = v
		}
		if v, ok := params["mr_target_commit"].(string); ok {
			ev.MRTargetCommit = v
		}
		if v, ok := params["before_commit"].(string); ok {
			ev.BeforeCommit = v
		}
		if v, ok := params["service_language"].(string); ok && strings.TrimSpace(ev.ServiceLanguage) == "" {
			ev.ServiceLanguage = v
		}
		if v, ok := params["service_tech_stack"].(string); ok && strings.TrimSpace(ev.ServiceTechStack) == "" {
			ev.ServiceTechStack = v
		}
		if paths, ok := params["changed_paths"].([]any); ok {
			for _, p := range paths {
				if s, ok := p.(string); ok && strings.TrimSpace(s) != "" {
					ev.ChangedPaths = append(ev.ChangedPaths, strings.TrimSpace(s))
				}
			}
		}
		if paths, ok := params["changed_paths"].([]string); ok {
			ev.ChangedPaths = append(ev.ChangedPaths, paths...)
		}
	}
	return ev
}
