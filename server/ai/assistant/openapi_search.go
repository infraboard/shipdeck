package assistant

import (
	"context"

	"github.com/infraboard/mcube/v2/exception"
	shipapidoc "github.com/infraboard/shipdeck/server/docs/apidoc"
)

// SearchOpenAPI 供页内助手 / MCP 查接口文档（不返回整份 openapi.json）。
func SearchOpenAPI(ctx context.Context, in *OpenAPISearchRequest) (*OpenAPISearchResponse, error) {
	_ = ctx
	if in == nil {
		return nil, exception.NewBadRequest("request is required")
	}
	in.Normalize()
	sw, err := shipapidoc.GetSwagger()
	if err != nil {
		return nil, exception.NewInternalServerError("load openapi: %s", err.Error())
	}
	out := shipapidoc.SearchOpenAPI(sw, in)
	EnrichOpenAPISearchWithGrants(ctx, out)
	return out, nil
}
