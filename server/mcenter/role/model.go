package role

import (
	"github.com/infraboard/shipdeck/server/common"
	"strings"

	"github.com/infraboard/mcube/v2/ioc/config/validator"
	"github.com/infraboard/mcube/v2/tools/pretty"
)

func NewRole() *Role {
	return &Role{
		ResourceMeta: *common.NewResourceMeta(),
	}
}

type Role struct {
	// 基础数据
	common.ResourceMeta
	// 角色创建信息
	CreateRoleRequest
}

func (r *Role) TableName() string {
	return "roles"
}

func (r *Role) String() string {
	return pretty.ToJSON(r)
}

func NewCreateRoleRequest() *CreateRoleRequest {
	return &CreateRoleRequest{
		Scope:          SCOPE_GLOBAL,
		UpdateRoleSpec: *NewUpdateRoleSpec(),
	}
}

func NewUpdateRoleSpec() *UpdateRoleSpec {
	enabled := true
	return &UpdateRoleSpec{
		Labels:  map[string]string{},
		Extras:  map[string]string{},
		Enabled: &enabled,
	}
}

// CreateRoleRequest 创建时字段：name/scope 创建后不可修改
type CreateRoleRequest struct {
	// 创建者ID
	CreateBy uint64 `json:"create_by" gorm:"column:create_by" description:"创建者ID" optional:"true"`
	// 角色名称（标识），创建后不可修改
	Name string `json:"name" gorm:"column:name;type:varchar(100);index" bson:"name" description:"角色名称"`
	// 角色作用域：global(全局) / namespace(空间)，创建后不可修改
	Scope string `json:"scope" gorm:"column:scope;type:varchar(32);index;default:global" bson:"scope" description:"角色作用域: global | namespace"`
	// 可编辑字段
	UpdateRoleSpec
}

// UpdateRoleSpec 可编辑字段
type UpdateRoleSpec struct {
	// 显示名称，可修改
	DisplayName string `json:"display_name" gorm:"column:display_name;type:varchar(200)" bson:"display_name" description:"显示名称"`
	// 角色描述
	Description string `json:"description" gorm:"column:description;type:text" bson:"description" description:"角色描述"`
	// 是否启用（指针以便 GORM 更新 false）
	Enabled *bool `json:"enabled" bson:"enabled" gorm:"column:enabled;type:tinyint(1)" description:"是否启用" optional:"true"`
	// 标签
	Labels map[string]string `json:"labels" bson:"labels" gorm:"column:labels;serializer:json" description:"标签" optional:"true"`
	// 其他扩展信息
	Extras map[string]string `json:"extras" gorm:"column:extras;serializer:json" description:"其他扩展信息" optional:"true"`
}

func (r *Role) IsGlobal() bool {
	return r.Scope == "" || r.Scope == SCOPE_GLOBAL
}

func (r *Role) IsNamespaceScope() bool {
	return r.Scope == SCOPE_NAMESPACE
}

// IsEnabled 默认视为启用
func (r *Role) IsEnabled() bool {
	return r.Enabled == nil || *r.Enabled
}

func (c *CreateRoleRequest) SetName(name string) *CreateRoleRequest {
	c.Name = name
	return c
}

// CreateRoleRequest 上覆盖嵌入类型的 Set*，保证链式调用仍返回 *CreateRoleRequest
func (c *CreateRoleRequest) SetDisplayName(displayName string) *CreateRoleRequest {
	c.DisplayName = displayName
	return c
}

func (c *CreateRoleRequest) SetDescription(description string) *CreateRoleRequest {
	c.Description = description
	return c
}

func (c *CreateRoleRequest) SetEnabled(enabled bool) *CreateRoleRequest {
	c.Enabled = &enabled
	return c
}

func (c *UpdateRoleSpec) SetDisplayName(displayName string) *UpdateRoleSpec {
	c.DisplayName = displayName
	return c
}

func (c *UpdateRoleSpec) SetDescription(description string) *UpdateRoleSpec {
	c.Description = description
	return c
}

func (c *UpdateRoleSpec) SetEnabled(enabled bool) *UpdateRoleSpec {
	c.Enabled = &enabled
	return c
}

func (r *CreateRoleRequest) Validate() error {
	if r.Scope == "" {
		r.Scope = SCOPE_GLOBAL
	}
	r.Name = strings.TrimSpace(r.Name)
	r.DisplayName = strings.TrimSpace(r.DisplayName)
	if r.DisplayName == "" {
		r.DisplayName = r.Name
	}
	if r.Enabled == nil {
		enabled := true
		r.Enabled = &enabled
	}
	return validator.Validate(r)
}

func (r *UpdateRoleSpec) Validate() error {
	r.DisplayName = strings.TrimSpace(r.DisplayName)
	r.Description = strings.TrimSpace(r.Description)
	if r.Enabled == nil {
		enabled := true
		r.Enabled = &enabled
	}
	return validator.Validate(r)
}
