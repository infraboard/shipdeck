package pipeline_test

import (
	"testing"

	"github.com/infraboard/shipdeck/server/flow/pipeline"
)

func TestComputeAdmissionKey_TemplateVsGroup(t *testing.T) {
	a := pipeline.ComputeAdmissionKey("ns", pipeline.LOCK_SCOPE_TEMPLATE, "tpl-1", "", "")
	b := pipeline.ComputeAdmissionKey("ns", pipeline.LOCK_SCOPE_TEMPLATE, "tpl-1", "", "")
	if a == "" || a != b {
		t.Fatalf("same template key: %q vs %q", a, b)
	}
	c := pipeline.ComputeAdmissionKey("ns", pipeline.LOCK_SCOPE_TEMPLATE, "tpl-2", "", "")
	if a == c {
		t.Fatal("different templates must differ")
	}
	g1 := pipeline.ComputeAdmissionKey("ns", "", "tpl-1", "deploy-prod", "")
	g2 := pipeline.ComputeAdmissionKey("ns", "", "tpl-other", "deploy-prod", "")
	if g1 == "" || g1 != g2 {
		t.Fatalf("same group should collide: %q vs %q", g1, g2)
	}
}

func TestComputeAdmissionKey_TemplateApp(t *testing.T) {
	web := pipeline.ComputeAdmissionKey("ns", pipeline.LOCK_SCOPE_TEMPLATE_APP, "tpl", "", "shop-web")
	api := pipeline.ComputeAdmissionKey("ns", pipeline.LOCK_SCOPE_TEMPLATE_APP, "tpl", "", "shop-api")
	if web == "" || api == "" || web == api {
		t.Fatalf("apps must parallel: %q vs %q", web, api)
	}
	fallback := pipeline.ComputeAdmissionKey("ns", pipeline.LOCK_SCOPE_TEMPLATE_APP, "tpl", "", "")
	sameTpl := pipeline.ComputeAdmissionKey("ns", pipeline.LOCK_SCOPE_TEMPLATE, "tpl", "", "")
	if fallback != sameTpl {
		t.Fatalf("empty app_key should degrade to template: %q vs %q", fallback, sameTpl)
	}
}

func TestAllowsAdmissionReplace(t *testing.T) {
	if !pipeline.AllowsAdmissionReplace(pipeline.TRIGGER_SOURCE_MANUAL) {
		t.Fatal("manual should allow")
	}
	for _, src := range []pipeline.TRIGGER_SOURCE{
		pipeline.TRIGGER_SOURCE_WEBHOOK,
		pipeline.TRIGGER_SOURCE_CRON,
		pipeline.TRIGGER_SOURCE_API,
		pipeline.TRIGGER_SOURCE_BLUEPRINT,
		pipeline.TRIGGER_SOURCE_DEPLOY,
	} {
		if pipeline.AllowsAdmissionReplace(src) {
			t.Fatalf("%q must not allow replace", src)
		}
	}
	// 空值归一化为 manual（API 默认）→ 允许 replace
	if !pipeline.AllowsAdmissionReplace(pipeline.TRIGGER_SOURCE("")) {
		t.Fatal("empty trigger normalizes to manual")
	}
}

func TestResolveAppKey(t *testing.T) {
	got := pipeline.ResolveAppKey(map[string]string{"application_id": "pay"}, nil)
	if got != "pay" {
		t.Fatalf("got %q", got)
	}
	// service 优先于 application，支持同应用多服务并行
	got = pipeline.ResolveAppKey(map[string]string{
		"application_id": "demo-shop",
		"service_id":     "svc-shop-api",
	}, nil)
	if got != "svc-shop-api" {
		t.Fatalf("service_id should win, got %q", got)
	}
}

func TestResolveLockScope_GroupWinsOverTemplateApp(t *testing.T) {
	got := pipeline.ResolveLockScope(pipeline.LOCK_SCOPE_TEMPLATE_APP, "deploy-prod")
	if got != pipeline.LOCK_SCOPE_GROUP {
		t.Fatalf("group must win, got %s", got)
	}
	got = pipeline.ResolveLockScope(pipeline.LOCK_SCOPE_TEMPLATE_APP, "")
	if got != pipeline.LOCK_SCOPE_TEMPLATE_APP {
		t.Fatalf("want template_app, got %s", got)
	}
}

func TestComputeAdmissionFingerprint_StableAndDims(t *testing.T) {
	key := pipeline.ComputeAdmissionKey("ns", pipeline.LOCK_SCOPE_TEMPLATE, "tpl", "", "")
	labels := map[string]string{"application_id": "shop-web", "git_ref": "main"}
	a := pipeline.ComputeAdmissionFingerprint(key, pipeline.TRIGGER_SOURCE_WEBHOOK, []string{"git_ref", "application_id"}, labels, nil)
	b := pipeline.ComputeAdmissionFingerprint(key, pipeline.TRIGGER_SOURCE_WEBHOOK, []string{"application_id", "git_ref"}, labels, nil)
	if a == "" || a != b {
		t.Fatalf("dim order must not change fingerprint: %q vs %q", a, b)
	}
	c := pipeline.ComputeAdmissionFingerprint(key, pipeline.TRIGGER_SOURCE_WEBHOOK, []string{"application_id", "git_ref"}, map[string]string{
		"application_id": "shop-web", "git_ref": "dev",
	}, nil)
	if a == c {
		t.Fatal("different git_ref must differ")
	}
	manual := pipeline.ComputeAdmissionFingerprint(key, pipeline.TRIGGER_SOURCE_MANUAL, []string{"application_id", "git_ref"}, labels, nil)
	if a == manual {
		t.Fatal("trigger_source must affect fingerprint")
	}
}
