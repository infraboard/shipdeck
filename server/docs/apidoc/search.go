package apidoc

import (
	"strings"

	"github.com/go-openapi/spec"
	mcubeapidoc "github.com/infraboard/mcube/v2/ioc/apps/apidoc"
)

const (
	DefaultOpenAPISearchLimit = 20
	MaxOpenAPISearchLimit     = 50
	maxOpenAPIDescLen         = 480

	// ExtRequiredApproval OpenAPI operation 扩展键（与 mcube enrich / 设计文档一致）。
	// mcube/v2@v2.1.13 尚未导出同名常量，故在本包维护字面量。
	ExtRequiredApproval = "x-required-approval"
)

// OpenAPISearchRequest 检索 / 单接口详情。
type OpenAPISearchRequest struct {
	Query            string `json:"query"`
	Tag              string `json:"tag"`
	Path             string `json:"path"`
	Method           string `json:"method"`
	OpenToAPIKeyOnly bool   `json:"open_to_api_key_only"`
	Limit            int    `json:"limit"`
}

func (r *OpenAPISearchRequest) Normalize() {
	if r == nil {
		return
	}
	r.Query = strings.TrimSpace(r.Query)
	r.Tag = strings.TrimSpace(r.Tag)
	r.Path = strings.TrimSpace(r.Path)
	r.Method = strings.ToUpper(strings.TrimSpace(r.Method))
	if r.Limit <= 0 {
		r.Limit = DefaultOpenAPISearchLimit
	}
	if r.Limit > MaxOpenAPISearchLimit {
		r.Limit = MaxOpenAPISearchLimit
	}
}

// OpenAPISearchResponse 精简结果，避免整份 spec 进 Pack。
type OpenAPISearchResponse struct {
	Query            string                    `json:"query"`
	Tag              string                    `json:"tag,omitempty"`
	OpenToAPIKeyOnly bool                      `json:"open_to_api_key_only"`
	Total            int                       `json:"total"`
	Returned         int                       `json:"returned"`
	GrantedReturned  int                       `json:"granted_returned,omitempty"`
	SpecOpenAPIPath  string                    `json:"spec_openapi_path"`
	SpecOpenAPIKeyPath string                  `json:"spec_open_to_api_key_path"`
	Credential       *OpenAPISearchCredential  `json:"credential,omitempty"`
	Items            []OpenAPIOperationSummary `json:"items"`
	Tags             []OpenAPITagSummary       `json:"tags,omitempty"`
}

// OpenAPISearchCredential 检索时的凭证快照（与 /assistant/catalog.credential 同源）。
type OpenAPISearchCredential struct {
	Kind        string   `json:"kind"`
	Scopes      []string `json:"scopes,omitempty"`
	Roles       []string `json:"roles,omitempty"`
}

type OpenAPITagSummary struct {
	Name        string `json:"name"`
	Operations  int    `json:"operations"`
	OpenToAPIKey int   `json:"open_to_api_key"`
}

type OpenAPIOperationSummary struct {
	Method         string                `json:"method"`
	Path           string                `json:"path"`
	OperationID    string                `json:"operation_id,omitempty"`
	Summary        string                `json:"summary,omitempty"`
	Description    string                `json:"description,omitempty"`
	Tags           []string              `json:"tags,omitempty"`
	OpenToAPIKey   bool                  `json:"open_to_api_key"`
	RequiredApproval bool                `json:"required_approval"`
	Perm           string                `json:"perm,omitempty"`
	Granted        bool                  `json:"granted"`
	GrantBlocker   string                `json:"grant_blocker,omitempty"`
	NeedsApprovalHint string             `json:"needs_approval_hint,omitempty"`
	Parameters     []OpenAPIParamSummary `json:"parameters,omitempty"`
	Consumes       []string              `json:"consumes,omitempty"`
	Produces       []string              `json:"produces,omitempty"`
}

type OpenAPIParamSummary struct {
	Name        string `json:"name"`
	In          string `json:"in"`
	Required    bool   `json:"required"`
	Type        string `json:"type,omitempty"`
	Description string `json:"description,omitempty"`
}

// SearchOpenAPI 在 Swagger 上检索；path+method 命中时返回单条详情（含参数摘要）。
func SearchOpenAPI(sw *spec.Swagger, in *OpenAPISearchRequest) *OpenAPISearchResponse {
	in.Normalize()
	out := &OpenAPISearchResponse{
		Query:              in.Query,
		Tag:                in.Tag,
		OpenToAPIKeyOnly:   in.OpenToAPIKeyOnly,
		SpecOpenAPIPath:    "/api/devops-server/v1/apidoc/openapi.json",
		SpecOpenAPIKeyPath: "/api/devops-server/v1/apidoc/openapi.json?open_to_api_key=true",
	}
	if sw == nil || sw.Paths == nil {
		return out
	}
	src := sw
	if in.OpenToAPIKeyOnly {
		src = mcubeapidoc.FilterSwaggerByOpenAPIKey(sw)
	}
	var all []OpenAPIOperationSummary
	tagStats := map[string]*OpenAPITagSummary{}
	for p, item := range src.Paths.Paths {
		collectOp(&all, tagStats, "GET", p, item.Get, in)
		collectOp(&all, tagStats, "POST", p, item.Post, in)
		collectOp(&all, tagStats, "PUT", p, item.Put, in)
		collectOp(&all, tagStats, "PATCH", p, item.Patch, in)
		collectOp(&all, tagStats, "DELETE", p, item.Delete, in)
	}
	out.Total = len(all)
	if in.Path != "" && in.Method != "" {
		for _, it := range all {
			if strings.EqualFold(it.Path, in.Path) && strings.EqualFold(it.Method, in.Method) {
				out.Items = []OpenAPIOperationSummary{it}
				out.Returned = 1
				out.Total = 1
				return out
			}
		}
		out.Items = nil
		out.Returned = 0
		out.Total = 0
		return out
	}
	matched := filterOps(all, in)
	out.Total = len(matched)
	if in.Query == "" && in.Tag == "" {
		out.Tags = topTags(tagStats, 24)
	}
	if len(matched) > in.Limit {
		out.Items = matched[:in.Limit]
	} else {
		out.Items = matched
	}
	out.Returned = len(out.Items)
	return out
}

