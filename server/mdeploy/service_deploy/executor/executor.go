package executor

import (
	"context"
	"fmt"
	"strings"

	"github.com/infraboard/shipdeck/server/cmdb/facility"
	deployunit "github.com/infraboard/shipdeck/server/mdeploy/deploy_unit"
	servicedeploy "github.com/infraboard/shipdeck/server/mdeploy/service_deploy"
)

func resolveRuntimeCredential(ctx context.Context, unit *deployunit.DeployUnit) (endpoint string, cred []byte, err error) {
	if unit == nil || strings.TrimSpace(unit.EnvironmentId) == "" {
		return "", nil, fmt.Errorf("deploy unit environment_id is required")
	}
	unit.Target.Normalize()
	endpoint, cred, _, err = facility.ResolveFacilityAccess(
		ctx,
		unit.EnvironmentId,
		facility.KIND_KUBERNETES,
		unit.Target.EffectiveFacilityRef(),
		unit.Target.EffectiveFacilityPool(),
	)
	return endpoint, cred, err
}

// ExecutionPath 部署执行路径。
type ExecutionPath string

const (
	PathNative   ExecutionPath = "native"
	PathPipeline ExecutionPath = "pipeline"
	PathNone     ExecutionPath = "none"
)

// ResolveExecutionPath 解析执行路径：显式 Pipeline > 单元注解 pipeline > 原生适配器 > 注册表默认模板。
func ResolveExecutionPath(
	unit *deployunit.DeployUnit,
	strategy servicedeploy.DEPLOY_STRATEGY,
	explicitPipeline string,
	resolvedTemplateID string,
) (ExecutionPath, string) {
	if v := strings.TrimSpace(explicitPipeline); v != "" {
		return PathPipeline, v
	}
	if unit != nil && unit.Annotations != nil {
		mode := strings.TrimSpace(unit.Annotations[servicedeploy.AnnotationExecutionMode])
		switch mode {
		case servicedeploy.ExecutionModePipeline:
			if tpl := strings.TrimSpace(resolvedTemplateID); tpl != "" {
				return PathPipeline, tpl
			}
			return PathNone, ""
		case servicedeploy.ExecutionModeNative:
			if Get(unit, strategy) != nil {
				return PathNative, ""
			}
			return PathNone, ""
		}
		// 显式声明流水线模板时走 Pipeline
		if tpl := strings.TrimSpace(unit.Annotations[servicedeploy.AnnotationPipelineTemplate]); tpl != "" {
			return PathPipeline, tpl
		}
		if tpl := strings.TrimSpace(unit.Annotations[servicedeploy.AnnotationPipelineTemplateLegacy]); tpl != "" {
			return PathPipeline, tpl
		}
	}
	if Get(unit, strategy) != nil {
		return PathNative, ""
	}
	if tpl := strings.TrimSpace(resolvedTemplateID); tpl != "" {
		return PathPipeline, tpl
	}
	return PathNone, ""
}

// ExecContext 执行器上下文。
type ExecContext struct {
	Unit     *deployunit.DeployUnit
	Deploy   *servicedeploy.ServiceDeploy
	ExtraEnv map[string]string
}

// Result 执行/同步结果。
type Result struct {
	Status  servicedeploy.DEPLOY_STATUS
	Message string
	Done    bool
}

// Executor 部署执行适配器：各平台/载体自行对接（K8s SDK、VM Agent、云 API…）。
type Executor interface {
	Name() string
	Supports(unit *deployunit.DeployUnit, strategy servicedeploy.DEPLOY_STRATEGY) bool
	Execute(ctx context.Context, ec *ExecContext) (*Result, error)
	Sync(ctx context.Context, ec *ExecContext) (*Result, error)
}

var registry []Executor

func Register(ex Executor) {
	if ex == nil {
		return
	}
	registry = append(registry, ex)
}

func Get(unit *deployunit.DeployUnit, strategy servicedeploy.DEPLOY_STRATEGY) Executor {
	for _, ex := range registry {
		if ex.Supports(unit, strategy) {
			return ex
		}
	}
	return nil
}

func Execute(ctx context.Context, ec *ExecContext) (*Result, error) {
	if ec == nil || ec.Unit == nil || ec.Deploy == nil {
		return nil, fmt.Errorf("executor context is incomplete")
	}
	ex := Get(ec.Unit, ec.Deploy.Strategy)
	if ex == nil {
		return nil, fmt.Errorf("no native executor for %s/%s strategy=%s",
			ec.Unit.Platform, ec.Unit.Kind, ec.Deploy.Strategy)
	}
	return ex.Execute(ctx, ec)
}

