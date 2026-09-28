package airesource

import (
	"strings"

	"github.com/infraboard/shipdeck/server/ai/knowledge"
)

// IsKnowledgeID 现网知识条目 Id（kb_…），不入库 ai_resource_entries。
func IsKnowledgeID(id string) bool {
	return strings.HasPrefix(strings.TrimSpace(id), "kb_")
}

// HitFromKnowledge 把 Runbook 投影成资源中心只读行（live，不钉盘）。
func HitFromKnowledge(e *knowledge.Entry, includeBody bool) *Hit {
	if e == nil {
		return nil
	}
	body := ""
	if includeBody {
		body = strings.TrimSpace(e.InlineMarkdown)
		if body == "" {
			body = strings.TrimSpace(e.URI)
		}
	}
	return &Hit{
		ID:          e.ID,
		OwnerScope:  OwnerScopeNamespace,
		Namespace:   e.Namespace,
		Kind:        KindKnowledge,
		LogicalName: e.ID,
		Audience:    AudienceAll,
		Consume:     ConsumeLive,
		Title:       e.Title,
		Body:        body,
		Revision:    1,
		Enabled:     e.Enabled,
	}
}

// KnowledgeHits 知识视图过滤（空 query 全返回）。
func KnowledgeHits(entries []*knowledge.Entry, query string, includeBody bool) []*Hit {
	out := make([]*Hit, 0, len(entries))
	for _, e := range entries {
		if e == nil || !e.Enabled {
			continue
		}
		h := HitFromKnowledge(e, includeBody)
		if h == nil || !matchQuery(h, query) {
			continue
		}
		out = append(out, h)
	}
	return out
}
