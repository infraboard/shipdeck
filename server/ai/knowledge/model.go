package knowledge

import (
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/infraboard/mcube/v2/exception"
	"github.com/infraboard/mcube/v2/tools/pretty"
)

const (
	// MaxInlineRunes 单条 inline 上限（~4KiB，设计 §5.3 / K1）。
	MaxInlineRunes = 4000
	// MaxPackKnowledgeRunes Pack 内 knowledge 合计上限（~16KiB）。
	MaxPackKnowledgeRunes = 16000
)

// Entry 空间 Runbook / 知识条目。
type Entry struct {
	ID        string    `json:"id" gorm:"column:id;type:varchar(64);primaryKey"`
	Namespace string    `json:"namespace" gorm:"column:namespace;type:varchar(64);not null;index"`
	Title     string    `json:"title" gorm:"column:title;type:varchar(256);not null"`
	// Surfaces 适用 surface；空=按 tags 与 surface 默认标签匹配；含 * 匹配全部。
	Surfaces []string `json:"surfaces" gorm:"column:surfaces;serializer:json;type:json"`
	Tags     []string `json:"tags" gorm:"column:tags;serializer:json;type:json"`
	// InlineMarkdown 正文（与 uri 三选一优先；有正文则注入 Pack）。
	InlineMarkdown string `json:"inline_markdown,omitempty" gorm:"column:inline_markdown;type:mediumtext"`
	// URI 仅链接时 Pack 只带 title+uri。
	URI      string     `json:"uri,omitempty" gorm:"column:uri;type:varchar(1024)"`
	Enabled  bool       `json:"enabled" gorm:"column:enabled;type:bool;default:true"`
	CreateAt time.Time  `json:"create_at" gorm:"column:create_at"`
	UpdateAt *time.Time `json:"update_at" gorm:"column:update_at"`
	CreateBy string     `json:"create_by" gorm:"column:create_by;type:varchar(100)"`
	UpdateBy string     `json:"update_by" gorm:"column:update_by;type:varchar(100)"`
}

func (e *Entry) TableName() string { return "ai_knowledge_entries" }
func (e *Entry) String() string    { return pretty.ToJSON(e) }

// ToPackEntry 转为 Pack 注入视图（Body 已是脱敏截断后的正文）。
func (e *Entry) ToPackEntry(body string) *PackEntry {
	if e == nil {
		return nil
	}
	return &PackEntry{
		ID:    e.ID,
		Title: e.Title,
		Tags:  append([]string{}, e.Tags...),
		Body:  body,
		URI:   e.URI,
	}
}

// PackEntry Pack.knowledge[] 元素。
type PackEntry struct {
	ID    string   `json:"id"`
	Title string   `json:"title"`
	Tags  []string `json:"tags,omitempty"`
	Body  string   `json:"body,omitempty"`
	URI   string   `json:"uri,omitempty"`
}

// UpsertEntryRequest 创建或更新（按 id；空 id 则新建）。
type UpsertEntryRequest struct {
	ID             string   `json:"id,omitempty"`
	Namespace      string   `json:"namespace" validate:"required"`
	Title          string   `json:"title" validate:"required"`
	Surfaces       []string `json:"surfaces"`
	Tags           []string `json:"tags"`
	InlineMarkdown string   `json:"inline_markdown"`
	URI            string   `json:"uri"`
	Enabled        *bool    `json:"enabled,omitempty"`
	Operator       string   `json:"-"`
}

