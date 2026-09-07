package pipeline

import (
	"fmt"
	"net/url"
	"strings"

	"github.com/infraboard/shipdeck/server/flow/task"
)

// WorkspaceDriver Pipeline SharedDir 后端策略（Phase 3）。
type WorkspaceDriver interface {
	Backend() WORKSPACE_BACKEND
	// SoftAffinity true：亲和仅偏好，可换机。
	SoftAffinity() bool
	// ObjectURI 本次运行对象地址；local 为空。
	ObjectURI(pipelineTaskID string) string
}

type localWorkspaceDriver struct{}

func (localWorkspaceDriver) Backend() WORKSPACE_BACKEND { return WORKSPACE_BACKEND_LOCAL }
func (localWorkspaceDriver) SoftAffinity() bool         { return false }
func (localWorkspaceDriver) ObjectURI(string) string     { return "" }

type objectStorageWorkspaceDriver struct {
	prefix string
}

func (d objectStorageWorkspaceDriver) Backend() WORKSPACE_BACKEND {
	return WORKSPACE_BACKEND_OBJECT_STORAGE
}
func (d objectStorageWorkspaceDriver) SoftAffinity() bool { return true }
func (d objectStorageWorkspaceDriver) ObjectURI(pipelineTaskID string) string {
	return ResolveWorkspaceObjectURI(d.prefix, pipelineTaskID)
}

// WorkspaceDriverFor 按 Pipeline 配置返回驱动。
func WorkspaceDriverFor(p *PipelineTask) WorkspaceDriver {
	if p == nil {
		return localWorkspaceDriver{}
	}
	switch NormalizeWorkspaceBackend(p.WorkspaceBackend) {
	case WORKSPACE_BACKEND_OBJECT_STORAGE:
		return objectStorageWorkspaceDriver{prefix: strings.TrimSpace(p.WorkspaceObjectURI)}
	default:
		return localWorkspaceDriver{}
	}
}

// ResolveWorkspaceObjectURI 拼完整对象 URL：{prefix}/{pipelineId}.tar.gz
func ResolveWorkspaceObjectURI(prefix, pipelineTaskID string) string {
	prefix = strings.TrimSpace(strings.TrimRight(prefix, "/"))
	pipelineTaskID = strings.TrimSpace(pipelineTaskID)
	if prefix == "" || pipelineTaskID == "" {
		return ""
	}
	return prefix + "/" + pipelineTaskID + ".tar.gz"
}

// ValidateWorkspaceObjectURI object_storage 时校验 URI（Phase 3：仅 http/https）。
func ValidateWorkspaceObjectURI(raw string) error {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return fmt.Errorf("workspace_backend=object_storage 时必须配置 workspace_object_uri（http/https 前缀）")
	}
	u, err := url.Parse(raw)
	if err != nil {
		return fmt.Errorf("workspace_object_uri 无效: %w", err)
	}
	switch strings.ToLower(u.Scheme) {
	case "http", "https":
		if u.Host == "" {
			return fmt.Errorf("workspace_object_uri 缺少 host")
		}
		return nil
	case "s3":
		return fmt.Errorf("暂不内置 s3:// 客户端；请使用 http(s) 兼容网关，或保持 workspace_backend=local")
	default:
		return fmt.Errorf("workspace_object_uri 仅支持 http/https，当前 scheme=%s", u.Scheme)
	}
}

// InjectWorkspaceEnv 写入步骤环境：WORKSPACE_BACKEND / WORKSPACE_URI / WORKSPACE_SYNC。
func InjectWorkspaceEnv(p *PipelineTask, t *task.Task) {
	if p == nil || t == nil {
		return
	}
	t.InitEmbeddedFields()
	if t.InputParams == nil {
		t.InputParams = map[string]string{}
	}
	drv := WorkspaceDriverFor(p)
	t.InputParams["WORKSPACE_BACKEND"] = string(drv.Backend())
	if uri := drv.ObjectURI(p.Id); uri != "" {
		t.InputParams["WORKSPACE_URI"] = uri
		t.InputParams["WORKSPACE_SYNC"] = "1"
	} else {
		delete(t.InputParams, "WORKSPACE_URI")
		delete(t.InputParams, "WORKSPACE_SYNC")
	}
}
