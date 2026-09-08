package secret

import (
	"strings"
)

// PlatformCINameStatus 单个约定名开通状态。
type PlatformCINameStatus struct {
	Name        string `json:"name"`
	Present     bool   `json:"present"`
	IsReference bool   `json:"is_reference"`
	Managed     bool   `json:"managed"`
	Ready       bool   `json:"ready" description:"可被流水线解析使用（存在且为 reference）"`
	Message     string `json:"message,omitempty"`
}

// PlatformCIStatus 业务空间平台 CI 凭据就绪摘要。
type PlatformCIStatus struct {
	Namespace string                 `json:"namespace"`
	Domain    DOMAIN                 `json:"domain"`
	Ready     bool                   `json:"ready"`
	Missing   []string               `json:"missing"`
	Items     []PlatformCINameStatus `json:"items"`
}

// BuildPlatformCIStatus 根据本空间 Secret 列表汇总开通状态。
func BuildPlatformCIStatus(ns string, domain DOMAIN, items []*Secret) *PlatformCIStatus {
	ns = strings.TrimSpace(ns)
	domain = NormalizeDomain(domain)
	if domain == "" {
		domain = DOMAIN_DELIVERY
	}
	byName := map[string]*Secret{}
	for _, s := range items {
		if s == nil {
			continue
		}
		n := strings.TrimSpace(s.SecretName)
		if n == "" {
			continue
		}
		byName[n] = s
	}
	out := &PlatformCIStatus{
		Namespace: ns,
		Domain:    domain,
		Missing:   []string{},
		Items:     make([]PlatformCINameStatus, 0, len(PlatformCISecretNames())),
	}
	allReady := true
	for _, name := range PlatformCISecretNames() {
		st := PlatformCINameStatus{Name: name}
		ins := byName[name]
		if ins == nil {
			st.Message = "未开通"
			st.Ready = false
			allReady = false
			out.Missing = append(out.Missing, name)
			out.Items = append(out.Items, st)
			continue
		}
		st.Present = true
		st.IsReference = IsReferenceKind(ins.SecretKind)
		st.Managed = IsManagedPlatformCIRef(ins)
		if !st.IsReference {
			st.Ready = false
			st.Message = "本空间已有同名值类型凭证，无法作为平台 CI 引用"
			allReady = false
		} else if strings.TrimSpace(ins.RefSecretId) == "" {
			st.Ready = false
			st.Message = "引用缺少目标"
			allReady = false
			out.Missing = append(out.Missing, name)
		} else {
			st.Ready = true
			if st.Managed {
				st.Message = "托管引用已就绪"
			} else {
				st.Message = "引用已就绪（建议开通以托管化）"
			}
		}
		out.Items = append(out.Items, st)
	}
	out.Ready = allReady && len(out.Missing) == 0
	return out
}
