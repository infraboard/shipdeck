package job

import "sort"

type RunParam struct {
	// 参数序号, 用于排序（从 1 开始）
	Number int `json:"number" description:"参数序号, 用于排序（从 1 开始）"`
	// 可选/必传
	Required bool `json:"required" description:"可选/必传"`
	// 参数名称
	Name string `json:"name" validate:"required" description:"参数名称"`
	// 参数描述
	NameDesc string `json:"name_desc" description:"参数描述"`
	// 设置了值后，不允许修改, 用于控制流水线模版变量
	ReadOnly bool `json:"read_only" description:"设置了值后，不允许修改, 用于控制流水线模版变量"`
	// 值类型
	ValueType PARAM_VALUE_TYPE `json:"value_type" description:"值类型"`
	// 枚举值的选项
	EnumOptions []*EnumOption `json:"enum_options" description:"枚举值的选项"`
	// 值的样例
	Example string `json:"example" description:"值的样例"`
	// 默认值, task运行时如果未传人，会填充默认值
	Value string `json:"value" description:"默认值, task运行时如果未传人，会填充默认值"`
	// 值描述
	ValueDesc string `json:"value_desc" description:"值描述"`
	// 是否隐藏 当参数过多时，隐藏一些参数，类似于高级配置
	IsHidden bool `json:"is_hidden" description:"是否隐藏 当参数过多时，隐藏一些参数，类似于高级配置"`
	// 是否废弃
	Deprecate bool `json:"deprecate" description:"是否废弃"`
	// 废弃说明
	DeprecateDesc string `json:"deprecate_desc" description:"废弃说明"`
	// 参数标签
	Lable map[string]string `json:"label" description:"参数标签"`
	// 扩展属性
	Extensions map[string]string `json:"extensions" description:"扩展属性"`
}

func (r *RunParam) IsMatchLabel(key, valut string) bool {
	return r.Lable[key] == valut
}

func (r *RunParam) SetLabel(key, value string) *RunParam {
	if r.Lable == nil {
		r.Lable = map[string]string{}
	}
	r.Lable[key] = value
	return r
}

// RenumberParams 按当前切片顺序重写序号（从 1 开始）
func RenumberParams(params []*RunParam) {
	for i, p := range params {
		if p == nil {
			continue
		}
		p.Number = i + 1
	}
}

// SortParamsByNumber 按序号升序排列；序号相同则保持相对顺序
func SortParamsByNumber(params []*RunParam) {
	if len(params) <= 1 {
		return
	}
	sort.SliceStable(params, func(i, j int) bool {
		left, right := params[i], params[j]
		if left == nil {
			return false
		}
		if right == nil {
			return true
		}
		return left.Number < right.Number
	})
}

type EnumOption struct {
	// 选项的说明
	Label string `json:"label" description:"选项的说明"`
	// 选项的值
	Value string `json:"value" validate:"required" description:"选项的值"`
	// 扩展属性
	Extensions map[string]string `json:"extensions" description:"扩展属性"`
}

// OutputResult Job 输出描述（定义任务产出字段，非运行时入参）
type OutputResult struct {
	// 参数序号, 用于排序（从 1 开始）
	Number int `json:"number" description:"参数序号, 用于排序（从 1 开始）"`
	// 参数名称
	Name string `json:"name" validate:"required" description:"参数名称"`
	// 参数描述
	NameDesc string `json:"name_desc" description:"参数描述"`
	// 值类型
	ValueType PARAM_VALUE_TYPE `json:"value_type" description:"值类型"`
	// 值的样例
	ValueExample string `json:"value_example" description:"值的样例"`
	// 参数标签
	Label map[string]string `json:"label" description:"参数标签"`
	// 扩展属性
	Extensions map[string]string `json:"extensions" description:"扩展属性"`
}

// RenumberOutputResults 按当前切片顺序重写输出序号（从 1 开始）
func RenumberOutputResults(items []*OutputResult) {
	for i, item := range items {
		if item == nil {
			continue
		}
		item.Number = i + 1
	}
}

// SortOutputResultsByNumber 按序号升序排列输出描述
func SortOutputResultsByNumber(items []*OutputResult) {
	if len(items) <= 1 {
		return
	}
	sort.SliceStable(items, func(i, j int) bool {
		left, right := items[i], items[j]
		if left == nil {
			return false
		}
		if right == nil {
			return true
		}
		return left.Number < right.Number
	})
}

// RunnerParam 执行器运行参数（RunnerSpec）
type RunnerParam struct {
	// 参数序号, 用于排序（从 1 开始）
	Number int `json:"number" description:"参数序号, 用于排序（从 1 开始）"`
	// 可选/必传
	Required bool `json:"required" description:"可选/必传"`
	// 参数名称
	Name string `json:"name" validate:"required" description:"参数名称"`
	// 参数描述
	NameDesc string `json:"name_desc" description:"参数描述"`
	// 值类型
	ValueType PARAM_VALUE_TYPE `json:"value_type" description:"值类型"`
	// 枚举值的选项
	EnumOptions []*EnumOption `json:"enum_options" description:"枚举值的选项"`
	// 值的样例
	Example string `json:"example" description:"值的样例"`
	// 默认值, task运行时如果未传人，会填充默认值
	Value string `json:"value" description:"默认值, task运行时如果未传人，会填充默认值"`
	// 值描述
	ValueDesc string `json:"value_desc" description:"值描述"`
	// 是否隐藏（高级配置）
	IsHidden bool `json:"is_hidden" description:"是否隐藏（高级配置）"`
	// 参数标签
	Lable map[string]string `json:"label" description:"参数标签"`
	// 扩展属性
	Extensions map[string]string `json:"extensions" description:"扩展属性"`
}

// RenumberRunnerParams 按当前切片顺序重写执行器参数序号
func RenumberRunnerParams(params []*RunnerParam) {
	for i, p := range params {
		if p == nil {
			continue
		}
		p.Number = i + 1
	}
}

// SortRunnerParamsByNumber 按序号升序排列执行器参数
func SortRunnerParamsByNumber(params []*RunnerParam) {
	if len(params) <= 1 {
		return
	}
	sort.SliceStable(params, func(i, j int) bool {
		left, right := params[i], params[j]
		if left == nil {
			return false
		}
		if right == nil {
			return true
		}
		return left.Number < right.Number
	})
}

// CloneRunnerParams 深拷贝执行器参数模板（用于 catalog 下发）
func CloneRunnerParams(params []*RunnerParam) []*RunnerParam {
	out := make([]*RunnerParam, 0, len(params))
	for _, p := range params {
		if p == nil {
			continue
		}
		cp := *p
		if p.EnumOptions != nil {
			cp.EnumOptions = append([]*EnumOption{}, p.EnumOptions...)
		}
		if p.Lable != nil {
			cp.Lable = map[string]string{}
			for k, v := range p.Lable {
				cp.Lable[k] = v
			}
		}
		if p.Extensions != nil {
			cp.Extensions = map[string]string{}
			for k, v := range p.Extensions {
				cp.Extensions[k] = v
			}
		}
		out = append(out, &cp)
	}
	return out
}
