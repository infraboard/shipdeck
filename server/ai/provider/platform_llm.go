package provider

import (
	"strings"
	"time"
)

// PlatformLLMID 旧单例行 Id（启动后可迁移进 Provider 目录）。
const PlatformLLMID = "default"

// PlatformLLM 旧版单例覆盖表；保留读迁移，新写入走 LLMProvider。
type PlatformLLM struct {
	Id             string  `json:"id" gorm:"column:id;type:varchar(32);primaryKey"`
	Enabled        *bool   `json:"enabled" gorm:"column:enabled"`
	BaseURL        *string `json:"base_url" gorm:"column:base_url;type:varchar(512)"`
	APIKeySecretID *string `json:"api_key_secret_id" gorm:"column:api_key_secret_id;type:varchar(128)"`
	Model          *string `json:"model" gorm:"column:model;type:varchar(128)"`
	Fallback       *string `json:"fallback" gorm:"column:fallback;type:varchar(16)"`
	UpdateBy       string  `json:"update_by,omitempty" gorm:"column:update_by;type:varchar(64)"`
	UpdateAt       int64   `json:"update_at" gorm:"column:update_at"`
}

func (PlatformLLM) TableName() string { return "ai_provider_platform_llms" }

func (s *PlatformLLM) HasAnyOverride() bool {
	if s == nil {
		return false
	}
	return s.Enabled != nil || s.BaseURL != nil || s.APIKeySecretID != nil || s.Model != nil || s.Fallback != nil
}

func (s *PlatformLLM) AsSpaceLLM() *SpaceLLM {
	if s == nil {
		return nil
	}
	return &SpaceLLM{
		Enabled:        s.Enabled,
		BaseURL:        s.BaseURL,
		APIKeySecretID: s.APIKeySecretID,
		Model:          s.Model,
		Fallback:       s.Fallback,
		UpdateBy:       s.UpdateBy,
		UpdateAt:       s.UpdateAt,
	}
}

// PlatformLLMView 平台出口总览（目录 + 默认 + 生效）。
type PlatformLLMView struct {
	Bootstrap         LLMConfig           `json:"bootstrap" description:"进程启动配置（toml/env），只读"`
	Providers         []LLMProvider       `json:"providers"`
	DefaultProviderID string              `json:"default_provider_id,omitempty"`
	Effective         LLMConfig           `json:"effective"`
	Source            string              `json:"source" description:"bootstrap|catalog"`
	ProviderOptions   []LLMProviderOption `json:"provider_options,omitempty"`
}

// PutPlatformLLMRequest 兼容：写入/更新「默认」Provider（无目录时创建）。
type PutPlatformLLMRequest struct {
	Name           string  `json:"name"`
	Enabled        *bool   `json:"enabled"`
	BaseURL        *string `json:"base_url"`
	APIKeySecretID *string `json:"api_key_secret_id"`
	Model          *string `json:"model"`
	Fallback       *string `json:"fallback"`
	UpdateBy       string  `json:"-"`
}

func (r *PutPlatformLLMRequest) Normalize() {
	if r == nil {
		return
	}
	r.Name = strings.TrimSpace(r.Name)
	r.UpdateBy = strings.TrimSpace(r.UpdateBy)
	if r.BaseURL != nil {
		v := strings.TrimSpace(*r.BaseURL)
		r.BaseURL = &v
		if v == "" {
			r.BaseURL = nil
		}
	}
	if r.APIKeySecretID != nil {
		v := strings.TrimSpace(*r.APIKeySecretID)
		r.APIKeySecretID = &v
		if v == "" {
			r.APIKeySecretID = nil
		}
	}
	if r.Model != nil {
		v := strings.TrimSpace(*r.Model)
		r.Model = &v
		if v == "" {
			r.Model = nil
		}
	}
	if r.Fallback != nil {
		v := strings.ToLower(strings.TrimSpace(*r.Fallback))
		r.Fallback = &v
		if v == "" {
			r.Fallback = nil
		}
	}
}

// LegacyToProvider 将旧单例合并到启动配置后写成一条 Provider。
func LegacyToProvider(boot LLMConfig, legacy *PlatformLLM, by string) *LLMProvider {
	cfg := MergeLLMConfig(boot, legacy.AsSpaceLLM())
	now := time.Now().Unix()
	return &LLMProvider{
		Id:             NewLLMProviderID(),
		Name:           "控制台默认",
		Description:    "由旧版单例出口迁移",
		Enabled:        cfg.Enabled,
		IsDefault:      true,
		BaseURL:        cfg.BaseURL,
		APIKeySecretID: cfg.APIKeySecretID,
		Model:          cfg.Model,
		Fallback:       cfg.Fallback,
		CreateBy:       by,
		UpdateBy:       by,
		CreateAt:       now,
		UpdateAt:       now,
	}
}
