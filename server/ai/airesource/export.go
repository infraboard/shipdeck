package airesource

import (
	"fmt"
	"path"
	"strings"

	"github.com/infraboard/mcube/v2/exception"
)

// ExportRequest 导出无密钥片段，供 Team Repo / 其它 harness 手工落盘（不写成员磁盘）。
type ExportRequest struct {
	Namespace string `json:"namespace"`
	Audience  string `json:"audience,omitempty"`
	Kind      string `json:"kind,omitempty"`
}

// ExportFile 单文件；路径落在 shipdeck/ 下，避免覆盖 TeamAI skills 树。
type ExportFile struct {
	Path        string   `json:"path"`
	Content     string   `json:"content"`
	Kind        string   `json:"kind"`
	Audience    string   `json:"audience"`
	LogicalName string   `json:"logical_name"`
	Title       string   `json:"title,omitempty"`
	ResourceIDs []string `json:"resource_ids,omitempty"`
	Revision    int      `json:"revision,omitempty"`
	Note        string   `json:"note,omitempty"`
}

// ExportBundle 无密钥导出包。
type ExportBundle struct {
	Namespace   string       `json:"namespace"`
	Audience    string       `json:"audience,omitempty"`
	Kind        string       `json:"kind,omitempty"`
	Format      string       `json:"format"`
	Revision    int          `json:"revision,omitempty"`
	Files       []ExportFile `json:"files"`
	Warnings    []string     `json:"warnings,omitempty"`
	Instruction string       `json:"instruction"`
}

func exportableKind(kind string) bool {
	switch strings.TrimSpace(kind) {
	case KindStandard, KindPlaybook, KindSkill, KindMcpSnippet:
		return true
	default:
		return false
	}
}

func exportRelPath(h *Hit) string {
	aud := strings.TrimSpace(h.Audience)
	if aud == "" {
		aud = AudienceAll
	}
	name := strings.TrimSpace(h.LogicalName)
	if name == "" {
		name = LogicalNameDefault
	}
	switch h.Kind {
	case KindMcpSnippet:
		return path.Join("shipdeck", "mcp", name+".json")
	case KindSkill:
		return path.Join("shipdeck", "skills", aud, name+".md")
	default:
		return path.Join("shipdeck", aud, h.Kind+"__"+name+".md")
	}
}

func exportFileNote(h *Hit) string {
	src := "角色基线"
	if h.PlatformEdited {
		src = "平台基线"
	}
	if h.Overridden || h.OwnerScope == OwnerScopeNamespace {
		src = "本项目覆盖"
	}
	return src + " · " + h.Title
}

// BuildExportBundle 从已合并 hits 生成 Team Repo 友好的无密钥片段。
// 不含 knowledge（仍住 ShipDeck）；跳过停用与正文省略；正文禁 Key。
func BuildExportBundle(namespace, audience, kind string, hits []*Hit) (*ExportBundle, error) {
	ns := strings.TrimSpace(namespace)
	if ns == "" {
		return nil, exception.NewBadRequest("namespace is required")
	}
	if IsPlatformNamespace(ns) {
		return nil, exception.NewBadRequest("不能使用保留空间")
	}
	audFilter := strings.TrimSpace(audience)
	if audFilter != "" && !ValidAudience(audFilter) {
		return nil, exception.NewBadRequest("audience 无效")
	}
	kindFilter := strings.TrimSpace(kind)
	if kindFilter != "" && !exportableKind(kindFilter) {
		return nil, exception.NewBadRequest("kind 无效或不可导出（knowledge 不导出）")
	}

	out := &ExportBundle{
		Namespace: ns,
		Audience:  audFilter,
		Kind:      kindFilter,
		Format:    "team_repo_snippet",
		Files:     []ExportFile{},
		Warnings: []string{
			"片段无 API Key；接到 Team Repo 后勿覆盖 TeamAI 既有 skills 目录",
			"路径均在 shipdeck/ 下；安装到本机 Cursor 仍请用 apply-plan / MCP",
		},
		Instruction: "将 files[].path 相对仓库根写入；Key 与 MCP 接线仍走控制台，不要写进本导出包。",
	}

	maxRev := 0
	skippedLive := 0
	for _, h := range hits {
		if h == nil || !h.Enabled || h.BodyElided {
			continue
		}
		if !exportableKind(h.Kind) {
			continue
		}
		if audFilter != "" && h.Audience != audFilter && h.Audience != AudienceAll {
			// 指定工种时带上全员底线，便于 Team Repo 一份齐
			continue
		}
		if kindFilter != "" && h.Kind != kindFilter {
			continue
		}
		body := strings.TrimSpace(h.Body)
		if body == "" {
			continue
		}
		if containsAPIKeyLeak(body) {
			return nil, exception.NewBadRequest("导出拒绝：资源 %s 正文疑似含 API Key", h.ID)
		}
		if h.Kind == KindMcpSnippet {
			if err := ValidateMcpSnippetBody(body); err != nil {
				return nil, err
			}
		}
		// live 手册可导出给 Team Repo 阅读，但提示不会进 Cursor pin
		consume := strings.TrimSpace(h.Consume)
		if consume == "" {
			consume = DefaultConsumeForKind(h.Kind)
		}
		note := exportFileNote(h)
		if consume == ConsumeLive {
			note += " · consume=live（导出可读，安装计划默认不钉）"
			skippedLive++
		}
		f := ExportFile{
			Path:        exportRelPath(h),
			Content:     body + "\n",
			Kind:        h.Kind,
			Audience:    h.Audience,
			LogicalName: h.LogicalName,
			Title:       h.Title,
			ResourceIDs: []string{h.ID},
			Revision:    h.Revision,
			Note:        note,
		}
		out.Files = append(out.Files, f)
		if h.Revision > maxRev {
			maxRev = h.Revision
		}
	}
	out.Revision = maxRev
	if skippedLive > 0 {
		out.Warnings = append(out.Warnings, fmt.Sprintf("%d 条 live 资源已导出正文，但 Cursor 安装计划默认不会钉盘", skippedLive))
	}
	if len(out.Files) == 0 {
		out.Warnings = append(out.Warnings, "当前筛选下无可导出文件；检查作业角色或是否仅有 knowledge")
	}
	return out, nil
}
