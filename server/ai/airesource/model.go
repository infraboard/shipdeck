package airesource

import (
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/infraboard/mcube/v2/exception"
	"github.com/infraboard/mcube/v2/tools/pretty"
)

const (
	// MaxBodyRunes 空间覆盖正文上限。
	MaxBodyRunes = 16000
)

// Resource 空间覆盖或平台基线覆盖行。代码内置角色基线见 BaselineResources；
// 平台改基线写入 namespace=_platform 且 owner_scope=role。
type Resource struct {
	ID          string     `json:"id" gorm:"column:id;type:varchar(64);primaryKey"`
	OwnerScope  string     `json:"owner_scope" gorm:"column:owner_scope;type:varchar(32);not null"`
	Namespace   string     `json:"namespace" gorm:"column:namespace;type:varchar(64);not null;uniqueIndex:uk_ai_res_overlay,priority:1"`
	Kind        string     `json:"kind" gorm:"column:kind;type:varchar(32);not null;uniqueIndex:uk_ai_res_overlay,priority:2"`
	LogicalName string     `json:"logical_name" gorm:"column:logical_name;type:varchar(64);not null;uniqueIndex:uk_ai_res_overlay,priority:3"`
	Audience    string     `json:"audience" gorm:"column:audience;type:varchar(32);not null;uniqueIndex:uk_ai_res_overlay,priority:4"`
	Consume     string     `json:"consume" gorm:"column:consume;type:varchar(16);not null"`
	GrantHint   string     `json:"grant_hint,omitempty" gorm:"column:grant_hint;type:varchar(64)"`
	Title       string     `json:"title" gorm:"column:title;type:varchar(256);not null"`
	Body        string     `json:"body" gorm:"column:body;type:mediumtext"`
	Revision    int        `json:"revision" gorm:"column:revision;type:int;not null;default:1"`
	Enabled     bool       `json:"enabled" gorm:"column:enabled;type:bool;default:true"`
	CreateAt    time.Time  `json:"create_at" gorm:"column:create_at"`
	UpdateAt    *time.Time `json:"update_at" gorm:"column:update_at"`
	CreateBy    string     `json:"create_by" gorm:"column:create_by;type:varchar(100)"`
	UpdateBy    string     `json:"update_by" gorm:"column:update_by;type:varchar(100)"`
}

func (e *Resource) TableName() string { return "ai_resource_entries" }
func (e *Resource) String() string    { return pretty.ToJSON(e) }

func (e *Resource) MergeKey() string {
	if e == nil {
		return ""
	}
	return e.Kind + "/" + e.LogicalName + "/" + e.Audience
}

func BaselineID(kind, audience, logicalName string) string {
	return "role." + kind + "." + audience + "." + logicalName
}

func IsBaselineID(id string) bool {
	return strings.HasPrefix(strings.TrimSpace(id), "role.")
}

// ParseBaselineID 解析 role.{kind}.{audience}.{logical_name}。
func ParseBaselineID(id string) (kind, audience, logicalName string, err error) {
	id = strings.TrimSpace(id)
	if !IsBaselineID(id) {
		return "", "", "", exception.NewBadRequest("不是角色基线 Id")
	}
	rest := strings.TrimPrefix(id, "role.")
	parts := strings.SplitN(rest, ".", 3)
	if len(parts) != 3 || parts[0] == "" || parts[1] == "" || parts[2] == "" {
		return "", "", "", exception.NewBadRequest("基线 Id 无效")
	}
	return parts[0], parts[1], parts[2], nil
}

