package releaseprogramnotify

import (
	"context"
	"strings"
	"sync"
)

var (
	mu        sync.RWMutex
	reconcile func(context.Context, string, string) error
)

// RegisterReconcile 注册 Program 状态聚合回调，避免 release_session ↔ release_program 循环依赖。
func RegisterReconcile(fn func(context.Context, string, string) error) {
	mu.Lock()
	defer mu.Unlock()
	reconcile = fn
}

// Reconcile 在成员 Session 终态变更后触发 Program 状态聚合。
func Reconcile(ctx context.Context, programID, namespace string) {
	mu.RLock()
	fn := reconcile
	mu.RUnlock()
	if fn == nil || strings.TrimSpace(programID) == "" {
		return
	}
	_ = fn(ctx, programID, namespace)
}
