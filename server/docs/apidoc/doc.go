package apidoc

import (
	"embed"
	"io/fs"
	"strings"

	"github.com/go-openapi/spec"
	"github.com/infraboard/mcube/v2/ioc/apps/apidoc"
)

//go:embed tags/*.md
var tagMarkdownFS embed.FS

const publishInfoDescription = `DevOps 平台 HTTP API。

## 鉴权
- **用户会话 / PAT**：请求头 Authorization: Bearer <token>（或平台约定的 Access Token 头）。
- **项目 Service Account API Key**：同样使用 Bearer 凭证；仅可调用标注 x-open-to-api-key: true 的开放接口，且须具备对应 x-perm 权限码（可被 Key scopes 进一步收窄）。
- 未标注开放的接口默认不对 API Key 开放，请使用浏览器会话或 PAT。

## 约定
- 成功响应一般为 200（或业务约定的成功码），Body 为资源对象 / 列表集。
- 失败响应统一为 ApiException JSON：http_code、code、reason、message，可选 meta / data / request_id / trace_id。
- 各 Operation 的 x-perm 为所需权限码；x-open-to-api-key 表示是否对 API Key / PAT 开放。

## 文档
每个 Tag 附有模块导读；开放接口适合第三方集成与自动化流水线调用。`

func init() {
	_ = fs.WalkDir(tagMarkdownFS, "tags", func(path string, d fs.DirEntry, err error) error {
		if err != nil || d == nil || d.IsDir() {
			return nil
		}
		if !strings.HasSuffix(d.Name(), ".md") {
			return nil
		}
		raw, rerr := tagMarkdownFS.ReadFile(path)
		if rerr != nil {
			return nil
		}
		name := strings.TrimSuffix(d.Name(), ".md")
		apidoc.RegisterTagDescription(name, string(raw))
		return nil
	})

	apidoc.RegisterPostBuild(enrichPublishMeta)
	apidoc.RegisterPostBuild(enrichOperationDocs)
	apidoc.RegisterPostBuild(enrichErrorResponses)
	apidoc.RegisterPostBuild(enrichDefinitionFieldDocs)
}

func enrichPublishMeta(swo *spec.Swagger) {
	if swo == nil {
		return
	}
	if swo.Info == nil {
		swo.Info = &spec.Info{}
	}
	swo.Info.Description = publishInfoDescription
	if strings.TrimSpace(swo.Info.Title) == "" {
		swo.Info.Title = "DevOps Server API"
	}

	if swo.SecurityDefinitions == nil {
		swo.SecurityDefinitions = spec.SecurityDefinitions{}
	}
	if _, ok := swo.SecurityDefinitions["jwt"]; !ok {
		swo.SecurityDefinitions["jwt"] = &spec.SecurityScheme{
			SecuritySchemeProps: spec.SecuritySchemeProps{
				Type: "apiKey",
				Name: "Authorization",
				In:   "header",
			},
		}
	}
	if jwt := swo.SecurityDefinitions["jwt"]; jwt != nil {
		jwt.Description = "Bearer 访问凭证：用户会话 Token、个人访问令牌（PAT），或项目 Service Account API Key。格式：`Bearer <token>`。"
	}
}

func enrichOperationDocs(swo *spec.Swagger) {
	if swo == nil || swo.Paths == nil {
		return
	}
	visit := func(op *spec.Operation) {
		if op == nil {
			return
		}
		if strings.TrimSpace(op.Description) != "" || strings.TrimSpace(op.Summary) == "" {
			return
		}
		desc := op.Summary
		if !strings.HasSuffix(desc, "。") {
			desc += "。"
		}
		desc += "需鉴权并具备对应权限（见 x-perm）。"
		if op.Extensions != nil {
			if v, ok := op.Extensions["x-open-to-api-key"]; ok {
				if b, ok := v.(bool); ok && b {
					desc += "本接口已对 API Key / PAT 开放。"
				}
			}
		}
		op.Description = desc
	}
	for _, item := range swo.Paths.Paths {
		visit(item.Get)
		visit(item.Post)
		visit(item.Put)
		visit(item.Patch)
		visit(item.Delete)
		visit(item.Head)
		visit(item.Options)
	}
}

