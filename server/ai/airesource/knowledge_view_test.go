package airesource_test

import (
	"testing"

	"github.com/infraboard/shipdeck/server/ai/airesource"
	"github.com/infraboard/shipdeck/server/ai/knowledge"
)

func TestHitFromKnowledge(t *testing.T) {
	e := &knowledge.Entry{
		ID:             "kb_abc",
		Namespace:      "pay",
		Title:          "支付回滚",
		InlineMarkdown: "先看发布会话",
		Enabled:        true,
	}
	h := airesource.HitFromKnowledge(e, true)
	if h == nil || h.Kind != airesource.KindKnowledge || h.Consume != airesource.ConsumeLive {
		t.Fatalf("%+v", h)
	}
	if h.Audience != airesource.AudienceAll || h.Body != e.InlineMarkdown {
		t.Fatalf("projection: %+v", h)
	}
	disabled := &knowledge.Entry{ID: "kb_off", Title: "x", Enabled: false}
	hits := airesource.KnowledgeHits([]*knowledge.Entry{e, disabled}, "回滚", true)
	if len(hits) != 1 {
		t.Fatalf("filter %d", len(hits))
	}
}