// Hit 检索/列表视图：内置 → 平台覆盖 → 空间覆盖，空间赢。
type Hit struct {
	ID             string `json:"id"`
	OwnerScope     string `json:"owner_scope"`
	Namespace      string `json:"namespace,omitempty"`
	Kind           string `json:"kind"`
	LogicalName    string `json:"logical_name"`
	Audience       string `json:"audience"`
	Consume        string `json:"consume"`
	GrantHint      string `json:"grant_hint,omitempty"`
	Title          string `json:"title"`
	Body           string `json:"body,omitempty"`
	Revision       int    `json:"revision"`
	Enabled        bool   `json:"enabled"`
	Overridden     bool   `json:"overridden"`
	BodyElided     bool   `json:"body_elided,omitempty"`
	OverlayID      string `json:"overlay_id,omitempty"`
	BaselineID     string `json:"baseline_id,omitempty"`
	BaselineTitle  string `json:"baseline_title,omitempty"`
	PlatformEdited bool   `json:"platform_edited"`
	PlatformID     string `json:"platform_id,omitempty"`
}

type SearchRequest struct {
	Namespace   string `json:"namespace"`
	Audience    string `json:"audience,omitempty"`
	Kind        string `json:"kind,omitempty"`
	Query            string `json:"query,omitempty"`
	IncludeBody      bool   `json:"include_body,omitempty"`
	IncludeDisabled  bool   `json:"include_disabled,omitempty"`
}

type GetRequest struct {
	ID        string `json:"id"`
	Namespace string `json:"namespace,omitempty"`
}

type UpsertOverlayRequest struct {
	ID          string `json:"id,omitempty"`
	Namespace   string `json:"namespace"`
	Kind        string `json:"kind"`
	LogicalName string `json:"logical_name"`
	Audience    string `json:"audience"`
	Consume     string `json:"consume,omitempty"`
	GrantHint   string `json:"grant_hint,omitempty"`
	Title       string `json:"title"`
	Body        string `json:"body"`
	Enabled     *bool  `json:"enabled,omitempty"`
	Operator    string `json:"-"`
}

func (r *UpsertOverlayRequest) Validate() error {
	if r == nil {
		return exception.NewBadRequest("request is required")
	}
	r.Namespace = strings.TrimSpace(r.Namespace)
	r.Kind = strings.TrimSpace(r.Kind)
	r.LogicalName = strings.TrimSpace(r.LogicalName)
	r.Audience = strings.TrimSpace(r.Audience)
	r.Consume = strings.TrimSpace(r.Consume)
	r.GrantHint = strings.TrimSpace(r.GrantHint)
	r.Title = strings.TrimSpace(r.Title)
	r.Body = strings.TrimSpace(r.Body)
	r.ID = strings.TrimSpace(r.ID)
	if r.Namespace == "" {
		return exception.NewBadRequest("namespace is required")
	}
	if IsPlatformNamespace(r.Namespace) {
		return exception.NewBadRequest("不能使用保留空间")
	}
	if err := validateWritableResource(r.Kind, r.LogicalName, r.Audience, r.Consume, r.Title, r.Body, r.GrantHint); err != nil {
		return err
	}
	if r.LogicalName == "" {
		r.LogicalName = LogicalNameDefault
	}
	if r.Consume == "" {
		r.Consume = DefaultConsumeForKind(r.Kind)
	}
	if err := AssertSafetyFloorWrite(r.Kind, r.Audience, r.LogicalName, r.Body, r.Enabled); err != nil {
		return err
	}
	return nil
}

func (r *UpsertOverlayRequest) ApplyNewID() {
	if strings.TrimSpace(r.ID) == "" {
		r.ID = "res_" + strings.ReplaceAll(uuid.NewString(), "-", "")[:16]
	}
}

type DeleteOverlayRequest struct {
	ID        string `json:"id"`
	Namespace string `json:"namespace"`
}

func (r *DeleteOverlayRequest) Validate() error {
	if r == nil || strings.TrimSpace(r.ID) == "" || strings.TrimSpace(r.Namespace) == "" {
		return exception.NewBadRequest("id and namespace are required")
	}
	if IsBaselineID(r.ID) {
		return exception.NewBadRequest("角色基线不能删除")
	}
	r.ID = strings.TrimSpace(r.ID)
	r.Namespace = strings.TrimSpace(r.Namespace)
	if IsPlatformNamespace(r.Namespace) {
		return exception.NewBadRequest("不能删除平台基线，请走 /baselines")
	}
	return nil
}

