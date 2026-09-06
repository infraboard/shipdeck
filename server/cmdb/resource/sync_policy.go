package resource

import (
	"strings"
	"time"

	"github.com/infraboard/mcube/v2/exception"
	"github.com/infraboard/mcube/v2/ioc/config/validator"
)

// LabelMatcher 空间自动同步标签匹配项（策略内多条为 OR）。
type LabelMatcher struct {
	// 标签键，如 product_line
	Key string `json:"key" description:"标签键，如 product_line"`
	// 标签值，如 a
	Value string `json:"value" description:"标签值，如 a"`
}

// NamespaceSyncPolicy 空间资源自动同步策略（每空间一行）。
// MatchLabels 组内 OR：资源任一标签命中即候选该空间。
type NamespaceSyncPolicy struct {
	// 空间编码（主键）
	Namespace string `json:"namespace" gorm:"column:namespace;type:varchar(100);primaryKey" description:"空间编码（主键）"`
	// 是否启用
	Enabled bool `json:"enabled" gorm:"column:enabled;type:bool;default:true" description:"是否启用"`
	// 匹配标签列表（OR）
	MatchLabels []LabelMatcher `json:"match_labels" gorm:"column:match_labels;serializer:json;type:json" description:"匹配标签列表（OR）"`
	// 最近更新时间
	UpdateAt time.Time `json:"update_at" gorm:"column:update_at" description:"最近更新时间"`
	// 更新人
	UpdateBy string `json:"update_by" gorm:"column:update_by;type:varchar(60)" description:"更新人"`
}

// TableName 同步策略表名。
func (NamespaceSyncPolicy) TableName() string { return "cmdb_resource_sync_policies" }

// NewNamespaceSyncPolicy 构造默认启用的空策略。
func NewNamespaceSyncPolicy(ns string) *NamespaceSyncPolicy {
	return &NamespaceSyncPolicy{
		Namespace:   strings.TrimSpace(ns),
		Enabled:     true,
		MatchLabels: []LabelMatcher{},
	}
}

// Matches 资源标签是否命中本策略任一 matcher（OR）。
func (p *NamespaceSyncPolicy) Matches(labels map[string]string) bool {
	if p == nil || !p.Enabled || len(p.MatchLabels) == 0 {
		return false
	}
	if labels == nil {
		return false
	}
	for _, m := range p.MatchLabels {
		k := strings.ToLower(strings.TrimSpace(m.Key))
		v := strings.TrimSpace(m.Value)
		if k == "" {
			continue
		}
		if strings.TrimSpace(labels[k]) == v {
			return true
		}
	}
	return false
}

// PutNamespaceSyncPolicyRequest 更新（覆盖）当前空间的同步策略。
type PutNamespaceSyncPolicyRequest struct {
	// 空间编码（由 API 注入为当前空间）
	Namespace string `json:"namespace" description:"空间编码（由 API 注入为当前空间）"`
	// 是否启用
	Enabled bool `json:"enabled" description:"是否启用"`
	// 匹配标签（OR）；可为空表示不参与自定义自动分配
	MatchLabels []LabelMatcher `json:"match_labels" description:"匹配标签（OR）；可为空表示不参与自定义自动分配"`
	// 更新人
	UpdateBy string `json:"-"`
}

// NewPutNamespaceSyncPolicyRequest 构造 Put 请求。
func NewPutNamespaceSyncPolicyRequest(ns string) *PutNamespaceSyncPolicyRequest {
	return &PutNamespaceSyncPolicyRequest{
		Namespace:   ns,
		Enabled:     true,
		MatchLabels: []LabelMatcher{},
	}
}

// Validate 校验空间与 matcher。
func (r *PutNamespaceSyncPolicyRequest) Validate() error {
	if r == nil {
		return exception.NewBadRequest("request is required")
	}
	if err := validator.Validate(r); err != nil {
		return err
	}
	if strings.TrimSpace(r.Namespace) == "" {
		return exception.NewBadRequest("namespace is required")
	}
	if len(r.MatchLabels) > 64 {
		return exception.NewBadRequest("match_labels 最多 64 条")
	}
	for _, m := range r.MatchLabels {
		if strings.TrimSpace(m.Key) == "" {
			return exception.NewBadRequest("match_labels.key 不能为空")
		}
	}
	return nil
}

// Normalize 规范化 matcher。
func (r *PutNamespaceSyncPolicyRequest) Normalize() {
	if r == nil {
		return
	}
	r.Namespace = strings.TrimSpace(r.Namespace)
	out := make([]LabelMatcher, 0, len(r.MatchLabels))
	seen := map[string]struct{}{}
	for _, m := range r.MatchLabels {
		k := strings.ToLower(strings.TrimSpace(m.Key))
		v := strings.TrimSpace(m.Value)
		if k == "" {
			continue
		}
		key := k + "=" + v
		if _, ok := seen[key]; ok {
			continue
		}
		seen[key] = struct{}{}
		out = append(out, LabelMatcher{Key: k, Value: v})
	}
	r.MatchLabels = out
}

// GetNamespaceSyncPolicyRequest 读取空间同步策略。
type GetNamespaceSyncPolicyRequest struct {
	Namespace string `json:"namespace" description:"所属空间 code"`
}

// NewGetNamespaceSyncPolicyRequest 构造 Get 请求。
func NewGetNamespaceSyncPolicyRequest(ns string) *GetNamespaceSyncPolicyRequest {
	return &GetNamespaceSyncPolicyRequest{Namespace: strings.TrimSpace(ns)}
}

// Validate 校验空间。
func (r *GetNamespaceSyncPolicyRequest) Validate() error {
	if r == nil || strings.TrimSpace(r.Namespace) == "" {
		return exception.NewBadRequest("namespace is required")
	}
	r.Namespace = strings.TrimSpace(r.Namespace)
	return nil
}
