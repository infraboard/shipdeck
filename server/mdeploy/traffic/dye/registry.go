package dye

import (
	"fmt"
	"sort"
	"sync"
)

// Plugin 把一种业务判定编译成网关规则。盖标记不在插件里做。
type Plugin interface {
	Type() string
	Validate(config map[string]any) error
	Render(config map[string]any) (map[string]any, error)
}

var (
	mu       sync.RWMutex
	registry = map[string]Plugin{}
)

func Register(p Plugin) {
	if p == nil || p.Type() == "" {
		panic("dye plugin type is required")
	}
	mu.Lock()
	defer mu.Unlock()
	if _, ok := registry[p.Type()]; ok {
		panic("duplicate dye plugin: " + p.Type())
	}
	registry[p.Type()] = p
}

func lookup(typ string) (Plugin, bool) {
	mu.RLock()
	defer mu.RUnlock()
	p, ok := registry[typ]
	return p, ok
}

func validateRule(rule Rule) error {
	p, ok := lookup(rule.Type)
	if !ok {
		return fmt.Errorf("染色条件 %q 尚未开放", rule.Type)
	}
	return p.Validate(rule.Config)
}

func renderRule(rule Rule) (map[string]any, error) {
	p, ok := lookup(rule.Type)
	if !ok {
		return nil, fmt.Errorf("染色条件 %q 尚未开放", rule.Type)
	}
	if err := p.Validate(rule.Config); err != nil {
		return nil, err
	}
	return p.Render(rule.Config)
}

func registeredTypes() []string {
	mu.RLock()
	defer mu.RUnlock()
	out := make([]string, 0, len(registry))
	for typ := range registry {
		out = append(out, typ)
	}
	sort.Strings(out)
	return out
}
