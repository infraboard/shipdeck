package airesource

import (
	"encoding/json"
	"fmt"
	"path"
	"strings"

	"github.com/infraboard/mcube/v2/exception"
	"github.com/infraboard/shipdeck/server/pkg/catalog"
)

const (
	BundleRoleDev    = "role_dev"
	BundleRoleTest   = "role_test"
	BundleRoleOps    = "role_ops"
	BundleOnboarding = "onboarding"
	ApplyModeUpsert     = "upsert"
	ApplyModeDisable    = "disable"
	ApplyModeCreateOnly = "create_only"
)

func JobAudiences() []string {
	return []string{AudienceDev, AudienceTest, AudienceOps}
}

func DefaultBundles() []*catalog.Option {
	return []*catalog.Option{
		catalog.Opt(BundleRoleDev, "研发套装", catalog.Desc("全员底线 + 研发规范"), catalog.Hint("我是研发，安装研发套装")),
		catalog.Opt(BundleRoleTest, "测试套装", catalog.Desc("全员底线 + 测试规范"), catalog.Hint("我是测试，安装测试套装")),
		catalog.Opt(BundleRoleOps, "运维套装", catalog.Desc("全员底线 + 运维规范"), catalog.Hint("切换到运维作业")),
		catalog.Opt(BundleOnboarding, "入职套装", catalog.Desc("猜不到作业角色则只装全员底线，并列出研发/测试/运维套装"), catalog.Hint("安装项目共享资源")),
	}
}

// PinLayout 各客户端工作区落点（catalog 下发，禁止前端写死路径）。
type PinLayout struct {
	Client    string `json:"client"`
	Label     string `json:"label"`
	AllPath   string `json:"all_path"`
	RolePath  string `json:"role_path"`
	SkillPath string `json:"skill_path"`
	McpPath   string `json:"mcp_path"`
	Format    string `json:"format"` // mdc | md
}

func DefaultPinLayouts() []PinLayout {
	mcp := ".shipdeck/mcp/shipdeck-{audience}-{name}.json"
	return []PinLayout{
		{Client: "cursor", Label: "Cursor", AllPath: ".cursor/rules/shipdeck-all.mdc", RolePath: ".cursor/rules/shipdeck-{audience}.mdc", SkillPath: ".cursor/skills/shipdeck-{audience}-{name}/SKILL.md", McpPath: mcp, Format: "mdc"},
		{Client: "copilot", Label: "GitHub Copilot", AllPath: ".github/instructions/shipdeck-all.md", RolePath: ".github/instructions/shipdeck-{audience}.md", SkillPath: ".github/skills/shipdeck-{audience}-{name}/SKILL.md", McpPath: mcp, Format: "md"},
		{Client: "codex", Label: "Codex", AllPath: ".agents/shipdeck-all.md", RolePath: ".agents/shipdeck-{audience}.md", SkillPath: ".agents/skills/shipdeck-{audience}-{name}/SKILL.md", McpPath: mcp, Format: "md"},
		{Client: "claude", Label: "Claude Desktop", AllPath: ".claude/rules/shipdeck-all.md", RolePath: ".claude/rules/shipdeck-{audience}.md", SkillPath: ".claude/skills/shipdeck-{audience}-{name}/SKILL.md", McpPath: mcp, Format: "md"},
		{Client: "other", Label: "其他", AllPath: ".shipdeck/rules/shipdeck-all.md", RolePath: ".shipdeck/rules/shipdeck-{audience}.md", SkillPath: ".shipdeck/skills/shipdeck-{audience}-{name}/SKILL.md", McpPath: mcp, Format: "md"},
	}
}

func PinLayoutFor(client string) (PinLayout, error) {
	c := strings.ToLower(strings.TrimSpace(client))
	if c == "" {
		return PinLayout{}, exception.NewBadRequest("client 必填（cursor|copilot|codex|claude|other）")
	}
	for _, l := range DefaultPinLayouts() {
		if l.Client == c {
			return l, nil
		}
	}
	return PinLayout{}, exception.NewBadRequest("未知 client %q", client)
}

type ApplyPlanRequest struct {
	Namespace string `json:"namespace"`
	Audience  string `json:"audience,omitempty"`
	Bundle    string `json:"bundle,omitempty"`
	Client    string `json:"client"`
}

type ApplyPlanFile struct {
	Path        string   `json:"path"`
	Mode        string   `json:"mode"`
	Content     string   `json:"content,omitempty"`
	Note        string   `json:"note,omitempty"`
	ResourceIDs []string `json:"resource_ids,omitempty"`
	Revision    int      `json:"revision,omitempty"`
}

