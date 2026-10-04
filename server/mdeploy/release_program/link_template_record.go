package releaseprogram

import (
	"strings"
	"time"

	releasesession "github.com/infraboard/shipdeck/server/mdeploy/release_session"

	"github.com/google/uuid"
	"github.com/infraboard/mcube/v2/exception"
	"github.com/infraboard/mcube/v2/http/request"
	"github.com/infraboard/mcube/v2/ioc/config/validator"
)

type LinkTemplateRecord struct {
	Id                 string               `json:"id" gorm:"column:id;type:varchar(64);primaryKey" description:"资源 Id"`
	CreateAt           time.Time            `json:"create_at" gorm:"column:create_at" description:"创建时间"`
	UpdateAt           *time.Time           `json:"update_at,omitempty" gorm:"column:update_at"`
	Namespace          string               `json:"namespace" gorm:"column:namespace;type:varchar(100);index" description:"所属空间 code"`
	CreateBy           string               `json:"create_by" gorm:"column:create_by;type:varchar(60)" description:"创建人"`
	Name               string               `json:"name" gorm:"column:name;type:varchar(128)" description:"名称"`
	Description        string               `json:"description,omitempty" gorm:"column:description;type:varchar(512)" description:"描述"`
	DefaultSessionType string               `json:"default_session_type,omitempty" gorm:"column:default_session_type;type:varchar(32)"`
	Members            []LinkTemplateMember `json:"members" gorm:"column:members;serializer:json;type:json" description:"成员列表"`
	EntryPhase         string               `json:"entry_phase,omitempty" gorm:"column:entry_phase;type:varchar(32)"`
}

func (LinkTemplateRecord) TableName() string { return "mdeploy_release_program_link_templates" }

func (r *LinkTemplateRecord) ToLinkTemplate() LinkTemplate {
	if r == nil {
		return LinkTemplate{}
	}
	return LinkTemplate{
		ID:                 r.Id,
		Name:               r.Name,
		Description:        r.Description,
		DefaultSessionType: r.DefaultSessionType,
		Members:            append([]LinkTemplateMember(nil), r.Members...),
		EntryPhase:         r.EntryPhase,
	}
}

type CreateLinkTemplateRequest struct {
	Name               string               `json:"name" validate:"required" description:"名称"`
	Description        string               `json:"description,omitempty" description:"描述"`
	DefaultSessionType string               `json:"default_session_type,omitempty" description:"default session type"`
	Members            []LinkTemplateMember `json:"members" description:"成员列表"`
	EntryPhase         string               `json:"entry_phase,omitempty" description:"entry phase"`
	Namespace          string               `json:"-"`
	CreateBy           string               `json:"-"`
}

type UpdateLinkTemplateRequest struct {
	Name               string               `json:"name" validate:"required" description:"名称"`
	Description        string               `json:"description,omitempty" description:"描述"`
	DefaultSessionType string               `json:"default_session_type,omitempty" description:"default session type"`
	Members            []LinkTemplateMember `json:"members" description:"成员列表"`
	EntryPhase         string               `json:"entry_phase,omitempty" description:"entry phase"`
	Namespace          string               `json:"-"`
	Operator           string               `json:"-"`
}

type QueryLinkTemplateRequest struct {
	*request.PageRequest
	Namespace string `json:"namespace" form:"namespace" description:"所属空间 code"`
	Keywords  string `json:"keywords" form:"keywords" description:"关键词"`
}

type DescribeLinkTemplateRequest struct {
	LinkTemplateId string `json:"link_template_id" description:"link template Id"`
	Namespace      string `json:"namespace" description:"所属空间 code"`
}

type DeleteLinkTemplateRequest struct {
	LinkTemplateId string `json:"link_template_id" description:"link template Id"`
	Namespace      string `json:"namespace" description:"所属空间 code"`
}

func NewQueryLinkTemplateRequest() *QueryLinkTemplateRequest {
	return &QueryLinkTemplateRequest{PageRequest: request.NewDefaultPageRequest()}
}

