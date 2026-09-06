package pipeline

import "strings"

// PipelineRunParam 流水线运行级入参。
type PipelineRunParam struct {
	Name  string `json:"name" description:"名称"`
	Value string `json:"value" description:"值"`
}

// PipelineRunParams 运行参数列表（JSON 序列化为对象数组）。
type PipelineRunParams []*PipelineRunParam

func (p PipelineRunParams) ToMap() map[string]string {
	out := make(map[string]string, len(p))
	for _, item := range p {
		if item == nil {
			continue
		}
		name := strings.TrimSpace(item.Name)
		if name == "" {
			continue
		}
		out[name] = item.Value
	}
	return out
}

// ToAnyMap 供 DAG when 表达式使用。
func (p PipelineRunParams) ToAnyMap() map[string]any {
	m := p.ToMap()
	out := make(map[string]any, len(m))
	for k, v := range m {
		out[k] = v
	}
	return out
}