type ApplyPlan struct {
	Namespace      string          `json:"namespace"`
	Client         string          `json:"client"`
	Bundle         string          `json:"bundle,omitempty"`
	Audience       string          `json:"audience"`
	ActiveAudience string          `json:"active_audience"`
	Revision       int             `json:"revision,omitempty"`
	Files          []ApplyPlanFile `json:"files"`
	Warnings       []string        `json:"warnings,omitempty"`
	Instruction    string          `json:"instruction"`
}

func ResolveApplyAudience(bundle, audience string) (string, string, error) {
	b := strings.TrimSpace(bundle)
	a := strings.TrimSpace(audience)
	switch b {
	case BundleRoleDev:
		return AudienceDev, BundleRoleDev, nil
	case BundleRoleTest:
		return AudienceTest, BundleRoleTest, nil
	case BundleRoleOps:
		return AudienceOps, BundleRoleOps, nil
	case BundleOnboarding:
		if a == "" || a == AudienceAll {
			return AudienceAll, BundleOnboarding, nil
		}
		if !ValidAudience(a) {
			return "", "", exception.NewBadRequest("audience 无效")
		}
		return a, BundleOnboarding, nil
	case "":
		if a == "" || a == AudienceAll {
			return "", "", exception.NewBadRequest("请指定作业角色或套装：我是研发/测试/运维，安装对应套装")
		}
		if !ValidAudience(a) {
			return "", "", exception.NewBadRequest("audience 无效")
		}
		return a, "role_" + a, nil
	default:
		return "", "", exception.NewBadRequest("未知 bundle %q", bundle)
	}
}

func shouldPinInRuleFile(kind string) bool {
	return kind == KindStandard || kind == KindPlaybook
}

// shouldPinHit 尊重 consume：live 只现取，不进安装计划；pin/both 才钉盘。
func shouldPinHit(h *Hit) bool {
	if h == nil || !h.Enabled || h.BodyElided {
		return false
	}
	c := strings.TrimSpace(h.Consume)
	if c == "" {
		c = DefaultConsumeForKind(h.Kind)
	}
	return c == ConsumePin || c == ConsumeBoth
}

func expandRolePath(tmpl, audience string) string {
	return strings.ReplaceAll(tmpl, "{audience}", audience)
}

func expandSkillPath(tmpl, audience, name string) string {
	p := strings.ReplaceAll(tmpl, "{audience}", audience)
	return strings.ReplaceAll(p, "{name}", name)
}

func assertSafeRelPath(p string) error {
	p = strings.TrimSpace(p)
	if p == "" || path.IsAbs(p) || strings.Contains(p, "..") {
		return fmt.Errorf("illegal path")
	}
	if p == "AGENTS.md" {
		return nil
	}
	allowed := []string{".cursor/", ".github/", ".claude/", ".agents/", ".shipdeck/"}
	for _, a := range allowed {
		if strings.HasPrefix(p, a) {
			return nil
		}
	}
	return fmt.Errorf("path %q not in whitelist", p)
}

func IsAllowedPinPath(p string) bool {
	return assertSafeRelPath(p) == nil
}

func ValidateMcpSnippetBody(body string) error {
	body = strings.TrimSpace(body)
	if body == "" {
		return exception.NewBadRequest("body is required")
	}
	if containsAPIKeyLeak(body) {
		return exception.NewBadRequest("MCP 模板禁止包含 API Key")
	}
	var obj map[string]any
	if err := json.Unmarshal([]byte(body), &obj); err != nil {
		return exception.NewBadRequest("mcp_snippet 正文须为 JSON 对象")
	}
	return nil
}

func fileHeader(layout PinLayout, description string, always bool) string {
	if layout.Format != "mdc" {
		return "# " + description + "\n\n"
	}
	on := "false"
	if always {
		on = "true"
	}
	return "---\ndescription: " + description + "\nalwaysApply: " + on + "\n---\n\n"
}

func skillFileHeader(name, description string) string {
	desc := strings.ReplaceAll(strings.TrimSpace(description), "\n", " ")
	return "---\nname: " + name + "\ndescription: " + desc + "\n---\n\n"
}

