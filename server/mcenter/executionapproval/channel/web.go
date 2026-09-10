package channel

import (
	"context"
	"fmt"
)

func init() {
	Register(&WebAdapter{})
}

// WebAdapter 站内深链（默认通道）。
type WebAdapter struct{}

func (a *WebAdapter) Kind() string { return KindWeb }

func (a *WebAdapter) Notify(_ context.Context, req *NotifyRequest) (*Link, error) {
	if req == nil || req.Pending == nil {
		return nil, fmt.Errorf("pending required")
	}
	path := req.WebPath
	if path == "" {
		path = fmt.Sprintf("/execution-approvals/%d", req.Pending.Id)
	}
	return &Link{
		Channel: KindWeb,
		URL:     path,
		Enabled: true,
		Message: "在平台「执行审批」中处理",
	}, nil
}

// DefaultWebPath 生成与前端 ProjectExecutionApprovals 对齐的相对路径。
func DefaultWebPath(nsID uint64, pendingID uint64) string {
	if nsID == 0 {
		return fmt.Sprintf("/execution-approvals?status=pending&focus=%d", pendingID)
	}
	return fmt.Sprintf("/projects/%d/execution-approvals?status=pending&focus=%d", nsID, pendingID)
}
