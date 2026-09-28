package deployunit

import (
	"strings"
	"time"
)

const (
	LAST_RELEASE_SUCCEEDED   = "succeeded"
	LAST_RELEASE_FAILED      = "failed"
	LAST_RELEASE_CANCELLED   = "cancelled"
	LAST_RELEASE_IN_PROGRESS = "in_progress"
	LAST_RELEASE_ROLLED_BACK = "rolled_back"
)

func LastReleaseOutcome(sessionStatus string) string {
	switch sessionStatus {
	case "completed":
		return LAST_RELEASE_SUCCEEDED
	case "failed":
		return LAST_RELEASE_FAILED
	case "cancelled":
		return LAST_RELEASE_CANCELLED
	default:
		return LAST_RELEASE_IN_PROGRESS
	}
}

func LastReleaseOutcomeFromDeploy(status, rollbackFrom string) string {
	rb := strings.TrimSpace(rollbackFrom) != ""
	switch status {
	case "rollback_success", "rolled_back":
		return LAST_RELEASE_ROLLED_BACK
	case "success":
		if rb {
			return LAST_RELEASE_ROLLED_BACK
		}
		return LAST_RELEASE_SUCCEEDED
	case "failed", "rollback_failed":
		return LAST_RELEASE_FAILED
	case "cancelled", "rollback_cancelled":
		return LAST_RELEASE_CANCELLED
	default:
		return LAST_RELEASE_IN_PROGRESS
	}
}

type LastReleaseCandidate struct {
	At   time.Time
	View *LastReleaseView
}

func ChooseLastRelease(session, deploy *LastReleaseCandidate) *LastReleaseView {
	if deploy == nil || deploy.View == nil {
		if session == nil {
			return nil
		}
		return session.View
	}
	if session == nil || session.View == nil {
		return deploy.View
	}
	if !deploy.At.Before(session.At) {
		return deploy.View
	}
	return session.View
}

func ParseRemarkLabeledID(remark, key string) string {
	key = strings.TrimSpace(key)
	if key == "" {
		return ""
	}
	prefix := key + "="
	for _, part := range strings.Fields(remark) {
		part = strings.Trim(part, ",;")
		if strings.HasPrefix(part, prefix) {
			return strings.TrimSpace(strings.TrimPrefix(part, prefix))
		}
	}
	return ""
}

func LastReleaseAt(updateAt *time.Time, finishedAt *time.Time, createAt time.Time) time.Time {
	if finishedAt != nil && !finishedAt.IsZero() {
		return *finishedAt
	}
	if updateAt != nil && !updateAt.IsZero() {
		return *updateAt
	}
	return createAt
}
