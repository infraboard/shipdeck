package main

import (
	"encoding/json"
	"regexp"
	"sort"
	"strings"
)

// Component 与核心 SBOMComponent 的 JSON 契约保持一致；解析属于 Job 插件，核心只建索引。
type Component struct {
	Name     string   `json:"name"`
	Version  string   `json:"version,omitempty"`
	Type     string   `json:"type,omitempty"`
	Purl     string   `json:"purl,omitempty"`
	Supplier string   `json:"supplier,omitempty"`
	Hashes   []string `json:"hashes,omitempty"`
}

var dataScriptRe = regexp.MustCompile(`(?is)<script[^>]*id=["']sbom-data["'][^>]*>([\s\S]*?)</script>`)

type rawComponent struct {
	Name     string          `json:"name"`
	Version  string          `json:"version"`
	Type     string          `json:"type"`
	Purl     string          `json:"purl"`
	Supplier json.RawMessage `json:"supplier"`
	Hashes   []struct {
		Content string `json:"content"`
	} `json:"hashes"`
}

type rawPayload struct {
	BOMFormat   string `json:"bomFormat"`
	Components  []rawComponent `json:"components"`
	Packages    []struct {
		Name        string `json:"name"`
		VersionInfo string `json:"versionInfo"`
	} `json:"packages"`
	SPDXVersion string `json:"spdxVersion"`
}

func parseSBOMComponents(text string) ([]Component, bool) {
	body := strings.TrimSpace(text)
	if m := dataScriptRe.FindStringSubmatch(text); len(m) > 1 {
		body = strings.TrimSpace(m[1])
	}
	var raw rawPayload
	if err := json.Unmarshal([]byte(body), &raw); err != nil {
		return nil, false
	}
	if len(raw.Components) == 0 && len(raw.Packages) == 0 && raw.SPDXVersion == "" && raw.BOMFormat == "" {
		return nil, false
	}
	out := make([]Component, 0, len(raw.Components)+len(raw.Packages))
	seen := map[string]bool{}
	add := func(c Component) {
		if c.Name == "" {
			return
		}
		key := c.Purl
		if key == "" {
			key = c.Name + "\x00" + c.Version
		}
		if seen[key] {
			return
		}
		seen[key] = true
		out = append(out, c)
	}
	for _, r := range raw.Components {
		c := Component{Name: strings.TrimSpace(r.Name), Version: strings.TrimSpace(r.Version), Type: strings.TrimSpace(r.Type), Purl: strings.TrimSpace(r.Purl)}
		c.Supplier = parseSupplier(r.Supplier)
		for _, h := range r.Hashes {
			if h.Content != "" {
				c.Hashes = append(c.Hashes, h.Content)
			}
		}
		add(c)
	}
	for _, p := range raw.Packages {
		add(Component{Name: strings.TrimSpace(p.Name), Version: strings.TrimSpace(p.VersionInfo), Type: "library"})
	}
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].Name != out[j].Name {
			return out[i].Name < out[j].Name
		}
		if out[i].Version != out[j].Version {
			return out[i].Version < out[j].Version
		}
		return out[i].Purl < out[j].Purl
	})
	return out, true
}

func parseSupplier(raw json.RawMessage) string {
	if len(raw) == 0 {
		return ""
	}
	var s string
	if json.Unmarshal(raw, &s) == nil {
		return strings.TrimSpace(s)
	}
	var obj struct{ Name string `json:"name"` }
	if json.Unmarshal(raw, &obj) == nil {
		return strings.TrimSpace(obj.Name)
	}
	return ""
}
