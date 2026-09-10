package provider

import (
	"strings"
	"time"

	"github.com/google/uuid"
)

// Space LLM 选用模式（§7.3 多 Provider）。
const (
	SpaceLLMModePlatformDefault = "platform_default" // 跟平台默认 Provider / 启动配置
	SpaceLLMModeProviderRef     = "provider_ref"     // 选用平台目录中某一条
	SpaceLLMModeCustom          = "custom"           // 空间自填兼容字段
)

// LLMProvider 平台登记的 OpenAI 兼容出口（命名配置，非多厂商 SDK）。
type LLMProvider struct {
	Id             string `json:"id" gorm:"column:id;type:varchar(32);primaryKey"`
	Name           string `json:"name" gorm:"column:name;type:varchar(128);not null"`
	Description    string `json:"description,omitempty" gorm:"column:description;type:varchar(512)"`
	Enabled        bool   `json:"enabled" gorm:"column:enabled;not null;default:true"`
	IsDefault      bool   `json:"is_default" gorm:"column:is_default;not null;default:false;index"`
	BaseURL        string `json:"base_url" gorm:"column:base_url;type:varchar(512)"`
	APIKeySecretID string `json:"api_key_secret_id,omitempty" gorm:"column:api_key_secret_id;type:varchar(128)"`
	Model          string `json:"model" gorm:"column:model;type:varchar(128)"`
	Fallback       string `json:"fallback,omitempty" gorm:"column:fallback;type:varchar(16)"`
	CreateBy       string `json:"create_by,omitempty" gorm:"column:create_by;type:varchar(64)"`
	UpdateBy       string `json:"update_by,omitempty" gorm:"column:update_by;type:varchar(64)"`
	CreateAt       int64  `json:"create_at" gorm:"column:create_at"`
	UpdateAt       int64  `json:"update_at" gorm:"column:update_at"`
}

func (LLMProvider) TableName() string { return "ai_provider_llms" }

// ToLLMConfig 转为生效出口（绝对配置，不与启动配置再合并字段）。
func (p *LLMProvider) ToLLMConfig() LLMConfig {
	if p == nil {
		return LLMConfig{Fallback: FallbackRules}
	}
	fb := strings.ToLower(strings.TrimSpace(p.Fallback))
	if fb != FallbackError {
		fb = FallbackRules
	}
	return LLMConfig{
		Enabled:        p.Enabled,
		BaseURL:        strings.TrimSpace(p.BaseURL),
		APIKeySecretID: strings.TrimSpace(p.APIKeySecretID),
		Model:          strings.TrimSpace(p.Model),
		Fallback:       fb,
	}
}

// LLMProviderOption 空间下拉选项（精简）。
type LLMProviderOption struct {
	Id        string `json:"id"`
	Name      string `json:"name"`
	Enabled   bool   `json:"enabled"`
	IsDefault bool   `json:"is_default"`
	Model     string `json:"model,omitempty"`
	BaseURL   string `json:"base_url,omitempty"`
}

func (p *LLMProvider) AsOption() LLMProviderOption {
	if p == nil {
		return LLMProviderOption{}
	}
	return LLMProviderOption{
		Id:        p.Id,
		Name:      p.Name,
		Enabled:   p.Enabled,
		IsDefault: p.IsDefault,
		Model:     p.Model,
		BaseURL:   p.BaseURL,
	}
}

// CreateLLMProviderRequest 新建平台出口。
type CreateLLMProviderRequest struct {
	Name           string `json:"name"`
	Description    string `json:"description"`
	Enabled        *bool  `json:"enabled"`
	IsDefault      bool   `json:"is_default"`
	BaseURL        string `json:"base_url"`
	APIKeySecretID string `json:"api_key_secret_id"`
	Model          string `json:"model"`
	Fallback       string `json:"fallback"`
	CreateBy       string `json:"-"`
}

func (r *CreateLLMProviderRequest) Normalize() {
	if r == nil {
		return
	}
	r.Name = strings.TrimSpace(r.Name)
	r.Description = strings.TrimSpace(r.Description)
	r.BaseURL = strings.TrimSpace(r.BaseURL)
	r.APIKeySecretID = strings.TrimSpace(r.APIKeySecretID)
	r.Model = strings.TrimSpace(r.Model)
	r.Fallback = strings.ToLower(strings.TrimSpace(r.Fallback))
	r.CreateBy = strings.TrimSpace(r.CreateBy)
}

// UpdateLLMProviderRequest 更新平台出口。
type UpdateLLMProviderRequest struct {
	Id             string `json:"-"`
	Name           string `json:"name"`
	Description    string `json:"description"`
	Enabled        *bool  `json:"enabled"`
	BaseURL        string `json:"base_url"`
	APIKeySecretID string `json:"api_key_secret_id"`
	Model          string `json:"model"`
	Fallback       string `json:"fallback"`
	UpdateBy       string `json:"-"`
}

func (r *UpdateLLMProviderRequest) Normalize() {
	if r == nil {
		return
	}
	r.Id = strings.TrimSpace(r.Id)
	r.Name = strings.TrimSpace(r.Name)
	r.Description = strings.TrimSpace(r.Description)
	r.BaseURL = strings.TrimSpace(r.BaseURL)
	r.APIKeySecretID = strings.TrimSpace(r.APIKeySecretID)
	r.Model = strings.TrimSpace(r.Model)
	r.Fallback = strings.ToLower(strings.TrimSpace(r.Fallback))
	r.UpdateBy = strings.TrimSpace(r.UpdateBy)
}

func NewLLMProviderID() string {
	return "prv_" + strings.ReplaceAll(uuid.NewString(), "-", "")[:16]
}

func NewLLMProviderFromCreate(in *CreateLLMProviderRequest) *LLMProvider {
	now := time.Now().Unix()
	enabled := true
	if in != nil && in.Enabled != nil {
		enabled = *in.Enabled
	}
	fb := FallbackRules
	if in != nil && in.Fallback == FallbackError {
		fb = FallbackError
	}
	name := ""
	if in != nil {
		name = in.Name
	}
	p := &LLMProvider{
		Id:        NewLLMProviderID(),
		Name:      name,
		Enabled:   enabled,
		IsDefault: in != nil && in.IsDefault,
		Fallback:  fb,
		CreateAt:  now,
		UpdateAt:  now,
	}
	if in != nil {
		p.Description = in.Description
		p.BaseURL = in.BaseURL
		p.APIKeySecretID = in.APIKeySecretID
		p.Model = in.Model
		p.CreateBy = in.CreateBy
		p.UpdateBy = in.CreateBy
	}
	return p
}

// NormalizeSpaceLLMMode 校验/归一化 mode。
func NormalizeSpaceLLMMode(mode string) string {
	switch strings.ToLower(strings.TrimSpace(mode)) {
	case SpaceLLMModeProviderRef:
		return SpaceLLMModeProviderRef
	case SpaceLLMModeCustom:
		return SpaceLLMModeCustom
	case SpaceLLMModePlatformDefault, "":
		return SpaceLLMModePlatformDefault
	default:
		return ""
	}
}