func collectOp(
	dst *[]OpenAPIOperationSummary,
	tagStats map[string]*OpenAPITagSummary,
	method, path string,
	op *spec.Operation,
	in *OpenAPISearchRequest,
) {
	if op == nil {
		return
	}
	sum := summarizeOp(method, path, op)
	for _, t := range sum.Tags {
		st, ok := tagStats[t]
		if !ok {
			st = &OpenAPITagSummary{Name: t}
			tagStats[t] = st
		}
		st.Operations++
		if sum.OpenToAPIKey {
			st.OpenToAPIKey++
		}
	}
	if in.Tag != "" && !tagMatch(sum.Tags, in.Tag) {
		return
	}
	*dst = append(*dst, sum)
}

func summarizeOp(method, path string, op *spec.Operation) OpenAPIOperationSummary {
	sum := OpenAPIOperationSummary{
		Method:           method,
		Path:             path,
		OperationID:      strings.TrimSpace(op.ID),
		Summary:          strings.TrimSpace(op.Summary),
		Description:      truncate(strings.TrimSpace(op.Description), maxOpenAPIDescLen),
		Tags:             append([]string(nil), op.Tags...),
		OpenToAPIKey:     extBool(op, mcubeapidoc.ExtOpenToAPIKey),
		RequiredApproval: extBool(op, ExtRequiredApproval),
		Perm:             extString(op, mcubeapidoc.ExtPerm),
		Consumes:         append([]string(nil), op.Consumes...),
		Produces:         append([]string(nil), op.Produces...),
	}
	if sum.RequiredApproval {
		sum.NeedsApprovalHint = "调用将进入执行审批 pending，须人批准后带 X-Execution-Approval 重放"
	}
	for _, p := range op.Parameters {
		sum.Parameters = append(sum.Parameters, OpenAPIParamSummary{
			Name:        p.Name,
			In:          p.In,
			Required:    p.Required,
			Type:        paramType(p),
			Description: truncate(strings.TrimSpace(p.Description), 160),
		})
	}
	return sum
}

func filterOps(all []OpenAPIOperationSummary, in *OpenAPISearchRequest) []OpenAPIOperationSummary {
	if in.Query == "" {
		return all
	}
	q := strings.ToLower(in.Query)
	var out []OpenAPIOperationSummary
	for _, it := range all {
		if opMatchesQuery(it, q) {
			out = append(out, it)
		}
	}
	return out
}

func opMatchesQuery(it OpenAPIOperationSummary, q string) bool {
	hay := strings.ToLower(strings.Join([]string{
		it.Path,
		it.Method,
		it.OperationID,
		it.Summary,
		it.Description,
		strings.Join(it.Tags, " "),
		it.Perm,
	}, " "))
	return strings.Contains(hay, q)
}

func tagMatch(tags []string, want string) bool {
	want = strings.ToLower(want)
	for _, t := range tags {
		if strings.EqualFold(t, want) || strings.Contains(strings.ToLower(t), want) {
			return true
		}
	}
	return false
}

func topTags(m map[string]*OpenAPITagSummary, n int) []OpenAPITagSummary {
	out := make([]OpenAPITagSummary, 0, len(m))
	for _, v := range m {
		if v != nil {
			out = append(out, *v)
		}
	}
	// simple sort by operations desc
	for i := 0; i < len(out); i++ {
		for j := i + 1; j < len(out); j++ {
			if out[j].Operations > out[i].Operations {
				out[i], out[j] = out[j], out[i]
			}
		}
	}
	if len(out) > n {
		out = out[:n]
	}
	return out
}

func extString(op *spec.Operation, key string) string {
	if op == nil || op.Extensions == nil {
		return ""
	}
	v, ok := op.Extensions[key]
	if !ok || v == nil {
		return ""
	}
	s, _ := v.(string)
	return strings.TrimSpace(s)
}

func extBool(op *spec.Operation, key string) bool {
	if op == nil || op.Extensions == nil {
		return false
	}
	v, ok := op.Extensions[key]
	if !ok {
		return false
	}
	b, ok := v.(bool)
	return ok && b
}

func paramType(p spec.Parameter) string {
	if p.Type != "" {
		return p.Type
	}
	if p.Schema != nil && len(p.Schema.Type) > 0 {
		return strings.Join(p.Schema.Type, "|")
	}
	return ""
}

func truncate(s string, n int) string {
	if n <= 0 || len(s) <= n {
		return s
	}
	return s[:n] + "…"
}