func renderPinnedBody(hits []*Hit, audience string) (string, []string, int) {
	var b strings.Builder
	ids := make([]string, 0, 4)
	rev := 0
	order := []string{KindStandard, KindPlaybook}
	for _, kind := range order {
		for _, h := range hits {
			if h == nil || h.Audience != audience || h.Kind != kind || !shouldPinInRuleFile(h.Kind) {
				continue
			}
			if !shouldPinHit(h) {
				continue
			}
			src := "角色基线"
			if h.PlatformEdited {
				src = "平台基线"
			}
			if h.Overridden || h.OwnerScope == OwnerScopeNamespace {
				src = "本项目覆盖"
			}
			fmt.Fprintf(&b, "<!-- source: %s · %s -->\n\n", src, h.Title)
			b.WriteString(strings.TrimSpace(h.Body))
			b.WriteString("\n\n")
			ids = append(ids, h.ID)
			if h.Revision > rev {
				rev = h.Revision
			}
		}
	}
	return strings.TrimSpace(b.String()), ids, rev
}

func containsAPIKeyLeak(s string) bool {
	low := strings.ToLower(s)
	if strings.Contains(low, "shipdeck_api_key=") && !strings.Contains(low, "${shipdeck_api_key}") {
		return true
	}
	if strings.Contains(low, `"shipdeck_api_key"`) && !strings.Contains(low, "${shipdeck_api_key}") {
		return true
	}
	return false
}

// BuildApplyPlan 按客户端 × 作业角色生成安装计划（不写磁盘）。
func BuildApplyPlan(namespace, client, bundle, audience string, hits []*Hit) (*ApplyPlan, error) {
	layout, err := PinLayoutFor(client)
	if err != nil {
		return nil, err
	}
	audience, bundle, err = ResolveApplyAudience(bundle, audience)
	if err != nil {
		return nil, err
	}
	allPath := layout.AllPath
	if err := assertSafeRelPath(allPath); err != nil {
		return nil, exception.NewInternalServerError("pin path: %s", err.Error())
	}

	allBody, allIDs, allRev := renderPinnedBody(hits, AudienceAll)
	files := []ApplyPlanFile{
		{
			Path:        allPath,
			Mode:        ApplyModeUpsert,
			Content:     fileHeader(layout, "ShipDeck 全员规范", true) + allBody + "\n",
			ResourceIDs: allIDs,
			Revision:    allRev,
		},
	}
	if audience != AudienceAll {
		rolePath := expandRolePath(layout.RolePath, audience)
		if err := assertSafeRelPath(rolePath); err != nil {
			return nil, exception.NewInternalServerError("pin path: %s", err.Error())
		}
		roleBody, roleIDs, roleRev := renderPinnedBody(hits, audience)
		files = append(files, ApplyPlanFile{
			Path:        rolePath,
			Mode:        ApplyModeUpsert,
			Content:     fileHeader(layout, "ShipDeck "+audience+" 规范", true) + roleBody + "\n",
			ResourceIDs: roleIDs,
			Revision:    roleRev,
		})
	}
	for _, other := range JobAudiences() {
		if other == audience {
			continue
		}
		p := expandRolePath(layout.RolePath, other)
		if err := assertSafeRelPath(p); err != nil {
			return nil, exception.NewInternalServerError("pin path: %s", err.Error())
		}
		files = append(files, ApplyPlanFile{
			Path:    p,
			Mode:    ApplyModeDisable,
			Content: fileHeader(layout, "ShipDeck "+other+" 规范（未激活）", false) + inactiveJobNote(audience, other) + "\n",
			Note:    "停用其它作业角色，避免规则互殴",
		})
	}

	files, err = appendSkillFiles(files, layout, audience, hits)
	if err != nil {
		return nil, err
	}
	files, err = appendMcpSnippetFiles(files, layout, audience, hits)
	if err != nil {
		return nil, err
	}

	for _, f := range files {
		if containsAPIKeyLeak(f.Content) {
			return nil, exception.NewInternalServerError("安装计划禁止包含 API Key")
		}
	}

	warn := []string{
		"不要把 SHIPDECK_API_KEY 写入这些文件",
		"确认后由本机 Agent 按 path 写入工作区；平台不能改你的磁盘",
		"Reload 窗口后规范才会在写代码时自动生效",
		"其它作业角色的 skills 目录不会自动删除；切换角色会再生成对应技能",
	}
	if audience == AudienceAll {
		warn = append(warn, "猜不到作业角色，只写入全员底线。再说「我是研发/测试/运维」安装对应套装")
	}
	instruction := "先向用户展示将写入/停用的文件，确认后再写入。一次只激活一个作业角色。mode=create_only 的文件若已存在则跳过，勿覆盖用户改稿。"
	if audience == AudienceAll {
		instruction = "先向用户展示将写入/停用的文件，确认后再写入。只装了全员底线；一次只激活一个作业角色。mode=create_only 的文件若已存在则跳过。"
	}
	return &ApplyPlan{
		Namespace:      namespace,
		Client:         layout.Client,
		Bundle:         bundle,
		Audience:       audience,
		ActiveAudience: audience,
		Revision:       maxFileRevision(files),
		Files:          files,
		Warnings:       warn,
		Instruction:    instruction,
	}, nil
}

