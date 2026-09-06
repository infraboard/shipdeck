package facility

import (
	"context"
	"fmt"
	"strings"

	"github.com/infraboard/shipdeck/server/flow/secret"
	"github.com/infraboard/shipdeck/server/pkg/kube"

	"github.com/infraboard/mcube/v2/exception"
)

// ProbeKubernetesRequest 新建/编辑 K8s 设施前探测集群连通性。
type ProbeKubernetesRequest struct {
	EnvironmentId      string `json:"environment_id" description:"环境 Id"`
	CredentialSecretId string `json:"credential_secret_id" validate:"required" description:"凭证 Secret Id"`
	FacilityId         string `json:"facility_id" description:"设施 Id"`
	FacilityName       string `json:"facility_name" description:"facility name"`
}

func (r *ProbeKubernetesRequest) Normalize() {
	if r == nil {
		return
	}
	r.EnvironmentId = strings.TrimSpace(r.EnvironmentId)
	r.CredentialSecretId = strings.TrimSpace(r.CredentialSecretId)
	r.FacilityId = strings.TrimSpace(r.FacilityId)
	r.FacilityName = strings.TrimSpace(r.FacilityName)
}

func (r *ProbeKubernetesRequest) Validate() error {
	if r == nil {
		return exception.NewBadRequest("request is required")
	}
	r.Normalize()
	if r.CredentialSecretId == "" {
		return exception.NewBadRequest("credential_secret_id is required")
	}
	return nil
}

// ProbeKubernetesResult 探测结果；连通成功后前端可回填接入信息。
type ProbeKubernetesResult struct {
	Connected     bool   `json:"connected" description:"connected"`
	Address       string `json:"address" description:"地址"`
	Host          string `json:"host" description:"host"`
	Port          int    `json:"port" description:"port"`
	Protocol      string `json:"protocol" description:"protocol"`
	Version       string `json:"version" description:"版本"`
	Context       string `json:"context" description:"context"`
	Cluster       string `json:"cluster" description:"cluster"`
	SuggestedName string `json:"suggested_name" description:"suggested name"`
	Message       string `json:"message,omitempty" description:"说明信息"`
}

// ProbeKubernetes 关联 kubeconfig Secret，解析并调用 /version 检查连通性。
func ProbeKubernetes(ctx context.Context, req *ProbeKubernetesRequest) (*ProbeKubernetesResult, error) {
	if err := req.Validate(); err != nil {
		return nil, err
	}

	secReq := secret.NewGetSecretForResourceRequest(
		req.CredentialSecretId,
		secret.RESOURCE_FACILITY,
		req.FacilityId,
		req.FacilityName,
	)
	secReq.ExpectedDomain = secret.DOMAIN_OPS
	sec, err := secret.GetService().GetSecretForResource(ctx, secReq)
	if err != nil {
		return nil, err
	}
	if sec == nil {
		return nil, exception.NewNotFound("secret not found")
	}
	if secret.NormalizeKind(sec.SecretKind) != secret.KindKubeconfig {
		return nil, exception.NewBadRequest("请选择 kubeconfig 类型的 Secret")
	}

	probe, err := kube.ProbeCredential(ctx, []byte(sec.SecretValue))
	if err != nil {
		return nil, err
	}

	out := &ProbeKubernetesResult{
		Connected: probe.Connected,
		Message:   probe.Error,
	}
	if probe.Info != nil {
		out.Address = probe.Info.Server
		out.Host = probe.Info.Host
		out.Port = probe.Info.Port
		out.Protocol = probe.Info.Protocol
		out.Context = probe.Info.CurrentContext
		out.Cluster = probe.Info.ClusterName
		out.SuggestedName = suggestK8sFacilityName(probe.Info)
	}
	if probe.Version != nil {
		out.Version = strings.TrimSpace(probe.Version.GitVersion)
		if out.Version == "" {
			out.Version = fmt.Sprintf("v%s.%s", probe.Version.Major, probe.Version.Minor)
		}
	}
	if out.Connected {
		out.Message = fmt.Sprintf("集群连通正常（%s）", out.Version)
	}
	return out, nil
}

func suggestK8sFacilityName(info *kube.KubeconfigInfo) string {
	if info == nil {
		return ""
	}
	if name := strings.TrimSpace(info.ClusterName); name != "" {
		return sanitizeFacilityName(name)
	}
	if name := strings.TrimSpace(info.CurrentContext); name != "" {
		return sanitizeFacilityName(name)
	}
	return ""
}

func sanitizeFacilityName(raw string) string {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return ""
	}
	var b strings.Builder
	for _, r := range raw {
		switch {
		case r >= 'a' && r <= 'z', r >= '0' && r <= '9', r == '-', r == '_':
			b.WriteRune(r)
		case r >= 'A' && r <= 'Z':
			b.WriteRune(r + ('a' - 'A'))
		default:
			b.WriteRune('-')
		}
	}
	return strings.Trim(b.String(), "-")
}
