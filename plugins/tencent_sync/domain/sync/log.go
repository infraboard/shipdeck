package sync

import (
	"fmt"
	"log"
	"strings"
)

type Log struct {
	DebugEnabled bool
	prefix       string
}

func NewLog(debug bool) *Log {
	return &Log{DebugEnabled: debug, prefix: "[domain_sync] "}
}

func (l *Log) enabled() *Log {
	if l == nil {
		return NewLog(false)
	}
	return l
}

func (l *Log) Info(format string, args ...any) {
	l = l.enabled()
	log.Printf("%s%s", l.prefix, fmt.Sprintf(format, args...))
}

func (l *Log) Step(action, format string, args ...any) {
	l = l.enabled()
	log.Printf("%s→ %-14s %s", l.prefix, action, fmt.Sprintf(format, args...))
}

func (l *Log) OK(action, format string, args ...any) {
	l = l.enabled()
	log.Printf("%s← %-14s %s", l.prefix, action, fmt.Sprintf(format, args...))
}

func (l *Log) Warn(format string, args ...any) {
	l = l.enabled()
	log.Printf("%s! %s", l.prefix, fmt.Sprintf(format, args...))
}

func (l *Log) Error(format string, args ...any) {
	l = l.enabled()
	log.Printf("%s✗ %s", l.prefix, fmt.Sprintf(format, args...))
}

func (l *Log) Debug(format string, args ...any) {
	l = l.enabled()
	if !l.DebugEnabled {
		return
	}
	log.Printf("%s· %s", l.prefix, fmt.Sprintf(format, args...))
}

func (l *Log) Banner(msg string) {
	l = l.enabled()
	line := strings.Repeat("=", 48)
	log.Printf("%s%s", l.prefix, line)
	log.Printf("%s%s", l.prefix, msg)
	log.Printf("%s%s", l.prefix, line)
}
