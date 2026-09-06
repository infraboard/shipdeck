package policy

import (
	"github.com/infraboard/shipdeck/server/common"
	"github.com/infraboard/shipdeck/server/mcenter/namespace"
	"slices"
	"time"

	"github.com/infraboard/mcube/v2/ioc/config/validator"
	"github.com/infraboard/mcube/v2/tools/pretty"
)

const (
	GrantPermanent = "permanent"
	GrantTemporary = "temporary"

	SourceManual        = "manual"
	SourceAccessRequest = "access_request"
	SourceSystem        = "system"
)

func NewPolicy() *Policy {
	return &Policy{
		ResourceMeta: *common.NewResourceMeta(),
	}
}

type Policy struct {
	common.ResourceMeta
	CreatePolicyRequest
}

func (p *Policy) TableName() string {
	return "policies"
}

func (p *Policy) String() string {
	return pretty.ToJSON(p)
}

func (p *Policy) IsGlobalNamespace() bool {
	return p.Namespace == "" || p.Namespace == namespace.GLOBAL_NS_NAME
}

// IsExpired 是否已过期；nil 表示永久有效
func (p *Policy) IsExpired() bool {
	if p == nil || p.ExpiredAt == nil {
		return false
	}
	return !p.ExpiredAt.After(time.Now())
}

// IsEffective 启用且未过期
func (p *Policy) IsEffective() bool {
	return p != nil && p.Enabled && !p.IsExpired()
}

// HasRole 策略是否包含指定角色（单角色行）
func (p *Policy) HasRole(roleId uint64) bool {
	if p == nil {
		return false
	}
	p.EnsureRoleIds()
	return p.RoleId == roleId || slices.Contains(p.RoleIds, roleId)
}

// EnsureRoleIds 规范化 RoleId / RoleIds（兼容旧多角色 JSON）
func (p *Policy) EnsureRoleIds() {
	if p == nil {
		return
	}
	p.NormalizeRoleIds()
	if p.RoleId > 0 {
		p.RoleIds = []uint64{p.RoleId}
		return
	}
	if len(p.RoleIds) > 0 {
		p.RoleId = p.RoleIds[0]
		p.RoleIds = []uint64{p.RoleId}
	}
}

func NewCreatePolicyRequest() *CreatePolicyRequest {
	return &CreatePolicyRequest{
		Enabled:   true,
		Namespace: namespace.GLOBAL_NS_NAME,
		RoleIds:   []uint64{},
		GrantType: GrantPermanent,
		Source:    SourceManual,
	}
}

type CreatePolicyRequest struct {
	// RoleId 单角色授权（规范字段）
	RoleId uint64 `json:"role_id" gorm:"column:role_id;index" bson:"role_id" description:"角色ID"`
	// RoleIds 兼容：创建时可传多个（拆成多行）；读出时恒为 [role_id]
	RoleIds []uint64 `json:"role_ids" gorm:"column:role_ids;serializer:json;type:json" bson:"role_ids" description:"角色ID列表（兼容）"`
	// 用户ID
	UserId uint64 `json:"user_id" gorm:"column:user_id;type:uint;index" bson:"user_id" description:"用户ID"`
	// 所属空间编码；全局角色固定为 *
	Namespace string `json:"namespace" gorm:"column:namespace;type:varchar(64);index;not null;default:'*'" bson:"namespace" description:"所属空间编码，全局角色为 *"`
	// 是否启用
	Enabled bool `json:"enabled" gorm:"column:enabled;type:tinyint(1);default:1" bson:"enabled" description:"是否启用"`
	// 授权类型 permanent | temporary
	GrantType string `json:"grant_type" gorm:"column:grant_type;type:varchar(32);default:permanent" bson:"grant_type" description:"授权类型"`
	// 到期时间，为空表示永久有效（不过期）
	ExpiredAt *time.Time `json:"expired_at" gorm:"column:expired_at;type:timestamp;index" bson:"expired_at" description:"到期时间，空表示不过期" optional:"true"`
	// 来源 manual | access_request | system
	Source string `json:"source" gorm:"column:source;type:varchar(32);default:manual" bson:"source" description:"授权来源"`
	// 关联申请单
	RequestId uint64 `json:"request_id" gorm:"column:request_id;type:uint;index" bson:"request_id" description:"申请单ID" optional:"true"`
}

func (c *CreatePolicyRequest) SetRoleId(roleId uint64) *CreatePolicyRequest {
	c.RoleId = roleId
	c.RoleIds = []uint64{roleId}
	return c
}

func (c *CreatePolicyRequest) SetRoleIds(roleIds ...uint64) *CreatePolicyRequest {
	c.RoleIds = append([]uint64{}, roleIds...)
	if len(c.RoleIds) == 1 {
		c.RoleId = c.RoleIds[0]
	}
	return c
}

func (c *CreatePolicyRequest) SetUserId(userId uint64) *CreatePolicyRequest {
	c.UserId = userId
	return c
}

func (c *CreatePolicyRequest) SetNamespace(ns string) *CreatePolicyRequest {
	c.Namespace = ns
	return c
}

func (c *CreatePolicyRequest) SetEnabled(enabled bool) *CreatePolicyRequest {
	c.Enabled = enabled
	return c
}

func (c *CreatePolicyRequest) SetExpiredAt(t *time.Time) *CreatePolicyRequest {
	c.ExpiredAt = t
	return c
}

func (c *CreatePolicyRequest) Validate() error {
	return validator.Validate(c)
}

// NormalizeRoleIds 去重；RoleId 与 RoleIds 互相同步
func (c *CreatePolicyRequest) NormalizeRoleIds() {
	if c == nil {
		return
	}
	seen := map[uint64]struct{}{}
	out := make([]uint64, 0, len(c.RoleIds)+1)
	if c.RoleId > 0 {
		seen[c.RoleId] = struct{}{}
		out = append(out, c.RoleId)
	}
	for _, id := range c.RoleIds {
		if id == 0 {
			continue
		}
		if _, ok := seen[id]; ok {
			continue
		}
		seen[id] = struct{}{}
		out = append(out, id)
	}
	c.RoleIds = out
	if len(out) == 1 {
		c.RoleId = out[0]
	} else if len(out) == 0 {
		c.RoleId = 0
	}
}

// NormalizeGrantType 根据 ExpiredAt 推断授权类型
func (c *CreatePolicyRequest) NormalizeGrantType() {
	if c == nil {
		return
	}
	if c.ExpiredAt != nil {
		c.GrantType = GrantTemporary
		return
	}
	if c.GrantType == "" || c.GrantType == GrantTemporary {
		c.GrantType = GrantPermanent
	}
	if c.Source == "" {
		c.Source = SourceManual
	}
}
