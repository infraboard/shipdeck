package provider

import (
	"strings"
	"time"
)

// LLMConfig 页内 LLM 出口生效配置（平台或合并空间覆盖后）。
type LLMConfig struct {
	Enabled        bool   `json:"enabled"`
	BaseURL        string `json:"base_url"`
	APIKeySecretID string `json:"api_key_secret_id,omitempty"`
	Model          string `json:"model"`
	Fallback       string `json:"fallback,omitempty"`
}

// SpaceLLM 空间 LLM 出口覆盖（§7.3；每空间一行；nil = 继承平台）。
type SpaceLLM struct {
	Namespace      string  `json:"namespace" gorm:"column:namespace;type:varchar(128);primaryKey"`
	Enabled        *bool   `json:"enabled" gorm:"column:enabled"`
	BaseURL        *string `json:"base_url" gorm:"column:base_url;type:varchar(512)"`
	APIKeySecretID *string `json:"api_key_secret_id" gorm:"column:api_key_secret_id;type:varchar(128)"`
	Model          *string `json:"model" gorm:"column:model;type:varchar(128)"`
	Fallback       *string `json:"fallback" gorm:"column:fallback;type:varchar(32)"`
	UpdateAt       int64   `json:"update_at" gorm:"column:update_at"`
	UpdateBy       string  `json:"update_by" gorm:"column:update_by;type:varchar(64)"`
}

func (SpaceLLM) TableName() string { return "ai_provider_space_llms" }

// HasAnyOverride 是否至少覆盖一项。
func (s *SpaceLLM) HasAnyOverride() bool {
	if s == nil {
		return false
	}
	return s.Enabled != nil || s.BaseURL != nil || s.APIKeySecretID != nil ||
		s.Model != nil || s.Fallback != nil
}

// PutSpaceLLMRequest 全量替换覆盖字段；全 null 等价删除。
type PutSpaceLLMRequest struct {
	Namespace      string  `json:"namespace"`
	Enabled        *bool   `json:"enabled"`
	BaseURL        *string `json:"base_url"`
	APIKeySecretID *string `json:"api_key_secret_id"`
	Model          *string `json:"model"`
	Fallback       *string `json:"fallback"`
	UpdateBy       string  `json:"-"`
}

func (r *PutSpaceLLMRequest) Normalize() {
	if r == nil {
		return
	}
	r.Namespace = strings.TrimSpace(r.Namespace)
	r.UpdateBy = strings.TrimSpace(r.UpdateBy)
	if r.BaseURL != nil {
		v := strings.TrimSpace(*r.BaseURL)
		r.BaseURL = &v
	}
	if r.APIKeySecretID != nil {
		v := strings.TrimSpace(*r.APIKeySecretID)
		r.APIKeySecretID = &v
	}
	if r.Model != nil {
		v := strings.TrimSpace(*r.Model)
		r.Model = &v
	}
	if r.Fallback != nil {
		v := strings.ToLower(strings.TrimSpace(*r.Fallback))
		r.Fallback = &v
	}
}

// SpaceLLMView GET 视图。
type SpaceLLMView struct {
	Namespace string     `json:"namespace"`
	Override  *SpaceLLM  `json:"override,omitempty"`
	Effective LLMConfig  `json:"effective"`
	Source    string     `json:"source" description:"platform|override"`
	Platform  LLMConfig  `json:"platform"`
}

// MergeLLMConfig 合并空间覆盖；nil 字段继承平台。Backend/密钥明文不进视图。
func MergeLLMConfig(platform LLMConfig, ov *SpaceLLM) LLMConfig {
	out := platform
	if ov == nil {
		return out
	}
	if ov.Enabled != nil {
		out.Enabled = *ov.Enabled
	}
	if ov.BaseURL != nil {
		out.BaseURL = strings.TrimSpace(*ov.BaseURL)
	}
	if ov.APIKeySecretID != nil {
		out.APIKeySecretID = strings.TrimSpace(*ov.APIKeySecretID)
	}
	if ov.Model != nil {
		out.Model = strings.TrimSpace(*ov.Model)
	}
	if ov.Fallback != nil {
		out.Fallback = strings.ToLower(strings.TrimSpace(*ov.Fallback))
	}
	return out
}

// NewSpaceLLMFromPut 构造落库行。
func NewSpaceLLMFromPut(in *PutSpaceLLMRequest) *SpaceLLM {
	if in == nil {
		return nil
	}
	return &SpaceLLM{
		Namespace:      strings.TrimSpace(in.Namespace),
		Enabled:        in.Enabled,
		BaseURL:        in.BaseURL,
		APIKeySecretID: in.APIKeySecretID,
		Model:          in.Model,
		Fallback:       in.Fallback,
		UpdateAt:       time.Now().Unix(),
		UpdateBy:       strings.TrimSpace(in.UpdateBy),
	}
}
