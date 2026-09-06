package blueprint

import (
	"fmt"
	"strings"

	"github.com/infraboard/shipdeck/server/flow/pipeline"
)

// StringParam 从 map 读取字符串参数。
func StringParam(m map[string]any, key string) string {
	if m == nil {
		return ""
	}
	v, ok := m[key]
	if !ok || v == nil {
		return ""
	}
	s := strings.TrimSpace(fmt.Sprint(v))
	if s == "" || s == "<nil>" {
		return ""
	}
	return s
}

// ApplyParamOverridesToRunRequest 将 overrides 合并进 plan.Params（同名覆盖）。
func ApplyParamOverridesToRunRequest(req *pipeline.RunPipelineRequest, overrides map[string]any) {
	if req == nil || len(overrides) == 0 {
		return
	}
	index := map[string]int{}
	for i, p := range req.Params {
		if p == nil {
			continue
		}
		name := strings.TrimSpace(p.Name)
		if name != "" {
			index[name] = i
		}
	}
	for k, v := range overrides {
		name := strings.TrimSpace(k)
		if name == "" || v == nil {
			continue
		}
		val := strings.TrimSpace(fmt.Sprint(v))
		if val == "<nil>" {
			continue
		}
		if i, ok := index[name]; ok {
			req.Params[i].Value = val
			continue
		}
		req.Params = append(req.Params, &pipeline.PipelineRunParam{Name: name, Value: val})
		index[name] = len(req.Params) - 1
	}
}

// ValidateRunEnvParamOverrides 校验执行时 env 类覆盖（可选严格）。
func ValidateRunEnvParamOverrides(overrides map[string]any) error {
	if len(overrides) == 0 {
		return nil
	}
	for _, key := range []string{"env_name", "env"} {
		if v, ok := overrides[key]; ok && v != nil {
			if strings.TrimSpace(fmt.Sprint(v)) == "" {
				return fmt.Errorf("%s 不能为空字符串", key)
			}
		}
	}
	return nil
}