func inactiveJobNote(active, other string) string {
	if active == AudienceAll {
		return "尚未指定作业角色。再说「我是研发」或「我是测试」或「我是运维」安装对应套装。"
	}
	return "当前作业角色是 " + active + "。需要时再说「切换到" + other + "作业」。"
}

func appendSkillFiles(files []ApplyPlanFile, layout PinLayout, audience string, hits []*Hit) ([]ApplyPlanFile, error) {
	if strings.TrimSpace(layout.SkillPath) == "" {
		return files, nil
	}
	for _, h := range hits {
		if h == nil || h.Kind != KindSkill || h.BodyElided {
			continue
		}
		if h.Audience != AudienceAll && h.Audience != audience {
			continue
		}
		p := expandSkillPath(layout.SkillPath, h.Audience, h.LogicalName)
		if err := assertSafeRelPath(p); err != nil {
			return nil, exception.NewInternalServerError("skill path: %s", err.Error())
		}
		if !h.Enabled {
			files = append(files, ApplyPlanFile{
				Path:     p,
				Mode:     ApplyModeDisable,
				Content:  skillFileHeader("shipdeck-"+h.Audience+"-"+h.LogicalName, "ShipDeck "+h.Audience+" 技能（本项目已停用）") + "本空间已停用该基线技能。删除覆盖后恢复继承。\n",
				Note:     "本项目停用基线技能",
				Revision: h.Revision,
			})
			continue
		}
		if !shouldPinHit(h) {
			continue
		}
		name := "shipdeck-" + h.Audience + "-" + h.LogicalName
		files = append(files, ApplyPlanFile{
			Path:        p,
			Mode:        ApplyModeUpsert,
			Content:     skillFileHeader(name, h.Title) + strings.TrimSpace(h.Body) + "\n",
			ResourceIDs: []string{h.ID},
			Revision:    h.Revision,
		})
	}
	for _, other := range JobAudiences() {
		if other == audience {
			continue
		}
		p := expandSkillPath(layout.SkillPath, other, LogicalNameDefault)
		if err := assertSafeRelPath(p); err != nil {
			return nil, exception.NewInternalServerError("skill path: %s", err.Error())
		}
		files = append(files, ApplyPlanFile{
			Path:    p,
			Mode:    ApplyModeDisable,
			Content: skillFileHeader("shipdeck-"+other+"-"+LogicalNameDefault, "ShipDeck "+other+" 技能（未激活）") + inactiveJobNote(audience, other) + "\n",
			Note:    "停用其它作业角色技能，避免步骤互殴",
		})
	}
	return files, nil
}

func appendMcpSnippetFiles(files []ApplyPlanFile, layout PinLayout, audience string, hits []*Hit) ([]ApplyPlanFile, error) {
	tmpl := strings.TrimSpace(layout.McpPath)
	if tmpl == "" {
		tmpl = ".shipdeck/mcp/shipdeck-{audience}-{name}.json"
	}
	for _, h := range hits {
		if h == nil || h.Kind != KindMcpSnippet || !h.Enabled || h.BodyElided {
			continue
		}
		if h.Audience != AudienceAll && h.Audience != audience {
			continue
		}
		p := expandSkillPath(tmpl, h.Audience, h.LogicalName)
		if err := assertSafeRelPath(p); err != nil {
			return nil, exception.NewInternalServerError("mcp path: %s", err.Error())
		}
		if strings.Contains(p, "mcp.json") && !strings.HasPrefix(p, ".shipdeck/mcp/") {
			return nil, exception.NewInternalServerError("mcp_snippet 不能覆盖用户接线文件")
		}
		if !shouldPinHit(h) {
			continue
		}
		files = append(files, ApplyPlanFile{
			Path:        p,
			Mode:        ApplyModeCreateOnly,
			Content:     strings.TrimSpace(h.Body) + "\n",
			ResourceIDs: []string{h.ID},
			Note:        "额外 MCP 声明，无密钥；已存在则跳过，不要覆盖 .cursor/mcp.json",
			Revision:    h.Revision,
		})
	}
	return files, nil
}

func maxFileRevision(files []ApplyPlanFile) int {
	m := 0
	for _, f := range files {
		if f.Revision > m {
			m = f.Revision
		}
	}
	return m
}
