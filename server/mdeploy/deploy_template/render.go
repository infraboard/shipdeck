package deploytemplate

import (
	"bytes"
	"fmt"
	"regexp"
	"strings"
	"text/template"
)

// RenderContext 模版渲染上下文（字段名供 text/template 使用）。
type RenderContext struct {
	App      map[string]any
	Service  map[string]any
	Env      map[string]any
	Unit     map[string]any
	Target   map[string]any
	Facility map[string]any
	Workload map[string]any
	Exposure map[string]any
	Params   map[string]any
	Secrets  map[string]SecretView
	Builtin  map[string]any
}

type SecretView struct {
	Id       string
	Name     string
	Kind     string
	Value    string
	Metadata map[string]string
}

var funcMap = template.FuncMap{
	"default": func(def, val any) any {
		s := strings.TrimSpace(fmt.Sprint(val))
		if s == "" || s == "<nil>" {
			return def
		}
		return val
	},
	"lower": strings.ToLower,
	"sanitizeK8s": func(raw any) string {
		s := strings.ToLower(strings.TrimSpace(fmt.Sprint(raw)))
		var b strings.Builder
		for _, r := range s {
			if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') || r == '-' {
				b.WriteRune(r)
			} else {
				b.WriteByte('-')
			}
		}
		out := strings.Trim(b.String(), "-")
		if out == "" {
			return "app"
		}
		if len(out) > 63 {
			out = out[:63]
		}
		return out
	},
}

func RenderContent(content string, format CONTENT_FORMAT, ctx *RenderContext) (string, error) {
	if format == CONTENT_RAW_YAML {
		return content, nil
	}
	tpl, err := template.New("deploy").Funcs(funcMap).Option("missingkey=zero").Parse(content)
	if err != nil {
		return "", fmt.Errorf("parse template: %w", err)
	}
	var buf bytes.Buffer
	if err := tpl.Execute(&buf, ctx); err != nil {
		return "", fmt.Errorf("execute template: %w", err)
	}
	return buf.String(), nil
}

// RedactSecrets 将已知明文替换为脱敏串。
func RedactSecrets(content string, secrets map[string]SecretView) string {
	out := content
	for _, s := range secrets {
		v := strings.TrimSpace(s.Value)
		if v == "" || len(v) < 4 {
			continue
		}
		out = strings.ReplaceAll(out, v, maskSecret(v))
	}
	// kubeconfig / PEM 粗脱敏
	out = redactBlock(out, "-----BEGIN ", "-----END ")
	return out
}

func maskSecret(v string) string {
	if len(v) <= 8 {
		return "****"
	}
	return v[:2] + strings.Repeat("*", len(v)-4) + v[len(v)-2:]
}

var blockRe = regexp.MustCompile(`(?s)-----BEGIN [^-]+-----.*?-----END [^-]+-----`)

func redactBlock(content, _, _ string) string {
	return blockRe.ReplaceAllString(content, "****REDACTED_PEM****")
}
