package task

import (
	"strconv"
	"strings"
)

const (
	StatusExtraRetryCount = "retry_count"
	StatusExtraMaxRetry   = "max_retry"
	StatusExtraFailCode   = "fail_code"
)

// SetMaxRetry 写入插件级最大自动重试次数（来自 Job.max_retry）。
func (t *Task) SetMaxRetry(n int32) {
	if t == nil {
		return
	}
	t.InitEmbeddedFields()
	if n <= 0 {
		delete(t.StatusExtras, StatusExtraMaxRetry)
		return
	}
	t.StatusExtras[StatusExtraMaxRetry] = strconv.Itoa(int(n))
}

func (t *Task) MaxRetry() int {
	if t == nil {
		return 0
	}
	t.InitEmbeddedFields()
	v, _ := strconv.Atoi(strings.TrimSpace(t.StatusExtras[StatusExtraMaxRetry]))
	if v < 0 {
		return 0
	}
	return v
}

func (t *Task) RetryCount() int {
	if t == nil {
		return 0
	}
	t.InitEmbeddedFields()
	v, _ := strconv.Atoi(strings.TrimSpace(t.StatusExtras[StatusExtraRetryCount]))
	if v < 0 {
		return 0
	}
	return v
}

func (t *Task) IncRetryCount() {
	if t == nil {
		return
	}
	t.InitEmbeddedFields()
	t.StatusExtras[StatusExtraRetryCount] = strconv.Itoa(t.RetryCount() + 1)
}

// ShouldAutoRetry 失败后是否仍可自动重试（不含 ignore_error 场景）。
func (t *Task) ShouldAutoRetry() bool {
	if t == nil || strings.TrimSpace(t.PipelineTaskId) == "" {
		return false
	}
	max := t.MaxRetry()
	if max <= 0 {
		return false
	}
	return t.RetryCount() < max
}

// preserveRetryExtras 在 ResetForRerun 后恢复重试计数配置。
func (t *Task) preserveRetryExtras(retryCount, maxRetry string) {
	if t == nil {
		return
	}
	t.InitEmbeddedFields()
	if strings.TrimSpace(retryCount) != "" {
		t.StatusExtras[StatusExtraRetryCount] = retryCount
	}
	if strings.TrimSpace(maxRetry) != "" {
		t.StatusExtras[StatusExtraMaxRetry] = maxRetry
	}
}
