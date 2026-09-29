package dye

import (
	"fmt"
	"sort"
	"strings"
)

func init() {
	Register(userWhitelistPlugin{})
}

type userWhitelistPlugin struct{}

func (userWhitelistPlugin) Type() string { return RuleUserID }

func (userWhitelistPlugin) Validate(config map[string]any) error {
	uids, err := stringList(config, "uids")
	if err != nil {
		return err
	}
	accounts, err := stringList(config, "accounts")
	if err != nil {
		return err
	}
	if len(uids)+len(accounts) == 0 {
		return fmt.Errorf("请至少填写一名用户")
	}
	if len(uids) > MaxWhitelist || len(accounts) > MaxWhitelist {
		return fmt.Errorf("用户名单不能超过 %d 人", MaxWhitelist)
	}
	return nil
}

func (userWhitelistPlugin) Render(config map[string]any) (map[string]any, error) {
	uids, err := stringList(config, "uids")
	if err != nil {
		return nil, err
	}
	accounts, err := stringList(config, "accounts")
	if err != nil {
		return nil, err
	}
	out := map[string]any{"type": RuleUserID}
	if len(uids) > 0 {
		out["uids"] = uids
	}
	if len(accounts) > 0 {
		out["accounts"] = accounts
	}
	return out, nil
}

func stringList(config map[string]any, key string) ([]string, error) {
	if config == nil {
		return nil, nil
	}
	raw, ok := config[key]
	if !ok || raw == nil {
		return nil, nil
	}
	switch v := raw.(type) {
	case []string:
		return dedupe(v), nil
	case []any:
		out := make([]string, 0, len(v))
		for _, item := range v {
			s, ok := item.(string)
			if !ok {
				return nil, fmt.Errorf("%s must be a string list", key)
			}
			out = append(out, s)
		}
		return dedupe(out), nil
	default:
		return nil, fmt.Errorf("%s must be a string list", key)
	}
}

func dedupe(in []string) []string {
	seen := map[string]struct{}{}
	out := make([]string, 0, len(in))
	for _, item := range in {
		item = strings.TrimSpace(item)
		if item == "" {
			continue
		}
		if _, ok := seen[item]; ok {
			continue
		}
		seen[item] = struct{}{}
		out = append(out, item)
	}
	sort.Strings(out)
	return out
}
