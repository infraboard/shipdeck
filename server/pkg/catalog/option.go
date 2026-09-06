// Package catalog 提供跨模块统一的字典选项契约。
// 业务枚举的中文标签 / 说明由各模块 catalog.go 维护，经 GET /{module}/catalog 下发，
// 前端禁止再维护一份 OPTIONS 常量。
package catalog

// Option 枚举选项（前端下拉 / 展示标签的唯一数据源）。
type Option struct {
	// 取值（与库内字段一致）
	Value string `json:"value" description:"取值（与库内字段一致）"`
	// 中文展示名
	Label string `json:"label" description:"中文展示名"`
	// 可选说明（表单旁注、长描述）
	Description string `json:"description,omitempty" description:"可选说明（表单旁注、长描述）"`
	// 可选短提示（tooltip / select hint）
	Hint string `json:"hint,omitempty" description:"可选短提示（tooltip / select hint）"`
	// 可选长文案（生命周期说明等）
	Detail string `json:"detail,omitempty" description:"可选长文案（生命周期说明等）"`
	// 可选 UI 色名（如 arcoblue / red；纯展示，后端可省略）
	Color string `json:"color,omitempty" description:"可选 UI 色名（如 arcoblue / red；纯展示，后端可省略）"`
	// 选项是否禁用（预留能力等）
	Disabled bool `json:"disabled,omitempty" description:"选项是否禁用（预留能力等）"`
	// 分组键（如 recommended / optional）
	Group string `json:"group,omitempty" description:"分组键（如 recommended / optional）"`
}

// Opt 构造选项；可用 Desc/Hint/Detail/Color/Disabled/Group 追加字段。
func Opt(value, label string, mutators ...func(*Option)) *Option {
	o := &Option{Value: value, Label: label}
	for _, m := range mutators {
		if m != nil {
			m(o)
		}
	}
	return o
}

func Desc(s string) func(*Option)     { return func(o *Option) { o.Description = s } }
func Hint(s string) func(*Option)     { return func(o *Option) { o.Hint = s } }
func Detail(s string) func(*Option)   { return func(o *Option) { o.Detail = s } }
func Color(s string) func(*Option)    { return func(o *Option) { o.Color = s } }
func Disabled(v bool) func(*Option)   { return func(o *Option) { o.Disabled = v } }
func Group(s string) func(*Option)    { return func(o *Option) { o.Group = s } }

// LabelOf 在选项列表中查找展示名；未命中返回原值或 fallback。
func LabelOf(options []*Option, value, fallback string) string {
	for _, o := range options {
		if o != nil && o.Value == value {
			return o.Label
		}
	}
	if value != "" {
		return value
	}
	if fallback != "" {
		return fallback
	}
	return "-"
}