func enrichErrorResponses(swo *spec.Swagger) {
	if swo == nil {
		return
	}
	if swo.Definitions == nil {
		swo.Definitions = spec.Definitions{}
	}
	if _, ok := swo.Definitions["exception.ApiException"]; !ok {
		swo.Definitions["exception.ApiException"] = spec.Schema{
			SchemaProps: spec.SchemaProps{
				Type:        []string{"object"},
				Description: "统一错误响应体（mcube ApiException）。",
				Properties: map[string]spec.Schema{
					"service": {
						SchemaProps: spec.SchemaProps{Type: []string{"string"}, Description: "产生错误的服务名"},
					},
					"trace_id": {
						SchemaProps: spec.SchemaProps{Type: []string{"string"}, Description: "链路追踪 Id"},
					},
					"request_id": {
						SchemaProps: spec.SchemaProps{Type: []string{"string"}, Description: "请求 Id"},
					},
					"http_code": {
						SchemaProps: spec.SchemaProps{Type: []string{"integer"}, Description: "HTTP 状态码"},
					},
					"code": {
						SchemaProps: spec.SchemaProps{Type: []string{"integer"}, Description: "业务错误码（常与 http_code 对齐）"},
					},
					"reason": {
						SchemaProps: spec.SchemaProps{Type: []string{"string"}, Description: "错误原因短码/标题"},
					},
					"message": {
						SchemaProps: spec.SchemaProps{Type: []string{"string"}, Description: "面向调用方的错误说明"},
					},
					"meta": {
						SchemaProps: spec.SchemaProps{Type: []string{"object"}, Description: "附加元数据"},
					},
					"data": {
						SchemaProps: spec.SchemaProps{Description: "附加数据（可选）"},
					},
				},
			},
		}
	}

	ref := spec.RefProperty("#/definitions/exception.ApiException")
	std := map[string]spec.Response{
		"400": {ResponseProps: spec.ResponseProps{Description: "请求参数错误", Schema: ref}},
		"401": {ResponseProps: spec.ResponseProps{Description: "未认证或凭证无效", Schema: ref}},
		"403": {ResponseProps: spec.ResponseProps{Description: "已认证但权限不足（含 API Key 未开放 / scopes 不足）", Schema: ref}},
		"404": {ResponseProps: spec.ResponseProps{Description: "资源不存在", Schema: ref}},
		"409": {ResponseProps: spec.ResponseProps{Description: "资源冲突或状态不允许", Schema: ref}},
		"500": {ResponseProps: spec.ResponseProps{Description: "服务内部错误", Schema: ref}},
	}

	if swo.Paths == nil {
		return
	}
	visit := func(op *spec.Operation) {
		if op == nil {
			return
		}
		if op.Responses == nil {
			op.Responses = &spec.Responses{ResponsesProps: spec.ResponsesProps{StatusCodeResponses: map[int]spec.Response{}}}
		}
		if op.Responses.StatusCodeResponses == nil {
			op.Responses.StatusCodeResponses = map[int]spec.Response{}
		}
		for code, resp := range map[int]spec.Response{
			400: std["400"],
			401: std["401"],
			403: std["403"],
			404: std["404"],
			409: std["409"],
			500: std["500"],
		} {
			if _, exists := op.Responses.StatusCodeResponses[code]; exists {
				continue
			}
			op.Responses.StatusCodeResponses[code] = resp
		}
	}
	for _, item := range swo.Paths.Paths {
		visit(item.Get)
		visit(item.Post)
		visit(item.Put)
		visit(item.Patch)
		visit(item.Delete)
		visit(item.Head)
		visit(item.Options)
	}
}

// enrichDefinitionFieldDocs 补全嵌入指针字段等无法写在 struct tag 上的 Schema 说明，
// 并对仍缺 description 的属性做字段名兜底。
func enrichDefinitionFieldDocs(swo *spec.Swagger) {
	if swo == nil || swo.Definitions == nil {
		return
	}
	extra := map[string]map[string]string{
		"pipeline.PipelineTask": {
			"PipelineTaskStatus": "流水线任务状态（嵌入）",
			"RunPipelineRequest": "运行请求快照（嵌入）",
		},
		"releaseprogram.ReleaseProgramDetail": {
			"ReleaseProgram": "发布程序本体（嵌入）",
		},
	}
	for defName, fields := range extra {
		schema, ok := swo.Definitions[defName]
		if !ok || schema.Properties == nil {
			continue
		}
		for field, desc := range fields {
			prop, ok := schema.Properties[field]
			if !ok {
				continue
			}
			if strings.TrimSpace(prop.Description) == "" {
				prop.Description = desc
				schema.Properties[field] = prop
			}
		}
		swo.Definitions[defName] = schema
	}

	fallback := map[string]string{
		"id": "资源 Id", "name": "名称", "description": "描述", "namespace": "所属空间 code",
		"create_at": "创建时间", "update_at": "更新时间", "create_by": "创建人", "update_by": "更新人",
		"enabled": "是否启用", "status": "状态", "message": "说明信息", "reason": "原因",
		"remark": "备注", "labels": "标签", "params": "参数", "type": "类型", "kind": "类型",
		"code": "结果码", "success": "是否成功", "items": "列表项", "total": "总数",
		"page_size": "每页条数", "page_number": "页码", "app_id": "应用 Id", "service_id": "服务 Id",
	}
	for defName, schema := range swo.Definitions {
		if schema.Properties == nil {
			continue
		}
		changed := false
		for field, prop := range schema.Properties {
			if strings.TrimSpace(prop.Description) != "" {
				continue
			}
			desc, ok := fallback[field]
			if !ok {
				if strings.HasSuffix(field, "_id") {
					desc = strings.ReplaceAll(field, "_", " ") + "（Id）"
				} else {
					desc = strings.ReplaceAll(field, "_", " ")
				}
			}
			prop.Description = desc
			schema.Properties[field] = prop
			changed = true
		}
		if changed {
			swo.Definitions[defName] = schema
		}
	}
}
