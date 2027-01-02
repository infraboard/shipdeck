package artifact

import (
	"context"
	"strings"
)

// QualityReadCache 是「一次读请求」内的质量核算缓存。
//
// 为什么需要：EvaluateQuality 每调用一次都会重跑 ensureQualityProfiles
// （4 档 Count + First + 回填 ✗），再各查一次空间策略 / 环境门禁 / 服务档位 / 制品 ✗。
// 发版单「就绪核算」按「服务 × 环境」逐格调用它，实测把
// mflow_artifact_quality_profiles 放大成 147 条、mflow_space_quality_policies 21 条 ✗
// —— 全是同一批「按 criticality / 按 namespace / 按 environment / 按 id」的重复读 ✓。
//
// 做法：**只在批量读请求（CDReadiness）里打开** ✓，把「质量档位、空间策略、环境门禁、
// 服务档位、制品」按 key 各记忆化一次 ✓。**绝不缓存评估结论** ✓ —— 证据会变 ✗。
// 写路径（发布/部署/校验）不打开 ⇒ 语义完全不变 ✓。
type QualityReadCache struct {
	profilesEnsured bool
	profiles        map[string]*ArtifactQualityProfile
	spacePolicy     map[string]*SpaceQualityPolicy
	envSettings     map[string]*ArtifactQualityEnvSettings
	serviceCrit     map[string]string
	artifacts       map[string]*AppArtifact
}

type qualityReadCacheKey struct{}

func newQualityReadCache() *QualityReadCache {
	return &QualityReadCache{
		profiles:    map[string]*ArtifactQualityProfile{},
		spacePolicy: map[string]*SpaceQualityPolicy{},
		envSettings: map[string]*ArtifactQualityEnvSettings{},
		serviceCrit: map[string]string{},
		artifacts:   map[string]*AppArtifact{},
	}
}

// WithQualityReadCache 为批量读请求打开质量核算缓存（嵌套调用复用同一个）。
func WithQualityReadCache(ctx context.Context) context.Context {
	if QualityReadCacheFromCtx(ctx) != nil {
		return ctx
	}
	return context.WithValue(ctx, qualityReadCacheKey{}, newQualityReadCache())
}

// QualityReadCacheFromCtx 取出请求级缓存；未打开时返回 nil（调用方必须回退直查 ✓）。
func QualityReadCacheFromCtx(ctx context.Context) *QualityReadCache {
	if ctx == nil {
		return nil
	}
	c, _ := ctx.Value(qualityReadCacheKey{}).(*QualityReadCache)
	return c
}

// ProfilesEnsured / MarkProfilesEnsured：ensureQualityProfiles 一次请求只跑一次。
func (c *QualityReadCache) ProfilesEnsured() bool {
	return c != nil && c.profilesEnsured
}

// MarkProfilesEnsured 标记本次请求的档位种子和回填已完成。
func (c *QualityReadCache) MarkProfilesEnsured() {
	if c != nil {
		c.profilesEnsured = true
	}
}

// Profile：按 criticality 记忆化质量档位。
func (c *QualityReadCache) Profile(criticality string) (*ArtifactQualityProfile, bool) {
	if c == nil {
		return nil, false
	}
	p, ok := c.profiles[strings.TrimSpace(criticality)]
	return p, ok
}

// PutProfile 把质量档位写入请求级只读缓存。
func (c *QualityReadCache) PutProfile(p *ArtifactQualityProfile) {
	if c == nil || p == nil {
		return
	}
	c.profiles[strings.TrimSpace(p.Criticality)] = p
}

// SpacePolicy：按 namespace 记忆化空间质量策略（nil 也要记，避免反复查「没有」）。
func (c *QualityReadCache) SpacePolicy(ns string) (*SpaceQualityPolicy, bool) {
	if c == nil {
		return nil, false
	}
	p, ok := c.spacePolicy[strings.TrimSpace(ns)]
	return p, ok
}

// PutSpacePolicy 把空间质量策略写入请求级只读缓存。
func (c *QualityReadCache) PutSpacePolicy(ns string, p *SpaceQualityPolicy) {
	if c == nil {
		return
	}
	c.spacePolicy[strings.TrimSpace(ns)] = p
}

// EnvSettings：按 environment_id 记忆化环境门禁设置。
func (c *QualityReadCache) EnvSettings(envID string) (*ArtifactQualityEnvSettings, bool) {
	if c == nil {
		return nil, false
	}
	s, ok := c.envSettings[strings.TrimSpace(envID)]
	return s, ok
}

// PutEnvSettings 把环境门禁设置写入请求级只读缓存。
func (c *QualityReadCache) PutEnvSettings(envID string, s *ArtifactQualityEnvSettings) {
	if c == nil || s == nil {
		return
	}
	c.envSettings[strings.TrimSpace(envID)] = s
}

// ServiceCriticality：按 service_id 记忆化档位（空结果也要记）。
func (c *QualityReadCache) ServiceCriticality(serviceID string) (string, bool) {
	if c == nil {
		return "", false
	}
	v, ok := c.serviceCrit[strings.TrimSpace(serviceID)]
	return v, ok
}

// PutServiceCriticality 把服务关键级解析结果写入请求级只读缓存。
func (c *QualityReadCache) PutServiceCriticality(serviceID, criticality string) {
	if c == nil {
		return
	}
	c.serviceCrit[strings.TrimSpace(serviceID)] = strings.TrimSpace(criticality)
}

// Artifact：按 id 记忆化制品描述（仅用于无 namespace 过滤的读 ✓）。
func (c *QualityReadCache) Artifact(id string) (*AppArtifact, bool) {
	if c == nil {
		return nil, false
	}
	a, ok := c.artifacts[strings.TrimSpace(id)]
	return a, ok
}

// PutArtifact 把制品详情写入请求级只读缓存。
func (c *QualityReadCache) PutArtifact(id string, a *AppArtifact) {
	if c == nil || a == nil {
		return
	}
	c.artifacts[strings.TrimSpace(id)] = a
}
