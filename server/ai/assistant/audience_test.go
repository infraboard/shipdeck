package assistant_test

import (
	"testing"

	"github.com/infraboard/shipdeck/server/ai/assistant"
)

func TestSuggestAudienceFromRoles(t *testing.T) {
	if got := assistant.SuggestAudienceFromRoles([]string{"ai_reader"}); got != "" {
		t.Fatalf("reader must not guess, got %s", got)
	}
	if got := assistant.SuggestAudienceFromRoles([]string{"ai_reader", "ai_dev_definer"}); got != "dev" {
		t.Fatalf("dev: %s", got)
	}
	if got := assistant.SuggestAudienceFromRoles([]string{"ai_tester"}); got != "test" {
		t.Fatalf("test: %s", got)
	}
	if got := assistant.SuggestAudienceFromRoles([]string{"ai_ops"}); got != "ops" {
		t.Fatalf("ops: %s", got)
	}
	if got := assistant.SuggestAudienceFromRoles([]string{"ai_tester", "ai_ops"}); got != "" {
		t.Fatalf("ambiguous must not guess, got %s", got)
	}
	if got := assistant.SuggestAudienceFromRoles([]string{"biz_dev", "member"}); got != "dev" {
		t.Fatalf("human biz_dev: %s", got)
	}
	if got := assistant.SuggestAudienceFromRoles([]string{"biz_test"}); got != "test" {
		t.Fatalf("human biz_test: %s", got)
	}
	if got := assistant.SuggestAudienceFromRoles([]string{"ns_admin"}); got != "" {
		t.Fatalf("ns_admin must not guess, got %s", got)
	}
}

func TestAudiencesFromRoles(t *testing.T) {
	got := assistant.AudiencesFromRoles([]string{"biz_dev", "biz_test", "member"})
	if len(got) != 2 {
		t.Fatalf("%v", got)
	}
}

func TestParseAudienceHint(t *testing.T) {
	if assistant.ParseAudienceHint("ops") != "ops" {
		t.Fatal("raw")
	}
	if assistant.ParseAudienceHint("这次失败按运维看") != "ops" {
		t.Fatal("按运维看")
	}
	if assistant.ParseAudienceHint("解释这次失败，下一步回控制台找运维") != "" {
		t.Fatal("must not match bare 运维")
	}
	if assistant.ParseAudienceHint("我是研发，安装研发套装") != "dev" {
		t.Fatal("我是研发")
	}
}

func TestResolveLivePlaybookQuery(t *testing.T) {
	q := assistant.ResolveLivePlaybookQuery([]string{"biz_dev"}, "")
	if q.SearchAudience != "dev" {
		t.Fatalf("dev: %+v", q)
	}
	q = assistant.ResolveLivePlaybookQuery([]string{"biz_dev", "biz_test"}, "")
	if q.SearchAudience != "" || len(q.KeepBodies) < 3 {
		t.Fatalf("union: %+v", q)
	}
	q = assistant.ResolveLivePlaybookQuery([]string{"ai_reader"}, "")
	if q.SearchAudience != "all" {
		t.Fatalf("reader: %+v", q)
	}
	q = assistant.ResolveLivePlaybookQuery([]string{"biz_dev"}, "按运维看")
	if q.SearchAudience != "ops" {
		t.Fatalf("override: %+v", q)
	}
}

func TestPurposeOfRoleName(t *testing.T) {
	if assistant.PurposeOfRoleName("ai_reader") != "L0" {
		t.Fatal("reader")
	}
	if assistant.PurposeOfRoleName("ai_ops") != "L3" {
		t.Fatal("ops")
	}
	if assistant.PurposeOfRoleName("ai_debug") != "Ld" {
		t.Fatal("debug")
	}
	if assistant.PurposeOfRoleName("ai_custom_foo") != "Lx" {
		t.Fatal("prefix")
	}
	if assistant.PurposeOfRoleName("biz_dev") != "" {
		t.Fatal("human role")
	}
}

func TestHighestAgentPurpose(t *testing.T) {
	if assistant.HighestAgentPurpose([]string{"ai_reader", "ai_ops"}) != "L3" {
		t.Fatal("max")
	}
	if assistant.HighestAgentPurpose([]string{"ai_ops", "ai_debug"}) != "Ld" {
		t.Fatal("debug max")
	}
	if assistant.HighestAgentPurpose([]string{"biz_dev"}) != "" {
		t.Fatal("human only")
	}
}
