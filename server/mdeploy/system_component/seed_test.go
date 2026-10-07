package systemcomponent

import "testing"

func TestMaterializeSystemApp(t *testing.T) {
	app := MaterializeSystemApp("system")
	if app == nil {
		t.Fatal("nil app")
	}
	if app.Namespace != "system" || app.Name != SystemAppName {
		t.Fatalf("namespace/name 不对: %s/%s", app.Namespace, app.Name)
	}
	if app.Id == "" {
		t.Fatal("id 不能为空")
	}
	if app.Status != "active" {
		t.Fatalf("内置应用应为 active，got %s", app.Status)
	}
	if app.Labels[LabelSystemComponent] != "true" {
		t.Fatalf("必须打上系统组件标记（否则会被当成业务应用）: %v", app.Labels)
	}
	// 系统组件没有自己的代码仓库，但复用应用模型要求 repo_url，所以要有占位值
	if app.RepoURL == "" {
		t.Fatal("repo_url 占位不能为空")
	}
}

// 一个工作负载 = 一个服务：部署单元强制要求 service_id，服务数必须与步骤数一致。
func TestMaterializeComponentServices(t *testing.T) {
	c, err := Describe(ComponentApisixGateway)
	if err != nil {
		t.Fatalf("describe: %v", err)
	}
	svcs := MaterializeComponentServices("system", "app-1", c)
	if len(svcs) != len(c.Steps) {
		t.Fatalf("want %d services, got %d", len(c.Steps), len(svcs))
	}
	paths := map[string]bool{}
	for _, s := range svcs {
		if s.ApplicationId != "app-1" || s.Namespace != "system" {
			t.Fatalf("归属不对: %s/%s", s.ApplicationId, s.Namespace)
		}
		if s.Name == "" || s.Id == "" {
			t.Fatal("服务名/Id 不能为空")
		}
		if s.Labels[LabelSystemComponent] != "true" || s.Labels[LabelComponentID] != c.Id {
			t.Fatalf("服务缺少系统组件标记: %v", s.Labels)
		}
		if s.Language != "system" {
			t.Fatalf("系统组件不应被当成业务语言: %s", s.Language)
		}
		if paths[s.Path] {
			t.Fatalf("(application_id, path) 唯一，路径重复: %s", s.Path)
		}
		paths[s.Path] = true
	}
}

// 同一步骤名重复时只建一个服务，不能撞唯一键。
func TestMaterializeComponentServicesDedup(t *testing.T) {
	c := &Component{
		Id:   "dup",
		Name: "重复服务的组件",
		Steps: []StepSpec{
			{Name: "a", ServiceName: "same", Order: 10},
			{Name: "b", ServiceName: "same", Order: 20},
		},
	}
	svcs := MaterializeComponentServices("system", "app-1", c)
	if len(svcs) != 1 {
		t.Fatalf("want 1 deduped service, got %d", len(svcs))
	}
}

func TestMaterializeComponentServicesNilComponent(t *testing.T) {
	if svcs := MaterializeComponentServices("system", "app-1", nil); svcs != nil {
		t.Fatalf("nil component 应返回 nil，got %d", len(svcs))
	}
}

// 步骤没有 display_name 时回落到服务名，不能出现空展示名。
func TestMaterializeComponentServicesDisplayNameFallback(t *testing.T) {
	c := &Component{Id: "x", Name: "c", Steps: []StepSpec{{Name: "a", ServiceName: "svc-a"}}}
	svcs := MaterializeComponentServices("system", "app-1", c)
	if len(svcs) != 1 || svcs[0].DisplayName != "svc-a" {
		t.Fatalf("display name 回落失败: %+v", svcs)
	}
}
