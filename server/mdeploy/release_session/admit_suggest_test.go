package releasesession

import (
	"strings"
	"testing"

	"github.com/infraboard/shipdeck/server/mdeploy/gateway"
)

// 用户诉求：这个 key 的值应该能**复用之前填过的**，不必每次自己知道填什么。
func TestSuggestAdmitValuesReusesPrevious(t *testing.T) {
	rules := []gateway.AdmitRule{
		{Key: "X-Gray-Uid", Values: []string{"user-id-01"}, SourceId: "sess-web", Desired: "active"},
		{Key: "X-Gray-Uid", Values: []string{"user-id-01", "user-id-02"}, SourceId: "sess-order", Desired: "active"},
		{Key: "X-Other", Values: []string{"nope"}, SourceId: "sess-web"},                        // key 不同，不该被推荐
		{Key: "X-Gray-Uid", Values: []string{"stale"}, SourceId: "sess-old", Desired: "delete"}, // 已删，不推荐
		{Key: "X-Gray-Uid", Values: []string{"self"}, SourceId: "sess-current"},                 // 自己，不推荐
	}
	vals, src := SuggestAdmitValues(rules, "X-Gray-Uid", "sess-current")
	if len(vals) != 2 {
		t.Fatalf("应复用同 key 的两个历史值，got %v", vals)
	}
	if vals[0] != "user-id-01" || vals[1] != "user-id-02" {
		t.Fatalf("应保持发现顺序（先出现的更相关），got %v", vals)
	}
	for _, v := range vals {
		if v == "stale" || v == "self" || v == "nope" {
			t.Fatalf("不得推荐已删/自己/其它 key 的值，got %v", vals)
		}
	}
	if !strings.Contains(src, "发布会话") {
		t.Fatalf("应给出来源说明，got %q", src)
	}
}

// 没有历史值时必须**留空**（不编造建议 —— 用户自己输入）。
func TestSuggestAdmitValuesEmptyWhenNoHistory(t *testing.T) {
	if vals, src := SuggestAdmitValues(nil, "X-Gray-Uid", "sess-1"); len(vals) != 0 || src != "" {
		t.Fatalf("无历史值时应留空，got %v / %q", vals, src)
	}
	// key 为空也不猜
	if vals, _ := SuggestAdmitValues([]gateway.AdmitRule{{Key: "X-Gray-Uid", Values: []string{"a"}}}, "", "s"); len(vals) != 0 {
		t.Fatalf("key 为空时不应猜建议，got %v", vals)
	}
}
