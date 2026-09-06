package artifact

import "github.com/infraboard/shipdeck/server/pkg/catalog"

type CatalogResponse struct {
	Types           []*catalog.Option `json:"types" description:"类型枚举"`
	Statuses        []*catalog.Option `json:"statuses" description:"状态枚举"`
	Variants        []*catalog.Option `json:"variants" description:"变体枚举"`
	Platforms       []*catalog.Option `json:"platforms" description:"平台枚举"`
	Priorities      []*catalog.Option `json:"priorities" description:"优先级枚举"`
	EvidenceKinds   []*catalog.Option `json:"evidence_kinds" description:"证据类型枚举"`
	EvidenceStatuses []*catalog.Option `json:"evidence_statuses" description:"证据状态枚举"`
	QualityOnFails  []*catalog.Option `json:"quality_on_fails" description:"质量失败策略枚举"`
}

func DefaultCatalog() *CatalogResponse {
	return &CatalogResponse{
		Types:            TypeOptions(),
		Statuses:         StatusOptions(),
		Variants:         VariantOptions(),
		Platforms:        PlatformOptions(),
		Priorities:       PriorityOptions(),
		EvidenceKinds:    EvidenceKindOptions(),
		EvidenceStatuses: EvidenceStatusOptions(),
		QualityOnFails:   QualityOnFailOptions(),
	}
}
