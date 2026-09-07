package template

// CatalogOption 模板技术栈目录项（静态定义，与 Job Runner catalog 独立）。
type CatalogOption struct {
	Name        string   `json:"name" description:"名称"`
	Description string   `json:"description,omitempty" description:"描述"`
	SubCatalog  []string `json:"sub_catalog,omitempty" description:"sub catalog"`
}

// CatalogOptionsResponse 技术栈目录响应。
type CatalogOptionsResponse struct {
	Items []*CatalogOption `json:"items" description:"列表项"`
}

// DefaultCatalogOptions 返回内置技术栈选项。
func DefaultCatalogOptions() *CatalogOptionsResponse {
	return &CatalogOptionsResponse{
		Items: []*CatalogOption{
			{Name: CatalogWildcard, Description: "不限定技术栈"},
			{Name: "golang", Description: "Go", SubCatalog: []string{"api", "cli"}},
			{Name: "java", Description: "Java", SubCatalog: []string{"spring", "maven"}},
			{Name: "nodejs", Description: "Node.js", SubCatalog: []string{"frontend", "backend"}},
			{Name: "web", Description: "Web / SPA 控制台", SubCatalog: []string{"ci", "image", "spa"}},
			{Name: "python", Description: "Python", SubCatalog: []string{"django", "fastapi"}},
			{Name: "ios", Description: "iOS"},
			{Name: "android", Description: "Android"},
		},
	}
}
