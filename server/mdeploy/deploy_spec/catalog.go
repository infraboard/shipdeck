package deployspec

import "github.com/infraboard/shipdeck/server/pkg/catalog"

type CatalogResponse struct {
	Modes    []*catalog.Option `json:"modes" description:"模式枚举"`
	Profiles []*catalog.Option `json:"profiles" description:"画像枚举"`
	Sizes    []*catalog.Option `json:"sizes" description:"规格档枚举"`
	Presets  []PresetMeta      `json:"presets" description:"预置列表"`
}

func DefaultCatalog() *CatalogResponse {
	return &CatalogResponse{
		Modes:    ModeOptions(),
		Profiles: ProfileOptions(),
		Sizes:    SizeOptions(),
		Presets:  AllPresets(),
	}
}