type DirectoryBaselinesRequest struct {
	Audience string `json:"audience,omitempty"`
	Kind     string `json:"kind,omitempty"`
}

type UpsertBaselineRequest struct {
	ID          string `json:"id,omitempty"`
	Kind        string `json:"kind"`
	LogicalName string `json:"logical_name"`
	Audience    string `json:"audience"`
	Consume     string `json:"consume,omitempty"`
	GrantHint   string `json:"grant_hint,omitempty"`
	Title       string `json:"title"`
	Body        string `json:"body"`
	Enabled     *bool  `json:"enabled,omitempty"`
	Operator    string `json:"-"`
}

func (r *UpsertBaselineRequest) Validate() error {
	if r == nil {
		return exception.NewBadRequest("request is required")
	}
	r.Kind = strings.TrimSpace(r.Kind)
	r.LogicalName = strings.TrimSpace(r.LogicalName)
	r.Audience = strings.TrimSpace(r.Audience)
	r.Consume = strings.TrimSpace(r.Consume)
	r.GrantHint = strings.TrimSpace(r.GrantHint)
	r.Title = strings.TrimSpace(r.Title)
	r.Body = strings.TrimSpace(r.Body)
	r.ID = strings.TrimSpace(r.ID)
	if IsBaselineID(r.ID) {
		kind, audience, name, err := ParseBaselineID(r.ID)
		if err != nil {
			return err
		}
		if r.Kind == "" {
			r.Kind = kind
		}
		if r.Audience == "" {
			r.Audience = audience
		}
		if r.LogicalName == "" {
			r.LogicalName = name
		}
		r.ID = ""
	}
	if err := validateWritableResource(r.Kind, r.LogicalName, r.Audience, r.Consume, r.Title, r.Body, r.GrantHint); err != nil {
		return err
	}
	if r.LogicalName == "" {
		r.LogicalName = LogicalNameDefault
	}
	if r.Consume == "" {
		r.Consume = DefaultConsumeForKind(r.Kind)
	}
	if err := AssertSafetyFloorWrite(r.Kind, r.Audience, r.LogicalName, r.Body, r.Enabled); err != nil {
		return err
	}
	return nil
}

func (r *UpsertBaselineRequest) ApplyNewID() {
	if strings.TrimSpace(r.ID) == "" {
		r.ID = "base_" + strings.ReplaceAll(uuid.NewString(), "-", "")[:16]
	}
}

type DeleteBaselineRequest struct {
	ID string `json:"id"`
}

func (r *DeleteBaselineRequest) Validate() error {
	if r == nil || strings.TrimSpace(r.ID) == "" {
		return exception.NewBadRequest("id is required")
	}
	r.ID = strings.TrimSpace(r.ID)
	return nil
}

type DirectoryRequest struct {
	Namespace string `json:"namespace"`
	Audience  string `json:"audience,omitempty"`
	Kind      string `json:"kind,omitempty"`
}

func validateWritableResource(kind, logicalName, audience, consume, title, body, grantHint string) error {
	if !ValidKind(kind) || kind == KindKnowledge {
		return exception.NewBadRequest("kind 无效或请走空间知识库")
	}
	if logicalName != "" && (strings.ContainsAny(logicalName, `/\`) || strings.Contains(logicalName, "..")) {
		return exception.NewBadRequest("logical_name 无效")
	}
	if !ValidAudience(audience) {
		return exception.NewBadRequest("audience 须为 all|dev|test|ops")
	}
	if consume != "" && !ValidConsume(consume) {
		return exception.NewBadRequest("consume 无效")
	}
	if !ValidGrantHint(grantHint) {
		return exception.NewBadRequest("grant_hint 无效")
	}
	if title == "" {
		return exception.NewBadRequest("title is required")
	}
	if body == "" {
		return exception.NewBadRequest("body is required")
	}
	if len([]rune(body)) > MaxBodyRunes {
		return exception.NewBadRequest("body 超过 %d 字符上限", MaxBodyRunes)
	}
	if kind == KindMcpSnippet {
		return ValidateMcpSnippetBody(body)
	}
	return nil
}
