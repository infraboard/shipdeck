package permission

import (
	"github.com/infraboard/shipdeck/server/common"
	"time"

	"github.com/infraboard/mcube/v2/tools/pretty"
)

func NewPermission() *Permission {
	return &Permission{
		ResourceMeta: *common.NewResourceMeta(),
		Enabled:      true,
	}
}

// Permission 能力点（落库，启动 Ensure）。
type Permission struct {
	common.ResourceMeta
	Code        string `json:"code" gorm:"column:code;type:varchar(128);uniqueIndex;not null" description:"结果码"`
	Domain      string `json:"domain" gorm:"column:domain;type:varchar(64);index"`
	Resource    string `json:"resource" gorm:"column:resource;type:varchar(64);index"`
	Action      string `json:"action" gorm:"column:action;type:varchar(64)"`
	AccessMode  string `json:"access_mode" gorm:"column:access_mode;type:varchar(16);index"`
	Scope       string `json:"scope" gorm:"column:scope;type:varchar(32);index" description:"作用域"`
	DisplayName string `json:"display_name" gorm:"column:display_name;type:varchar(200)" description:"展示名称"`
	Description string `json:"description" gorm:"column:description;type:text" description:"描述"`
	Sensitive   bool   `json:"sensitive" gorm:"column:sensitive;type:tinyint(1);default:0"`
	// AgentRisk 授权提醒级 low|medium|high
	AgentRisk string `json:"agent_risk" gorm:"column:agent_risk;type:varchar(16);index" optional:"true" description:"Agent 授权风险级"`
	Enabled     bool   `json:"enabled" gorm:"column:enabled;type:tinyint(1);default:1" description:"是否启用"`
}

func (p *Permission) TableName() string { return "permissions" }

func (p *Permission) String() string { return pretty.ToJSON(p) }

// RolePermission 角色 ↔ 能力绑定。
type RolePermission struct {
	Id        uint64     `json:"id" gorm:"primaryKey" description:"资源 Id"`
	RoleId    uint64     `json:"role_id" gorm:"column:role_id;uniqueIndex:uk_role_perm;not null" description:"role Id"`
	PermCode  string     `json:"perm_code" gorm:"column:perm_code;type:varchar(128);uniqueIndex:uk_role_perm;not null"`
	Locked    bool       `json:"locked" gorm:"column:locked;type:tinyint(1);default:0"` // 内置同步锁定
	CreatedAt time.Time  `json:"created_at" gorm:"column:created_at" description:"created 时间"`
	UpdatedAt *time.Time `json:"updated_at" gorm:"column:updated_at" description:"更新时间"`
}

func (r *RolePermission) TableName() string { return "role_permissions" }

func NewRolePermission(roleId uint64, permCode string, locked bool) *RolePermission {
	return &RolePermission{
		RoleId:    roleId,
		PermCode:  permCode,
		Locked:    locked,
		CreatedAt: time.Now(),
	}
}