func (r *UpsertEntryRequest) Validate() error {
	if r == nil {
		return exception.NewBadRequest("request is required")
	}
	r.Namespace = strings.TrimSpace(r.Namespace)
	r.Title = strings.TrimSpace(r.Title)
	r.InlineMarkdown = strings.TrimSpace(r.InlineMarkdown)
	r.URI = strings.TrimSpace(r.URI)
	if r.Namespace == "" {
		return exception.NewBadRequest("namespace is required")
	}
	if r.Title == "" {
		return exception.NewBadRequest("title is required")
	}
	if r.InlineMarkdown == "" && r.URI == "" {
		return exception.NewBadRequest("inline_markdown 与 uri 至少填一项")
	}
	if len([]rune(r.InlineMarkdown)) > MaxInlineRunes {
		return exception.NewBadRequest("inline_markdown 超过 %d 字符上限", MaxInlineRunes)
	}
	r.Surfaces = normalizeStrList(r.Surfaces)
	r.Tags = normalizeStrList(r.Tags)
	return nil
}

func (r *UpsertEntryRequest) ApplyNewID() {
	if strings.TrimSpace(r.ID) == "" {
		r.ID = "kb_" + strings.ReplaceAll(uuid.NewString(), "-", "")[:16]
	}
}

// DeleteEntryRequest 删除。
type DeleteEntryRequest struct {
	ID        string `json:"id" validate:"required"`
	Namespace string `json:"namespace" validate:"required"`
}

func (r *DeleteEntryRequest) Validate() error {
	if r == nil || strings.TrimSpace(r.ID) == "" || strings.TrimSpace(r.Namespace) == "" {
		return exception.NewBadRequest("id and namespace are required")
	}
	r.ID = strings.TrimSpace(r.ID)
	r.Namespace = strings.TrimSpace(r.Namespace)
	return nil
}

// QueryEntryRequest 列表。
type QueryEntryRequest struct {
	Namespace string `json:"namespace"`
	Surface   string `json:"surface,omitempty"`
	Enabled   *bool  `json:"enabled,omitempty"`
}

func normalizeStrList(in []string) []string {
	out := make([]string, 0, len(in))
	seen := map[string]struct{}{}
	for _, s := range in {
		s = strings.TrimSpace(s)
		if s == "" {
			continue
		}
		if _, ok := seen[s]; ok {
			continue
		}
		seen[s] = struct{}{}
		out = append(out, s)
	}
	return out
}

// MatchSurface 是否适用于该 surface（K1）。
func MatchSurface(e *Entry, surface string) bool {
	if e == nil || !e.Enabled {
		return false
	}
	surface = strings.TrimSpace(surface)
	if surface == "" {
		return true
	}
	if len(e.Surfaces) > 0 {
		for _, s := range e.Surfaces {
			if s == "*" || s == surface {
				return true
			}
		}
		return false
	}
	// 未声明 surfaces：用默认标签与条目 tags 求交
	want := DefaultTagsForSurface(surface)
	if len(want) == 0 {
		return true
	}
	if len(e.Tags) == 0 {
		return true
	}
	tagSet := map[string]struct{}{}
	for _, t := range e.Tags {
		tagSet[strings.ToLower(t)] = struct{}{}
	}
	for _, w := range want {
		if _, ok := tagSet[strings.ToLower(w)]; ok {
			return true
		}
	}
	return false
}

// DefaultTagsForSurface surface → 推荐 tags。
func DefaultTagsForSurface(surface string) []string {
	switch strings.TrimSpace(surface) {
	case "pipeline_task_failed":
		return []string{"pipeline", "task", "agent", "fail", "failure", "ci", "job"}
	case "release_session":
		return []string{"release", "deploy", "traffic", "promote"}
	case "artifact_quality":
		return []string{"artifact", "quality", "gate", "evidence"}
	case "verify_report":
		return []string{"verify", "evidence", "release", "e2e", "api"}
	case "alert_change":
		return []string{"alert", "change", "release"}
	case "generic":
		return []string{"assistant", "help", "runbook", "faq", "howto", "generic"}
	case "chatops":
		return []string{"alert", "change", "release", "chatops", "oncall"}
	default:
		return nil
	}
}

func FormatEntryLabel(e *Entry) string {
	if e == nil {
		return ""
	}
	if t := strings.TrimSpace(e.Title); t != "" {
		return t
	}
	return fmt.Sprintf("runbook:%s", e.ID)
}
