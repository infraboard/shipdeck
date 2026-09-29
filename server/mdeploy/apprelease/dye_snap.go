package apprelease

import (
	"strings"

	"github.com/infraboard/shipdeck/server/mdeploy/traffic/dye"
)

// DyeAdmitSnap 抽出全链路染色摘要，给发版单环境卡只读展示。
// 返回的 mode 为空表示还没选策略。
func DyeAdmitSnap(p *dye.Policy) (mode, rule string, count int) {
	if p == nil {
		return "", "", 0
	}
	cp := *p
	cp.Normalize()
	mode = cp.Mode
	if mode != dye.ModeMatch || len(cp.Rules) == 0 {
		return mode, "", 0
	}
	rule = cp.Rules[0].Type
	count = countStrings(cp.Rules[0].Config, "uids") + countStrings(cp.Rules[0].Config, "accounts")
	return mode, rule, count
}

func countStrings(config map[string]any, key string) int {
	if config == nil {
		return 0
	}
	switch v := config[key].(type) {
	case []string:
		n := 0
		for _, item := range v {
			if strings.TrimSpace(item) != "" {
				n++
			}
		}
		return n
	case []any:
		n := 0
		for _, item := range v {
			s, ok := item.(string)
			if ok && strings.TrimSpace(s) != "" {
				n++
			}
		}
		return n
	default:
		return 0
	}
}
