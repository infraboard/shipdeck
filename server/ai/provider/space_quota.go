package provider

import (
	"strings"
	"time"
)

// SpaceQuota 空间 LLM 配额覆盖（每空间一行；字段 nil = 继承平台默认）。
// 0 表示该项不限额（与平台 QuotaPolicy 语义一致）。
type SpaceQuota struct {
	Namespace           string `json:"namespace" gorm:"column:namespace;type:varchar(128);primaryKey"`
	SpaceRPM            *int   `json:"space_rpm" gorm:"column:space_rpm"`
	SpaceDailyTokens    *int   `json:"space_daily_tokens" gorm:"column:space_daily_tokens"`
	MaxInflightPerSpace *int   `json:"max_inflight_per_space" gorm:"column:max_inflight_per_space"`
	MaxInflightPerUser  *int   `json:"max_inflight_per_user" gorm:"column:max_inflight_per_user"`
	UpdateAt            int64  `json:"update_at" gorm:"column:update_at"`
	UpdateBy            string `json:"update_by" gorm:"column:update_by;type:varchar(64)"`
}

func (SpaceQuota) TableName() string { return "ai_provider_space_quotas" }

// HasAnyOverride 是否至少覆盖一项。
func (s *SpaceQuota) HasAnyOverride() bool {
	if s == nil {
		return false
	}
	return s.SpaceRPM != nil || s.SpaceDailyTokens != nil ||
		s.MaxInflightPerSpace != nil || s.MaxInflightPerUser != nil
}

// PutSpaceQuotaRequest 覆盖写入空间配额（全量替换覆盖字段；全 null 等价删除）。
type PutSpaceQuotaRequest struct {
	Namespace           string `json:"namespace"`
	SpaceRPM            *int   `json:"space_rpm"`
	SpaceDailyTokens    *int   `json:"space_daily_tokens"`
	MaxInflightPerSpace *int   `json:"max_inflight_per_space"`
	MaxInflightPerUser  *int   `json:"max_inflight_per_user"`
	UpdateBy            string `json:"-"`
}

func (r *PutSpaceQuotaRequest) Normalize() {
	if r == nil {
		return
	}
	r.Namespace = strings.TrimSpace(r.Namespace)
	r.UpdateBy = strings.TrimSpace(r.UpdateBy)
}

// SpaceQuotaView GET 视图：覆盖 + 生效策略。
type SpaceQuotaView struct {
	Namespace string       `json:"namespace"`
	Override  *SpaceQuota  `json:"override,omitempty"`
	Effective QuotaPolicy  `json:"effective"`
	Source    string       `json:"source" description:"platform|override"`
	Platform  QuotaPolicy  `json:"platform" description:"平台默认（未合并）"`
}

// MergeQuotaPolicy 将空间覆盖合并进平台策略（nil 字段继承）。
func MergeQuotaPolicy(platform QuotaPolicy, ov *SpaceQuota) QuotaPolicy {
	out := platform
	if ov == nil {
		return out
	}
	if ov.SpaceRPM != nil {
		out.SpaceRPM = *ov.SpaceRPM
	}
	if ov.SpaceDailyTokens != nil {
		out.SpaceDailyTokens = *ov.SpaceDailyTokens
	}
	if ov.MaxInflightPerSpace != nil {
		out.MaxInflightPerSpace = *ov.MaxInflightPerSpace
	}
	if ov.MaxInflightPerUser != nil {
		out.MaxInflightPerUser = *ov.MaxInflightPerUser
	}
	return out
}

// NewSpaceQuotaFromPut 构造落库行。
func NewSpaceQuotaFromPut(in *PutSpaceQuotaRequest) *SpaceQuota {
	if in == nil {
		return nil
	}
	return &SpaceQuota{
		Namespace:           strings.TrimSpace(in.Namespace),
		SpaceRPM:            in.SpaceRPM,
		SpaceDailyTokens:    in.SpaceDailyTokens,
		MaxInflightPerSpace: in.MaxInflightPerSpace,
		MaxInflightPerUser:  in.MaxInflightPerUser,
		UpdateAt:            time.Now().Unix(),
		UpdateBy:            strings.TrimSpace(in.UpdateBy),
	}
}
