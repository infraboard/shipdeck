package releasesession

import (
	"sort"
	"strings"

	"github.com/infraboard/shipdeck/server/mdeploy/gateway"
)

// SuggestAdmitValues 从"同一网关上同一个 key 的其它规则"里挑出可复用的值（纯函数）。
//
// 为什么需要：填白名单时要用户**知道**该填哪个值 ✗ —— 真实诉求是
// "直接复用本次发版里这个 key 已有的值；没有就自己输入或给个建议" ✓。
// 判定纯函数化：规则清单由调用方读取，这里只负责"挑哪些、怎么排序、来源怎么说"。
//
// 规则：
//   - 只取 key 相同、且不是"当前这条会话自己"的规则（避免把自己回填成建议）；
//   - 跳过已标记删除的规则（那些值不该再被推荐）；
//   - 去重后**保持发现顺序**（先出现的通常是最相关的那次发布），最多 limit 个；
//   - 返回来源说明，让用户知道"这个建议是哪来的"（可判断要不要用）。
func SuggestAdmitValues(rules []gateway.AdmitRule, key, excludeSourceID string) ([]string, string) {
	key = strings.TrimSpace(key)
	if key == "" {
		return nil, ""
	}
	exclude := strings.TrimSpace(excludeSourceID)
	out := []string{}
	seen := map[string]bool{}
	sources := map[string]bool{}
	for _, r := range rules {
		if !strings.EqualFold(strings.TrimSpace(r.Key), key) {
			continue
		}
		if strings.EqualFold(strings.TrimSpace(string(r.Desired)), "delete") {
			continue
		}
		if exclude != "" && strings.TrimSpace(r.SourceId) == exclude {
			continue
		}
		for _, v := range r.Values {
			v = strings.TrimSpace(v)
			if v == "" || seen[v] {
				continue
			}
			seen[v] = true
			out = append(out, v)
		}
		if sid := strings.TrimSpace(r.SourceId); sid != "" {
			sources[sid] = true
		}
	}
	if len(out) == 0 {
		return nil, ""
	}
	sort.Strings(out[0:0]) // 保持发现顺序：不做字典序重排（先出现的更相关）
	src := ""
	switch {
	case len(sources) <= 1:
		src = "来自同网关其它发布会话用过的一组值"
	default:
		src = "来自同网关多个发布会话用过的一组值"
	}
	return out, src
}
