package secret

import (
	"strings"

	"github.com/infraboard/shipdeck/server/mcenter/namespace"

	"github.com/infraboard/mcube/v2/exception"
)

// 平台 CI 约定 Secret 名（与模板 / 开通 API 同源）。
const (
	PlatformCISecretDevOpsAPIToken = "devops_api_token"
	PlatformCISecretRegistry       = "registry"

	LabelSourcePlatformCI = "platform_ci"
	LabelManagedTrue      = "true"
	LabelKeySource        = "source"
	LabelKeyManaged       = "managed"
)

// PlatformCISecretNames 开通平台 CI 时批量处理的约定名。
func PlatformCISecretNames() []string {
	return []string{PlatformCISecretDevOpsAPIToken, PlatformCISecretRegistry}
}

// IsPlatformCISecretName 是否平台 CI 保留名。
func IsPlatformCISecretName(name string) bool {
	n := strings.TrimSpace(name)
	for _, x := range PlatformCISecretNames() {
		if n == x {
			return true
		}
	}
	return false
}

// IsManagedPlatformCIRef 是否托管平台 CI 引用（服务端权威标签）。
func IsManagedPlatformCIRef(s *Secret) bool {
	if s == nil || !IsReferenceKind(s.SecretKind) {
		return false
	}
	if s.SecretLabel == nil {
		return false
	}
	return strings.EqualFold(strings.TrimSpace(s.SecretLabel[LabelKeyManaged]), LabelManagedTrue) &&
		strings.TrimSpace(s.SecretLabel[LabelKeySource]) == LabelSourcePlatformCI
}

// MarkManagedPlatformCIRef 写入托管标签（开通 API 专用）。
func MarkManagedPlatformCIRef(spec *CreateSecretSpec) {
	if spec == nil {
		return
	}
	spec.SecretLabel = EnsureManagedPlatformCILabels(spec.SecretLabel)
	spec.SecretKind = KindReference
	spec.SecretValue = ""
	spec.SharePolicy = SharePolicy{Mode: SHARE_NONE, AllowedNamespaces: []string{}}
}

// EnsureManagedPlatformCILabels 仅补齐托管标签，不改密文/策略。
func EnsureManagedPlatformCILabels(labels map[string]string) map[string]string {
	if labels == nil {
		labels = map[string]string{}
	}
	labels[LabelKeySource] = LabelSourcePlatformCI
	labels[LabelKeyManaged] = LabelManagedTrue
	labels["kind"] = KindReference
	return labels
}

// RejectUnauthorizedPlatformCICreate 普通 Create 禁止占用约定名 / 伪造托管标签。
// 系统空间可直接创建约定名密文（再 Share）；业务空间只能走「开通平台 CI」引用。
func RejectUnauthorizedPlatformCICreate(spec *CreateSecretSpec) error {
	if spec == nil {
		return nil
	}
	name := strings.TrimSpace(spec.SecretName)
	ns := strings.TrimSpace(spec.Namespace)
	if IsPlatformCISecretName(name) && ns != namespace.SYSTEM_NS_CODE {
		return exception.NewBadRequest(
			"secret_name %q 为平台 CI 保留名，请使用「开通平台 CI」接口创建托管引用", name,
		)
	}
	if spec.SecretLabel != nil {
		src := strings.TrimSpace(spec.SecretLabel[LabelKeySource])
		managed := strings.TrimSpace(spec.SecretLabel[LabelKeyManaged])
		if src == LabelSourcePlatformCI || strings.EqualFold(managed, LabelManagedTrue) {
			return exception.NewBadRequest("禁止通过普通创建伪造 platform_ci / managed 标签；请使用开通平台 CI")
		}
	}
	return nil
}

// RejectManagedPlatformCIMutation 托管引用禁止改绑 / 改类型 / 写密文 / Share。
func RejectManagedPlatformCIMutation(ins *Secret, nextKind, nextRef, nextValue string, shareTouched bool) error {
	if !IsManagedPlatformCIRef(ins) {
		return nil
	}
	if shareTouched {
		return exception.NewBadRequest("托管平台 CI 引用禁止设置 SharePolicy")
	}
	if strings.TrimSpace(nextKind) != "" && !IsReferenceKind(nextKind) {
		return exception.NewBadRequest("托管平台 CI 引用禁止改为值类型")
	}
	if nextRef != "" && strings.TrimSpace(nextRef) != strings.TrimSpace(ins.RefSecretId) {
		return exception.NewBadRequest("托管平台 CI 引用已冻结，禁止改绑 ref_secret_id")
	}
	if strings.TrimSpace(nextValue) != "" && strings.TrimSpace(nextValue) != MaskedValue {
		return exception.NewBadRequest("托管平台 CI 引用禁止写入本地密文")
	}
	return nil
}
