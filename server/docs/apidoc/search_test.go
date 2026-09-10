package apidoc_test

import (
	"testing"

	"github.com/go-openapi/spec"
	mcubeapidoc "github.com/infraboard/mcube/v2/ioc/apps/apidoc"
	shipapidoc "github.com/infraboard/shipdeck/server/docs/apidoc"
)

func pathItem(get, post *spec.Operation) spec.PathItem {
	item := spec.PathItem{}
	item.Get = get
	item.Post = post
	return item
}

func pathParam(name string) spec.Parameter {
	p := spec.Parameter{}
	p.Name = name
	p.In = "path"
	p.Required = true
	p.Type = "string"
	return p
}

func TestSearchOpenAPIByQuery(t *testing.T) {
	catalogGet := &spec.Operation{}
	catalogGet.ID = "getAssistantCatalog"
	catalogGet.Summary = "AI 助手字典"
	catalogGet.Tags = []string{"AI 助手"}
	catalogGet.Extensions = spec.Extensions{
		mcubeapidoc.ExtOpenToAPIKey: true,
		mcubeapidoc.ExtPerm:         "ai.assistant:read",
	}
	chatPost := &spec.Operation{}
	chatPost.Summary = "页内助手对话"
	chatPost.Tags = []string{"AI 助手"}

	sw := &spec.Swagger{}
	sw.Paths = &spec.Paths{Paths: map[string]spec.PathItem{
		"/api/devops-server/v1/assistant/catalog": pathItem(catalogGet, nil),
		"/api/devops-server/v1/assistant/chat":    pathItem(nil, chatPost),
	}}

	out := shipapidoc.SearchOpenAPI(sw, &shipapidoc.OpenAPISearchRequest{Query: "catalog"})
	if out.Total != 1 || len(out.Items) != 1 {
		t.Fatalf("total=%d items=%d", out.Total, len(out.Items))
	}
	if !out.Items[0].OpenToAPIKey {
		t.Fatal("expected open_to_api_key")
	}
}

func TestSearchOpenAPIKeyOnlyFilter(t *testing.T) {
	openGet := &spec.Operation{}
	openGet.Summary = "open"
	openGet.Extensions = spec.Extensions{mcubeapidoc.ExtOpenToAPIKey: true}
	closedGet := &spec.Operation{}
	closedGet.Summary = "closed"

	sw := &spec.Swagger{}
	sw.Paths = &spec.Paths{Paths: map[string]spec.PathItem{
		"/a": pathItem(openGet, nil),
		"/b": pathItem(closedGet, nil),
	}}

	out := shipapidoc.SearchOpenAPI(sw, &shipapidoc.OpenAPISearchRequest{OpenToAPIKeyOnly: true})
	if out.Total != 1 || out.Items[0].Path != "/a" {
		t.Fatalf("%+v", out.Items)
	}
}

func TestSearchOpenAPIByPathMethod(t *testing.T) {
	taskGet := &spec.Operation{}
	taskGet.Summary = "任务详情"
	taskGet.Parameters = []spec.Parameter{pathParam("id")}

	sw := &spec.Swagger{}
	sw.Paths = &spec.Paths{Paths: map[string]spec.PathItem{
		"/api/devops-server/v1/task/{id}": pathItem(taskGet, nil),
	}}

	out := shipapidoc.SearchOpenAPI(sw, &shipapidoc.OpenAPISearchRequest{
		Path:   "/api/devops-server/v1/task/{id}",
		Method: "GET",
	})
	if out.Returned != 1 || len(out.Items[0].Parameters) != 1 {
		t.Fatalf("%+v", out)
	}
}

func TestSearchOpenAPIRequiredApproval(t *testing.T) {
	op := &spec.Operation{}
	op.Summary = "高危写"
	op.Extensions = spec.Extensions{shipapidoc.ExtRequiredApproval: true}

	sw := &spec.Swagger{}
	sw.Paths = &spec.Paths{Paths: map[string]spec.PathItem{
		"/api/devops-server/v1/risk": pathItem(nil, op),
	}}

	out := shipapidoc.SearchOpenAPI(sw, &shipapidoc.OpenAPISearchRequest{
		Path:   "/api/devops-server/v1/risk",
		Method: "POST",
	})
	if out.Returned != 1 {
		t.Fatalf("%+v", out)
	}
	it := out.Items[0]
	if !it.RequiredApproval {
		t.Fatal("expected required_approval")
	}
	if it.NeedsApprovalHint == "" {
		t.Fatal("expected needs_approval_hint")
	}
}