func Sync(ctx context.Context, ec *ExecContext) (*Result, error) {
	if ec == nil || ec.Unit == nil || ec.Deploy == nil {
		return nil, fmt.Errorf("executor context is incomplete")
	}
	ex := Get(ec.Unit, ec.Deploy.Strategy)
	if ex == nil {
		return nil, fmt.Errorf("no native executor for %s/%s", ec.Unit.Platform, ec.Unit.Kind)
	}
	return ex.Sync(ctx, ec)
}

func k8sNamespace(unit *deployunit.DeployUnit) string {
	if unit == nil {
		return "default"
	}
	ns := strings.TrimSpace(unit.Target.K8sNamespace)
	if ns == "" {
		return "default"
	}
	return ns
}

func k8sDeploymentName(unit *deployunit.DeployUnit) string {
	if unit == nil {
		return ""
	}
	if unit.WorkloadSpec.KindSpec != nil {
		if v, ok := unit.WorkloadSpec.KindSpec["deployment_name"].(string); ok && strings.TrimSpace(v) != "" {
			return strings.TrimSpace(v)
		}
	}
	return unit.Name
}

func k8sContainerName(unit *deployunit.DeployUnit) string {
	if unit != nil && unit.WorkloadSpec.KindSpec != nil {
		if v, ok := unit.WorkloadSpec.KindSpec["container_name"].(string); ok {
			return strings.TrimSpace(v)
		}
	}
	return ""
}

func buildImage(ref, tag string) string {
	ref = strings.TrimSpace(ref)
	tag = strings.TrimSpace(tag)
	if tag == "" {
		return ref
	}
	if strings.Contains(tag, "/") || strings.Contains(tag, ":") || strings.Contains(tag, "@") {
		return tag
	}
	if ref == "" {
		return tag
	}
	sep := ":"
	if strings.Contains(ref, "@") {
		sep = "@"
	}
	return ref + sep + tag
}

// ArtifactRepository 从制品 URI / 短 repository 得到带 registry 的仓库路径（无 tag/digest）。
// 优先 URI：手动登记常把 repository 写成 demo-shop-api，真正可拉的是 127.0.0.1:5001/demo-shop-api。
func ArtifactRepository(uri, repository string) string {
	uri = strings.TrimSpace(uri)
	repository = strings.TrimSpace(repository)
	if uri != "" {
		if repo := imageRepository(uri, ""); repo != "" {
			return repo
		}
		return uri
	}
	return repository
}

// PinnedImage 优先用钉住的 digest 拼 repo@sha256:…，避免回滚只滚可移动 tag。
func PinnedImage(ref, tag, digest string) string {
	digest = normalizeImageDigest(digest)
	repo := imageRepository(ref, tag)
	if digest != "" && repo != "" && !strings.Contains(digest, "/") {
		return repo + "@" + digest
	}
	if digest != "" && strings.Contains(digest, "/") {
		return digest
	}
	return buildImage(ref, tag)
}

func normalizeImageDigest(d string) string {
	d = strings.TrimSpace(d)
	if d == "" {
		return ""
	}
	if i := strings.LastIndex(d, "@"); i >= 0 {
		d = strings.TrimSpace(d[i+1:])
	}
	if d == "" {
		return ""
	}
	if strings.HasPrefix(d, "sha256:") {
		return d
	}
	if len(d) == 64 && isHexDigest(d) {
		return "sha256:" + d
	}
	return d
}

func imageRepository(ref, tag string) string {
	img := buildImage(ref, tag)
	if img == "" {
		return strings.TrimSpace(ref)
	}
	if i := strings.LastIndex(img, "@"); i >= 0 {
		return img[:i]
	}
	if i := strings.LastIndex(img, ":"); i >= 0 {
		after := img[i+1:]
		if !strings.Contains(after, "/") {
			return img[:i]
		}
	}
	return img
}

func isHexDigest(s string) bool {
	for _, c := range s {
		if (c >= '0' && c <= '9') || (c >= 'a' && c <= 'f') || (c >= 'A' && c <= 'F') {
			continue
		}
		return false
	}
	return true
}
