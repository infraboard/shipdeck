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

// SpaceLLM 空间 LLM 出口（选用平台默认 / 指定 Provider / 自定义）。
type SpaceLLM struct {
	Namespace      string  `json:"namespace" gorm:"column:namespace;type:varchar(128);primaryKey"`
	Mode           string  `json:"mode" gorm:"column:mode;type:varchar(32)"`
	ProviderID     string  `json:"provider_id,omitempty" gorm:"column:provider_id;type:varchar(32);index"`
	Enabled        *bool   `json:"enabled" gorm:"column:enabled"`
	BaseURL        *string `json:"base_url" gorm:"column:base_url;type:varchar(512)"`
	APIKeySecretID *string `json:"api_key_secret_id" gorm:"column:api_key_secret_id;type:varchar(128)"`
	Model          *string `json:"model" gorm:"column:model;type:varchar(128)"`
	Fallback       *string `json:"fallback" gorm:"column:fallback;type:varchar(32)"`
	UpdateAt       int64   `json:"update_at" gorm:"column:update_at"`
	UpdateBy       string  `json:"update_by" gorm:"column:update_by;type:varchar(64)"`
}

func (SpaceLLM) TableName() string { return "ai_provider_space_llms" }

// ResolvedMode 推导选用模式（兼容旧行：仅有字段覆盖 → custom）。
func (s *SpaceLLM) ResolvedMode() string {
	if s == nil {
		return SpaceLLMModePlatformDefault
	}
	if m := NormalizeSpaceLLMMode(s.Mode); m != "" && m != SpaceLLMModePlatformDefault {
		return m
	}
	if s.Mode == SpaceLLMModePlatformDefault {
		return SpaceLLMModePlatformDefault
	}
	// 旧数据：无 mode，有字段覆盖 → custom
	if s.HasCustomFields() || strings.TrimSpace(s.ProviderID) != "" {
		if strings.TrimSpace(s.ProviderID) != "" && !s.HasCustomFields() {
			return SpaceLLMModeProviderRef
		}
		if s.HasCustomFields() {
			return SpaceLLMModeCustom
		}
	}
	if m := NormalizeSpaceLLMMode(s.Mode); m != "" {
		return m
	}
	return SpaceLLMModePlatformDefault
}

// HasCustomFields 是否填写了自定义兼容字段。
func (s *SpaceLLM) HasCustomFields() bool {
	if s == nil {
		return false
	}
	return s.Enabled != nil || s.BaseURL != nil || s.APIKeySecretID != nil ||
		s.Model != nil || s.Fallback != nil
}

// HasAnyOverride 是否偏离平台默认（需落库）。
func (s *SpaceLLM) HasAnyOverride() bool {
	if s == nil {
		return false
	}
	switch s.ResolvedMode() {
	case SpaceLLMModeProviderRef, SpaceLLMModeCustom:
		return true
	default:
		return false
	}
}

// PutSpaceLLMRequest 全量设置空间出口。
type PutSpaceLLMRequest struct {
	Namespace      string  `json:"namespace"`
	Mode           string  `json:"mode"` // platform_default|provider_ref|custom
	ProviderID     string  `json:"provider_id"`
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
	r.ProviderID = strings.TrimSpace(r.ProviderID)
	r.Mode = NormalizeSpaceLLMMode(r.Mode)
	if r.Mode == "" {
		// 兼容旧客户端：无 mode 时按字段推断
		if r.ProviderID != "" {
			r.Mode = SpaceLLMModeProviderRef
		} else if r.Enabled != nil || (r.BaseURL != nil && strings.TrimSpace(*r.BaseURL) != "") ||
			(r.Model != nil && strings.TrimSpace(*r.Model) != "") ||
			(r.APIKeySecretID != nil && strings.TrimSpace(*r.APIKeySecretID) != "") ||
			(r.Fallback != nil && strings.TrimSpace(*r.Fallback) != "") {
			r.Mode = SpaceLLMModeCustom
		} else {
			r.Mode = SpaceLLMModePlatformDefault
		}
	}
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
	Namespace  string              `json:"namespace"`
	Mode       string              `json:"mode" description:"platform_default|provider_ref|custom"`
	ProviderID string              `json:"provider_id,omitempty"`
	Override   *SpaceLLM           `json:"override,omitempty"`
	Effective  LLMConfig           `json:"effective"`
	Source     string              `json:"source" description:"platform|provider_ref|custom（custom 时前端可当 override）"`
	Platform   LLMConfig           `json:"platform"`
	Providers  []LLMProviderOption `json:"providers,omitempty"`
}

// MergeLLMConfig 合并空间自定义字段；nil 字段继承平台。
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
	row := &SpaceLLM{
		Namespace:  strings.TrimSpace(in.Namespace),
		Mode:       in.Mode,
		ProviderID: in.ProviderID,
		UpdateAt:   time.Now().Unix(),
		UpdateBy:   strings.TrimSpace(in.UpdateBy),
	}
	switch in.Mode {
	case SpaceLLMModeProviderRef:
		// 仅存引用
	case SpaceLLMModeCustom:
		row.Enabled = in.Enabled
		row.BaseURL = in.BaseURL
		row.APIKeySecretID = in.APIKeySecretID
		row.Model = in.Model
		row.Fallback = in.Fallback
	default:
		row.Mode = SpaceLLMModePlatformDefault
	}
	return row
}
