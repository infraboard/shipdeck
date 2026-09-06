package apprelease

import (
	"fmt"
	"sort"
	"strings"
)

// 内置类型序（空间发版策略可覆盖）
var (
	standardPathTypes = []string{"dev", "test", "staging", "pre", "prod", "dr"}
	hotfixPathTypes   = []string{"test", "prod"}
)

const hotfixMaxSuggestedStops = 2

// PathEnvCandidate 建议路径时的环境输入（通常 status=active）
type PathEnvCandidate struct {
	Id          string
	Name        string
	DisplayName string
	Type        string
}

// SuggestedPathItem 建议路径中的一站
type SuggestedPathItem struct {
	EnvironmentId   string `json:"environment_id"`
	EnvironmentName string `json:"environment_name,omitempty"`
	Type            string `json:"type,omitempty"`
	Order           int    `json:"order"`
}

// SuggestTargetPathResult 软建议结果（不强制创建/更新）
type SuggestTargetPathResult struct {
	PathProfile PATH_PROFILE        `json:"path_profile"`
	Items       []SuggestedPathItem `json:"items"`
	Hint        string              `json:"hint"`
	Soft        bool                `json:"soft"`
}

// SuggestTargetPathFromEnvs 按路径档从候选环境生成建议序（纯函数，便于单测）。
// typeOrder 非空时覆盖内置类型序（空间发版策略可配置）。
func SuggestTargetPathFromEnvs(profile PATH_PROFILE, envs []PathEnvCandidate, typeOrder ...[]string) *SuggestTargetPathResult {
	profile = PATH_PROFILE(strings.TrimSpace(string(profile)))
	if profile == "" {
		profile = PATH_PROFILE_STANDARD
	}
	out := &SuggestTargetPathResult{
		PathProfile: profile,
		Items:       nil,
		Soft:        true,
	}
	if len(envs) == 0 {
		out.Hint = "当前空间无可用环境，请先在环境管理中启用至少一站"
		return out
	}

	byType := map[string][]PathEnvCandidate{}
	for _, e := range envs {
		t := strings.ToLower(strings.TrimSpace(e.Type))
		if t == "" {
			t = "unknown"
		}
		byType[t] = append(byType[t], e)
	}
	for t := range byType {
		sort.Slice(byType[t], func(i, j int) bool {
			return strings.ToLower(byType[t][i].Name) < strings.ToLower(byType[t][j].Name)
		})
	}

	pickFirst := func(t string) *PathEnvCandidate {
		list := byType[t]
		if len(list) == 0 {
			return nil
		}
		e := list[0]
		return &e
	}

	appendItem := func(e *PathEnvCandidate) {
		if e == nil {
			return
		}
		name := strings.TrimSpace(e.DisplayName)
		if name == "" {
			name = e.Name
		}
		out.Items = append(out.Items, SuggestedPathItem{
			EnvironmentId:   e.Id,
			EnvironmentName: name,
			Type:            strings.ToLower(strings.TrimSpace(e.Type)),
			Order:           len(out.Items) + 1,
		})
	}

	resolveOrder := func(builtin []string) []string {
		if len(typeOrder) > 0 && len(typeOrder[0]) > 0 {
			return typeOrder[0]
		}
		return builtin
	}
	usedSpaceOrder := len(typeOrder) > 0 && len(typeOrder[0]) > 0

	if profile == PATH_PROFILE_HOTFIX {
		order := resolveOrder(hotfixPathTypes)
		for _, t := range order {
			if len(out.Items) >= hotfixMaxSuggestedStops {
				break
			}
			appendItem(pickFirst(t))
		}
		if len(out.Items) == 0 {
			// 回落：任意 prod 型 → 任意一站
			if e := pickFirst("prod"); e != nil {
				appendItem(e)
			} else if e := pickFirst("dr"); e != nil {
				appendItem(e)
			} else if e := pickFirst("pre"); e != nil {
				appendItem(e)
			} else {
				all := append([]PathEnvCandidate(nil), envs...)
				sort.Slice(all, func(i, j int) bool {
					return strings.ToLower(all[i].Name) < strings.ToLower(all[j].Name)
				})
				appendItem(&all[0])
				out.Hint = "空间缺少建议类型环境，已回落为可用环境中的一站（软建议，可改）"
				return out
			}
			out.Hint = "空间缺少完整热修类型，已建议生产向短路径（软建议，可改）"
			return out
		}
		prefix := ""
		if usedSpaceOrder {
			prefix = "（空间自定义类型序）"
		}
		if len(out.Items) == 1 && out.Items[0].Type == "test" {
			out.Hint = "仅建议到测试站（无后续站）；热修上线前请确认生产站是否需补入（软建议）" + prefix
			return out
		}
		if len(out.Items) == 1 {
			out.Hint = "建议仅一站热修（软建议，可改）" + prefix
			return out
		}
		out.Hint = fmt.Sprintf("热修建议短路径共 %d 站%s（软建议，可改）", len(out.Items), prefix)
		return out
	}

	// standard
	order := resolveOrder(standardPathTypes)
	for _, t := range order {
		appendItem(pickFirst(t))
	}
	if len(out.Items) == 0 {
		all := append([]PathEnvCandidate(nil), envs...)
		sort.Slice(all, func(i, j int) bool {
			return strings.ToLower(all[i].Name) < strings.ToLower(all[j].Name)
		})
		appendItem(&all[0])
		out.Hint = "未识别环境类型，已回落为可用环境（软建议，可改）"
		return out
	}
	if usedSpaceOrder {
		out.Hint = fmt.Sprintf("标准建议按空间自定义类型序共 %d 站（软建议，可改）", len(out.Items))
	} else {
		out.Hint = fmt.Sprintf("标准建议按类型主轴共 %d 站（有什么站建议什么站；软建议，可改）", len(out.Items))
	}
	return out
}
