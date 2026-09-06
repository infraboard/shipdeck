package trigger

import (
	"sort"
	"strings"
)

// ServicePathInfo 应用内服务的路径信息（用于变更路径 → 服务解析）。
type ServicePathInfo struct {
	ID        string
	Name      string
	Path      string
	Language  string
	TechStack string
}

// MatchHitServices 按 changed_paths 命中服务仓库路径；同一文件取最长 Path（最具体），再去重。
// changed 为空时返回 nil（无法按路径区分 monorepo 服务）。
func MatchHitServices(services []ServicePathInfo, changed []string) []ServicePathInfo {
	if len(services) == 0 || len(changed) == 0 {
		return nil
	}
	hit := map[string]ServicePathInfo{}
	for _, raw := range changed {
		file := normalizeRepoRelPath(raw)
		if file == "" {
			continue
		}
		bestIdx := -1
		bestLen := -1
		for i, svc := range services {
			sp := normalizeRepoRelPath(svc.Path)
			if !fileUnderServicePath(file, sp) {
				continue
			}
			// 更长路径更具体；同长度保留先出现者
			if len(sp) > bestLen {
				bestLen = len(sp)
				bestIdx = i
			}
		}
		if bestIdx < 0 {
			continue
		}
		svc := services[bestIdx]
		id := strings.TrimSpace(svc.ID)
		if id == "" {
			id = strings.TrimSpace(svc.Name)
		}
		if id == "" {
			continue
		}
		hit[id] = svc
	}
	if len(hit) == 0 {
		return nil
	}
	out := make([]ServicePathInfo, 0, len(hit))
	for _, svc := range hit {
		out = append(out, svc)
	}
	sort.Slice(out, func(i, j int) bool {
		pi := normalizeRepoRelPath(out[i].Path)
		pj := normalizeRepoRelPath(out[j].Path)
		if pi != pj {
			return pi < pj
		}
		return out[i].ID < out[j].ID
	})
	return out
}

// ServicePathIncludeGlob 将服务 Path 转为 path_patterns 风格 include（如 server → server/**）。
func ServicePathIncludeGlob(servicePath string) string {
	sp := normalizeRepoRelPath(servicePath)
	if sp == "" {
		return "**"
	}
	return sp + "/**"
}

func normalizeRepoRelPath(p string) string {
	p = strings.TrimSpace(p)
	p = strings.TrimPrefix(p, "/")
	p = strings.TrimRight(p, "/")
	return p
}

func fileUnderServicePath(file, servicePathRel string) bool {
	file = normalizeRepoRelPath(file)
	if file == "" {
		return false
	}
	// 根路径 "/" → 空前缀，命中整仓
	if servicePathRel == "" {
		return true
	}
	return file == servicePathRel || strings.HasPrefix(file, servicePathRel+"/")
}

// ApplyServiceToEvent 将命中服务写入事件（匹配与参数注入）。
func ApplyServiceToEvent(ev *ExtractedEvent, svc ServicePathInfo) {
	if ev == nil {
		return
	}
	ev.ServiceId = strings.TrimSpace(svc.ID)
	ev.ServiceName = strings.TrimSpace(svc.Name)
	ev.ServicePath = strings.TrimSpace(svc.Path)
	ev.ServiceLanguage = strings.TrimSpace(svc.Language)
	ev.ServiceTechStack = strings.TrimSpace(svc.TechStack)
}

// ClearServiceOnEvent 清除服务上下文（应用级匹配单元）。
func ClearServiceOnEvent(ev *ExtractedEvent) {
	if ev == nil {
		return
	}
	ev.ServiceId = ""
	ev.ServiceName = ""
	ev.ServicePath = ""
	ev.ServiceLanguage = ""
	ev.ServiceTechStack = ""
}
