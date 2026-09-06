package deployspec

import (
	"strings"
	"time"

	"github.com/infraboard/shipdeck/server/mcenter/namespace"

	"github.com/google/uuid"
	"github.com/infraboard/mcube/v2/exception"
	"github.com/infraboard/mcube/v2/ioc/config/validator"
	"github.com/infraboard/mcube/v2/tools/pretty"
)

func NewDeploySpec(spec CreateDeploySpecSpec) *DeploySpec {
	now := time.Now()
	return &DeploySpec{
		Id:                   uuid.NewString(),
		CreateAt:             now,
		UpdateAt:             now,
		CreateDeploySpecSpec: spec,
		Version:              1,
	}
}

func NewCreateDeploySpecSpec() *CreateDeploySpecSpec {
	return &CreateDeploySpecSpec{
		Namespace: namespace.DEFAULT_NS_NAME,
		Enabled:   true,
		Profile:   PROFILE_GENERAL,
		Size:      SIZE_MEDIUM,
		Spec:      map[string]any{},
	}
}

type DeploySpec struct {
	Id       string    `json:"id" gorm:"column:id;type:varchar(64);primaryKey" description:"资源 Id"`
	CreateAt time.Time `json:"create_at" gorm:"column:create_at" description:"创建时间"`
	UpdateAt time.Time `json:"update_at" gorm:"column:update_at" description:"更新时间"`
	Version  int       `json:"version" gorm:"column:version;type:bigint;default:1" description:"版本"`

	CreateDeploySpecSpec
}

func (DeploySpec) TableName() string { return "mdeploy_deploy_specs" }

func (t *DeploySpec) String() string { return pretty.ToJSON(t) }

type CreateDeploySpecSpec struct {
	EnvironmentId string         `json:"environment_id" gorm:"column:environment_id;type:varchar(64);index;uniqueIndex:idx_ds_env_mode_name" validate:"required" description:"环境 Id"`
	Namespace     string         `json:"namespace" gorm:"column:namespace;type:varchar(64);index" description:"所属空间 code"`
	Name          string         `json:"name" gorm:"column:name;type:varchar(128);uniqueIndex:idx_ds_env_mode_name" validate:"required" description:"名称"`
	DisplayName   string         `json:"display_name" gorm:"column:display_name;type:varchar(128)" description:"展示名称"`
	Description   string         `json:"description" gorm:"column:description;type:text" description:"描述"`
	DeployMode    DEPLOY_MODE    `json:"deploy_mode" gorm:"column:deploy_mode;type:varchar(32);index;uniqueIndex:idx_ds_env_mode_name" validate:"required" description:"部署模式"`
	Profile       PROFILE        `json:"profile" gorm:"column:profile;type:varchar(32);index" description:"资源画像"`
	Size          SIZE           `json:"size" gorm:"column:size;type:varchar(32);index" description:"规格尺寸（tiny|small|medium|large|xlarge）"` // tiny|small|medium|large|xlarge
	IsDefault     bool           `json:"is_default" gorm:"column:is_default;type:bool;default:false;index" description:"是否默认"`
	Enabled       bool           `json:"enabled" gorm:"column:enabled;type:bool;default:true;index" description:"是否启用"`
	Spec          map[string]any `json:"spec" gorm:"column:spec;serializer:json;type:json" description:"规格内容"`
	FromPreset    string         `json:"from_preset,omitempty" gorm:"column:from_preset;type:varchar(128)" description:"来源预设标识"`
	CreateBy      string         `json:"create_by" gorm:"column:create_by;type:varchar(64)" description:"创建人"`
	UpdateBy      string         `json:"update_by" gorm:"column:update_by;type:varchar(64)" description:"更新人"`
}

func (r *CreateDeploySpecSpec) Validate() error {
	if err := validator.Validate(r); err != nil {
		return err
	}
	if !ValidMode(r.DeployMode) {
		return exception.NewBadRequest("invalid deploy_mode")
	}
	if !ValidProfile(r.Profile) {
		return exception.NewBadRequest("invalid profile")
	}
	if !ValidSize(r.Size) {
		return exception.NewBadRequest("invalid size")
	}
	if r.Profile == PROFILE_CUSTOM && strings.TrimSpace(r.Name) == "" {
		return exception.NewBadRequest("custom profile requires name")
	}
	return nil
}

func (r *CreateDeploySpecSpec) Normalize() {
	if r == nil {
		return
	}
	r.EnvironmentId = strings.TrimSpace(r.EnvironmentId)
	r.Namespace = strings.TrimSpace(r.Namespace)
	if r.Namespace == "" {
		r.Namespace = namespace.DEFAULT_NS_NAME
	}
	r.Name = strings.TrimSpace(r.Name)
	r.DisplayName = strings.TrimSpace(r.DisplayName)
	if r.DisplayName == "" {
		r.DisplayName = r.Name
	}
	r.Description = strings.TrimSpace(r.Description)
	r.DeployMode = DEPLOY_MODE(strings.ToLower(strings.TrimSpace(string(r.DeployMode))))
	r.Profile = PROFILE(strings.ToLower(strings.TrimSpace(string(r.Profile))))
	if r.Profile == "" {
		r.Profile = PROFILE_GENERAL
	}
	r.Size = SIZE(strings.ToLower(strings.TrimSpace(string(r.Size))))
	if r.Size == "" && r.Profile != PROFILE_CUSTOM {
		r.Size = SIZE_MEDIUM
	}
	r.FromPreset = strings.TrimSpace(r.FromPreset)
	if r.Spec == nil {
		r.Spec = map[string]any{}
	}
	r.CreateBy = strings.TrimSpace(r.CreateBy)
	r.UpdateBy = strings.TrimSpace(r.UpdateBy)
}

type UpdateDeploySpecSpec struct {
	Name        string         `json:"name" description:"名称"`
	DisplayName string         `json:"display_name" description:"展示名称"`
	Description string         `json:"description" description:"描述"`
	IsDefault   *bool          `json:"is_default,omitempty"`
	Enabled     *bool          `json:"enabled,omitempty" description:"是否启用"`
	Spec        map[string]any `json:"spec,omitempty"`
	UpdateBy    string         `json:"-"`
}

func (r *UpdateDeploySpecSpec) Normalize() {
	if r == nil {
		return
	}
	r.Name = strings.TrimSpace(r.Name)
	r.DisplayName = strings.TrimSpace(r.DisplayName)
	r.Description = strings.TrimSpace(r.Description)
	r.UpdateBy = strings.TrimSpace(r.UpdateBy)
}

func (t *DeploySpec) ApplyUpdate(in *UpdateDeploySpecSpec) {
	if t == nil || in == nil {
		return
	}
	if in.Name != "" {
		t.Name = in.Name
	}
	if in.DisplayName != "" {
		t.DisplayName = in.DisplayName
	}
	t.Description = in.Description
	if in.IsDefault != nil {
		t.IsDefault = *in.IsDefault
	}
	if in.Enabled != nil {
		t.Enabled = *in.Enabled
	}
	if in.Spec != nil {
		t.Spec = in.Spec
	}
	t.UpdateBy = in.UpdateBy
	t.UpdateAt = time.Now()
	t.Version++
}
