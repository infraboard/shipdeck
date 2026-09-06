package namespace

import (
	"github.com/infraboard/shipdeck/server/common"

	"github.com/infraboard/mcube/v2/ioc/config/validator"
	"github.com/infraboard/mcube/v2/tools/pretty"
)

func NewNamespace() *Namespace {
	return &Namespace{
		ResourceMeta: *common.NewResourceMeta(),
	}
}

type Namespace struct {
	// 基础数据
	common.ResourceMeta
	// 空间属性
	CreateNamespaceRequest
}

func (n *Namespace) IsOwner(ownerUserId uint64) bool {
	return n.OwnerUserId == ownerUserId
}

func (n *Namespace) IsDefault() bool {
	return n.Name == DEFAULT_NS_NAME || n.Code == DEFAULT_NS_NAME
}

// IsSystem 是否为系统空间（code=system）
func (n *Namespace) IsSystem() bool {
	return n != nil && n.Code == SYSTEM_NS_CODE
}

// IsProtected 内置特殊空间：default / system，不允许删除
func (n *Namespace) IsProtected() bool {
	if n == nil {
		return false
	}
	return n.IsDefault() || n.IsSystem() || IsReservedNamespaceCode(n.Code)
}

func (n *Namespace) TableName() string {
	return "namespaces"
}

func (n *Namespace) String() string {
	return pretty.ToJSON(n)
}

func NewCreateNamespaceRequest() *CreateNamespaceRequest {
	return &CreateNamespaceRequest{
		Labels:  map[string]string{},
		Extras:  map[string]string{},
		Enabled: true,
	}
}

type CreateNamespaceRequest struct {
	// 父Namespace Id
	ParentId uint64 `json:"parent_id" bson:"parent_id" gorm:"column:parent_id;type:uint;index" description:"父Namespace Id"`
	// 空间编码，全局唯一，创建后不可修改，业务引用以 code 为准
	Code string `json:"code" bson:"code" validate:"required" gorm:"column:code;type:varchar(64);not null;uniqueIndex" description:"空间编码" unique:"true" diff:"编码"`
	// 空间显示名称（别名），可修改
	Name string `json:"name" bson:"name" validate:"required" gorm:"column:name;type:varchar(200);not null;index" description:"空间显示名称" diff:"名称"`
	// 空间负责人
	OwnerUserId uint64 `json:"owner_user_id" bson:"owner_user_id" gorm:"column:owner_user_id;type:uint;index;not null" description:"空间负责人Id" diff:"负责人"`
	// 禁用项目, 该项目所有人暂时都无法访问
	Enabled bool `json:"enabled" bson:"enabled" gorm:"column:enabled;type:tinyint(1)" description:"是否启用" diff:"启用"`
	// 空间描述图片
	Icon string `json:"icon" bson:"icon" gorm:"column:icon;type:varchar(200)" description:"空间图标"`
	// 空间描述
	Description string `json:"description" bson:"description" gorm:"column:description;type:text" description:"空间描述" diff:"描述"`
	// 标签
	Labels map[string]string `json:"labels" bson:"labels" gorm:"column:labels;serializer:json" description:"标签" diff:"标签"`
	// 创建人
	CreateBy string `json:"create_by" gorm:"column:create_by;type:varchar(100)" description:"创建人"`
	// 更新人
	UpdateBy string `json:"update_by" gorm:"column:update_by;type:varchar(100)" description:"更新人"`
	// 扩展信息
	Extras map[string]string `json:"extras" bson:"extras" gorm:"column:extras;serializer:json" description:"扩展信息"`
}

func (r *CreateNamespaceRequest) Validate() error {
	return validator.Validate(r)
}
