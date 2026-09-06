package pipeline

import (
	"github.com/infraboard/shipdeck/server/flow/task"
	"regexp"
	"strings"
)

var varRefPattern = regexp.MustCompile(`\$\{([^}]+)\}`)

func (p *PipelineTask) resolveValue(value string) string {
	return p.resolveValueForTask(value, nil)
}

func (p *PipelineTask) resolveValueForTask(value string, selfTask *task.Task) string {
	if value == "" || !strings.Contains(value, "${") {
		return value
	}
	return varRefPattern.ReplaceAllStringFunc(value, func(match string) string {
		inner := strings.TrimSpace(match[2 : len(match)-1])
		if inner == "" {
			return match
		}
		// ${taskName.paramName}
		if i := strings.IndexByte(inner, '.'); i > 0 {
			taskName := strings.TrimSpace(inner[:i])
			paramName := strings.TrimSpace(inner[i+1:])
			// Secret 引用留给 RunTask 展开：${secret.value} / ${secret.metadata.key}
			if paramName == "value" || strings.HasPrefix(paramName, "metadata.") {
				return match
			}
			if t := p.getTaskByName(taskName); t != nil {
				t.InitEmbeddedFields()
				if v, ok := t.Output[paramName]; ok {
					return v
				}
				if v, ok := t.InputParams[paramName]; ok {
					return v
				}
			}
			return ""
		}
		// ${paramName} / builtin
		if v, ok := p.globalParamValue(inner, selfTask); ok {
			return v
		}
		return ""
	})
}
