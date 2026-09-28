package assistant

import (
	"strings"
	"time"

	"github.com/infraboard/mcube/v2/exception"
	"github.com/infraboard/mcube/v2/tools/pretty"
	"github.com/infraboard/shipdeck/server/mcenter/permission"
	"github.com/infraboard/shipdeck/server/mcenter/role"
)

// SpaceAgentPolicy 空间智能体档位策略（空 allowed_purposes = 不限制）。
type SpaceAgentPolicy struct {
	Namespace       string     `json:"namespace" gorm:"column:namespace;type:varchar(64);primaryKey"`
	AllowedPurposes []string   `json:"allowed_purposes" gorm:"column:allowed_purposes;serializer:json;type:json"`
	UpdateAt        *time.Time `json:"update_at" gorm:"column:update_at"`
	UpdateBy        string     `json:"update_by" gorm:"column:update_by;type:varchar(100)"`
}

func (SpaceAgentPolicy) TableName() string { return "ai_space_agent_policies" }
func (p *SpaceAgentPolicy) String() string { return pretty.ToJSON(p) }

func (p *SpaceAgentPolicy) Unrestricted() bool {
	return p == nil || len(normalizePurposeList(p.AllowedPurposes)) == 0
}

func (p *SpaceAgentPolicy) Allows(purpose string) bool {
	v := strings.TrimSpace(purpose)
	if v == "" {
		return true
	}
	if p.Unrestricted() {
		return true
	}
	for _, a := range p.AllowedPurposes {
		if a == v {
			return true
		}
	}
	return false
}

// SpaceAgentPolicyView GET 视图。
type SpaceAgentPolicyView struct {
	Namespace       string   `json:"namespace"`
	AllowedPurposes []string `json:"allowed_purposes"`
	Unrestricted    bool     `json:"unrestricted"`
	Source          string   `json:"source" description:"default|override"`
}

func NewUnrestrictedAgentPolicyView(namespace string) *SpaceAgentPolicyView {
	return &SpaceAgentPolicyView{
		Namespace:       namespace,
		AllowedPurposes: allPurposeValues(),
		Unrestricted:    true,
		Source:          "default",
	}
}

func ViewFromAgentPolicy(namespace string, row *SpaceAgentPolicy) *SpaceAgentPolicyView {
	if row == nil || row.Unrestricted() {
		return NewUnrestrictedAgentPolicyView(namespace)
	}
	return &SpaceAgentPolicyView{
		Namespace:       namespace,
		AllowedPurposes: append([]string{}, row.AllowedPurposes...),
		Unrestricted:    false,
		Source:          "override",
	}
}

type PutSpaceAgentPolicyRequest struct {
	Namespace       string   `json:"namespace"`
	AllowedPurposes []string `json:"allowed_purposes"`
	UpdateBy        string   `json:"-"`
}

func (r *PutSpaceAgentPolicyRequest) Normalize() {
	if r == nil {
		return
	}
	r.Namespace = strings.TrimSpace(r.Namespace)
	r.AllowedPurposes = normalizePurposeList(r.AllowedPurposes)
}

func normalizePurposeList(in []string) []string {
	known := map[string]struct{}{}
	for _, p := range DefaultAgentPurposes() {
		if p != nil && p.Value != "" {
			known[p.Value] = struct{}{}
		}
	}
	out := make([]string, 0, len(in))
	seen := map[string]struct{}{}
	for _, v := range in {
		v = strings.TrimSpace(v)
		if v == "" {
			continue
		}
		if _, ok := known[v]; !ok {
			continue
		}
		if PurposeAdminOnly(v) {
			continue
		}
		if _, ok := seen[v]; ok {
			continue
		}
		seen[v] = struct{}{}
		out = append(out, v)
	}
	return out
}

func ValidateAllowedPurposes(purposes []string) error {
	list := normalizePurposeList(purposes)
	if len(list) == 0 {
		return nil
	}
	hasL0 := false
	for _, p := range list {
		if p == "L0" {
			hasL0 = true
			break
		}
	}
	if !hasL0 {
		return exception.NewBadRequest("不允许禁用 L0 只读智能体")
	}
	return nil
}

func IsAllPurposes(list []string) bool {
	list = normalizePurposeList(list)
	all := allPurposeValues()
	if len(list) != len(all) {
		return false
	}
	set := map[string]struct{}{}
	for _, v := range list {
		set[v] = struct{}{}
	}
	for _, v := range all {
		if _, ok := set[v]; !ok {
			return false
		}
	}
	return true
}

// AssertAgentPurposesAllowed 绑定 AI 角色时校验空间 allowed_purposes。
// 已有高档位智能体不在此处吊销；只拦新建/改绑。
func AssertAgentPurposesAllowed(pol *SpaceAgentPolicy, roles []*role.Role) error {
	if pol.Unrestricted() {
		return nil
	}
	var denied []string
	for _, r := range roles {
		if r == nil || !permission.IsAgentPurposeRole(r.Name) {
			continue
		}
		p := PurposeOfRoleName(r.Name)
		if p == "" {
			p = "Lx"
		}
		if PurposeAdminOnly(p) {
			continue
		}
		if !pol.Allows(p) {
			denied = append(denied, r.Name+"("+p+")")
		}
	}
	if len(denied) == 0 {
		return nil
	}
	return exception.NewBadRequest(
		"空间策略不允许这些智能体档位：%s。请改绑已允许档位，或请空间管理员调整允许的用途档位",
		strings.Join(denied, ", "),
	)
}
