package sync

import (
	"fmt"
	"log"
	"strings"
)

// Log 插件统一日志（info 始终输出；debug 需开启）。
type Log struct {
	DebugEnabled bool
	prefix       string
}

// NewLog 构造日志器。
func NewLog(debug bool) *Log {
	return &Log{DebugEnabled: debug, prefix: "[lighthouse_sync] "}
}

func (l *Log) enabled() *Log {
	if l == nil {
		return NewLog(false)
	}
	return l
}

// Info 关键步骤 / 汇总。
func (l *Log) Info(format string, args ...any) {
	l = l.enabled()
	log.Printf("%s%s", l.prefix, fmt.Sprintf(format, args...))
}

// Step 带箭头的步骤行，便于扫日志。
func (l *Log) Step(action, format string, args ...any) {
	l = l.enabled()
	msg := fmt.Sprintf(format, args...)
	log.Printf("%s→ %-14s %s", l.prefix, action, msg)
}

// OK 步骤成功回写。
func (l *Log) OK(action, format string, args ...any) {
	l = l.enabled()
	msg := fmt.Sprintf(format, args...)
	log.Printf("%s← %-14s %s", l.prefix, action, msg)
}

// Warn 非致命问题。
func (l *Log) Warn(format string, args ...any) {
	l = l.enabled()
	log.Printf("%s! %s", l.prefix, fmt.Sprintf(format, args...))
}

// Error 失败。
func (l *Log) Error(format string, args ...any) {
	l = l.enabled()
	log.Printf("%s✗ %s", l.prefix, fmt.Sprintf(format, args...))
}

// Debug 详细排查信息（仅 debug=true）。
func (l *Log) Debug(format string, args ...any) {
	l = l.enabled()
	if !l.DebugEnabled {
		return
	}
	log.Printf("%s[debug] %s", l.prefix, fmt.Sprintf(format, args...))
}

// Banner 起止分隔。
func (l *Log) Banner(title string) {
	l = l.enabled()
	line := strings.Repeat("─", 48)
	log.Printf("%s%s", l.prefix, line)
	log.Printf("%s%s", l.prefix, title)
	log.Printf("%s%s", l.prefix, line)
}

// MaskToken 脱敏展示 Token / 密钥（仅留前后少量字符）。
func MaskToken(s string) string {
	s = strings.TrimSpace(s)
	if s == "" {
		return "(empty)"
	}
	if len(s) <= 8 {
		return "****"
	}
	return s[:4] + "…" + s[len(s)-4:]
}
