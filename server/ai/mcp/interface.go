package mcp

import (
	"context"

	"github.com/infraboard/mcube/v2/ioc"
)

// APP_NAME IoC 名（MCP 进程/旁路；P1）。
const APP_NAME = "ai_mcp"

func GetService() Service {
	return ioc.Controller().Get(APP_NAME).(Service)
}

func TryService() Service {
	defer func() { _ = recover() }()
	v := ioc.Controller().Get(APP_NAME)
	if v == nil {
		return nil
	}
	s, _ := v.(Service)
	return s
}

// ToolSpec MCP Tool 描述（schema 枚举走后端 catalog，禁止写死第二份）。
type ToolSpec struct {
	Name        string `json:"name"`
	Description string `json:"description"`
}

// Service 外部 IDE MCP 适配。
type Service interface {
	ToolSpecs(ctx context.Context) ([]ToolSpec, error)
}