func NewLinkTemplateRecord(namespace, createBy string, spec CreateLinkTemplateRequest) *LinkTemplateRecord {
	now := time.Now()
	return &LinkTemplateRecord{
		Id:                 uuid.NewString(),
		CreateAt:           now,
		Namespace:          strings.TrimSpace(namespace),
		CreateBy:           strings.TrimSpace(createBy),
		Name:               strings.TrimSpace(spec.Name),
		Description:        strings.TrimSpace(spec.Description),
		DefaultSessionType: strings.TrimSpace(spec.DefaultSessionType),
		Members:            append([]LinkTemplateMember(nil), spec.Members...),
		EntryPhase:         strings.TrimSpace(spec.EntryPhase),
	}
}

func (r *CreateLinkTemplateRequest) Normalize() {
	if r == nil {
		return
	}
	r.Namespace = strings.TrimSpace(r.Namespace)
	r.CreateBy = strings.TrimSpace(r.CreateBy)
	r.Name = strings.TrimSpace(r.Name)
	r.Description = strings.TrimSpace(r.Description)
	r.DefaultSessionType = strings.TrimSpace(r.DefaultSessionType)
	r.EntryPhase = strings.TrimSpace(r.EntryPhase)
	for i := range r.Members {
		r.Members[i].Phase = strings.TrimSpace(r.Members[i].Phase)
		r.Members[i].RoleLabel = strings.TrimSpace(r.Members[i].RoleLabel)
	}
}

func (r *UpdateLinkTemplateRequest) Normalize() {
	if r == nil {
		return
	}
	r.Namespace = strings.TrimSpace(r.Namespace)
	r.Operator = strings.TrimSpace(r.Operator)
	r.Name = strings.TrimSpace(r.Name)
	r.Description = strings.TrimSpace(r.Description)
	r.DefaultSessionType = strings.TrimSpace(r.DefaultSessionType)
	r.EntryPhase = strings.TrimSpace(r.EntryPhase)
	for i := range r.Members {
		r.Members[i].Phase = strings.TrimSpace(r.Members[i].Phase)
		r.Members[i].RoleLabel = strings.TrimSpace(r.Members[i].RoleLabel)
	}
}

func validateLinkTemplateSpec(name, sessionType string, members []LinkTemplateMember, entryPhase string) error {
	if strings.TrimSpace(name) == "" {
		return exception.NewBadRequest("name is required")
	}
	if len(members) < 2 {
		return exception.NewBadRequest("link template requires at least 2 member slots")
	}
	if sessionType != "" {
		switch releasesession.SESSION_TYPE(sessionType) {
		case releasesession.SESSION_CANARY, releasesession.SESSION_BLUE_GREEN:
		case releasesession.SESSION_GRAY:
			return exception.NewBadRequest("default_session_type 请选 canary 或 blue_green（灰度是发版单会话阶段，不是全链路正式方式）")
		default:
			return exception.NewBadRequest("default_session_type must be canary or blue_green")
		}
	}
	if entryPhase != "" {
		found := false
		for _, m := range members {
			if m.Phase == entryPhase {
				found = true
				break
			}
		}
		if !found {
			return exception.NewBadRequest("entry_phase must match a member phase")
		}
	}
	return nil
}

func (r *CreateLinkTemplateRequest) Validate() error {
	if err := validator.Validate(r); err != nil {
		return err
	}
	sessionType := r.DefaultSessionType
	if sessionType == "" {
		sessionType = string(releasesession.SESSION_CANARY)
	}
	return validateLinkTemplateSpec(r.Name, sessionType, r.Members, r.EntryPhase)
}

func (r *UpdateLinkTemplateRequest) Validate() error {
	if err := validator.Validate(r); err != nil {
		return err
	}
	sessionType := r.DefaultSessionType
	if sessionType == "" {
		sessionType = string(releasesession.SESSION_CANARY)
	}
	return validateLinkTemplateSpec(r.Name, sessionType, r.Members, r.EntryPhase)
}

func (r *DescribeLinkTemplateRequest) Validate() error {
	if strings.TrimSpace(r.LinkTemplateId) == "" {
		return exception.NewBadRequest("link_template_id is required")
	}
	return nil
}

func (r *DeleteLinkTemplateRequest) Validate() error {
	if strings.TrimSpace(r.LinkTemplateId) == "" {
		return exception.NewBadRequest("link_template_id is required")
	}
	return nil
}
