package template

import (
	"context"
	"strings"

	"github.com/infraboard/shipdeck/server/mcenter/namespace"

	"github.com/infraboard/mcube/v2/exception"
)

// ResolveForRun 按调用方空间取模板；若不存在则回退到 system 公开平台模板（引用运行 / platform_ref）。
func ResolveForRun(ctx context.Context, templateID, callerNS string) (*Template, error) {
	tid := strings.TrimSpace(templateID)
	if tid == "" {
		return nil, exception.NewBadRequest("template_id required")
	}
	ns := strings.TrimSpace(callerNS)
	svc := GetService()
	if ns != "" && ns != namespace.SYSTEM_NS_CODE {
		tpl, err := svc.DescribeTemplate(ctx, &DescribeTemplateRequest{Id: tid, Namespace: ns})
		if err == nil {
			return tpl, nil
		}
		if !exception.IsNotFoundError(err) {
			return nil, err
		}
	}
	tpl, err := svc.DescribeTemplate(ctx, &DescribeTemplateRequest{
		Id:        tid,
		Namespace: namespace.SYSTEM_NS_CODE,
	})
	if err != nil {
		return nil, err
	}
	if ns != "" && ns != namespace.SYSTEM_NS_CODE {
		if !tpl.IsPublicValue() {
			return nil, exception.NewNotFound("template %s not found", tid)
		}
	}
	return tpl, nil
}
