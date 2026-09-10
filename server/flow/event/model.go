package event

import (
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/infraboard/mcube/v2/tools/diff"
	"github.com/infraboard/mcube/v2/tools/pretty"
)

func NewEvent(spec EventSpec) *Event {
	return &Event{
		Id:        uuid.NewString(),
		CreatedAt: time.Now(),
		EventSpec: spec,
	}
}

type Event struct {
	Id        string    `json:"id" gorm:"column:id;type:varchar(100);primaryKey" description:"资源 Id"`
	CreatedAt time.Time `json:"created_at" gorm:"column:created_at;autoCreateTime;index" description:"created 时间"`
	EventSpec
}

func (e *Event) TableName() string {
	return "devops_pipeline_events"
}

func (e *Event) String() string {
	return pretty.ToJSON(e)
}

func NewEventSpec() *EventSpec {
	return &EventSpec{
		Time:            time.Now(),
		Level:           diff.LevelInfo,
		StoragePriority: StoragePriorityMedium,
		Label:           map[string]string{},
		Meta:            map[string]string{},
	}
}

type EventSpec struct {
	// Namespace 所属空间编码，用于多租户隔离查询。
	Namespace       string            `gorm:"column:namespace;type:varchar(100);index" json:"namespace,omitempty" description:"Namespace 所属空间编码，用于多租户隔离查询"`
	Source          string            `gorm:"column:source;type:varchar(100)" json:"source,omitempty" description:"事件来源/操作者"`
	Time            time.Time         `gorm:"column:time;type:datetime(3);index:idx_event_storage_time,priority:2;not null" json:"time" description:"事件时间"`
	Level           diff.DiffLevel    `gorm:"column:level;type:int2;index;not null;default:1" json:"level" description:"事件级别"`
	Type            string            `gorm:"column:type;type:varchar(100);index" json:"type,omitempty" description:"事件类型"`
	Reason          string            `gorm:"column:reason;type:varchar(200)" json:"reason,omitempty" description:"原因码"`
	Message         string            `gorm:"column:message;type:text" json:"message,omitempty" description:"事件摘要"`
	Detail          string            `gorm:"column:detail;type:text" json:"detail,omitempty" description:"详细内容"`
	IsDiff          bool              `gorm:"column:is_diff;type:bool;default:false" json:"is_diff,omitempty" description:"是否为字段变更 diff"`
	DiffFieldName   string            `gorm:"column:diff_field_name;type:varchar(100)" json:"diff_field_name,omitempty" description:"变更字段名"`
	Before          string            `gorm:"column:before;type:text" json:"before,omitempty" description:"变更前值"`
	After           string            `gorm:"column:after;type:text" json:"after,omitempty" description:"变更后值"`
	StoragePriority StoragePriority   `gorm:"column:storage_priority;type:int2;default:1;index:idx_event_storage_time,priority:1" json:"storage_priority,omitempty" description:"存储优先级"`
	ResourceKind    string            `gorm:"column:resource_kind;type:varchar(50);index" json:"resource_kind,omitempty" description:"资源类型"`
	ResourceName    string            `gorm:"column:resource;type:varchar(200)" json:"resource_name,omitempty" description:"资源名称"`
	Label           map[string]string `gorm:"column:label;type:json;serializer:json" json:"label,omitempty" description:"标签"`
	Meta            map[string]string `gorm:"column:meta;type:json;serializer:json" json:"meta,omitempty" description:"扩展元数据"`
}

func (s *EventSpec) SetNamespace(ns string) *EventSpec {
	s.Namespace = NormalizeNamespace(ns)
	return s
}

// NormalizeNamespace 空 Namespace 统一落为 default，便于按空间过滤操作记录。
func NormalizeNamespace(ns string) string {
	ns = strings.TrimSpace(ns)
	if ns == "" {
		return "default"
	}
	return ns
}

func (s *EventSpec) SetLevel(l diff.DiffLevel) *EventSpec {
	s.Level = l
	return s
}

func (s *EventSpec) SetOperator(operator string) *EventSpec {
	operator = strings.TrimSpace(operator)
	if operator == "" {
		return s
	}
	s.Source = operator
	return s.SetLabel(LabelOperator, operator).SetMeta(LabelOperator, operator)
}

// SetActorLabels 写入调用主体与凭证摘要（不落明文）。
func (s *EventSpec) SetActorLabels(actorKind, credentialKind, credentialID string) *EventSpec {
	if actorKind != "" {
		s.SetLabel(LabelActorKind, actorKind)
	}
	if credentialKind != "" {
		s.SetLabel(LabelCredentialKind, credentialKind)
	}
	if credentialID != "" {
		s.SetLabel(LabelCredentialID, credentialID)
		s.SetLabel(LabelTokenID, credentialID)
	}
	return s
}

func (s *EventSpec) SetType(t string) *EventSpec {
	s.Type = t
	return s
}

func (s *EventSpec) SetMessage(msg string) *EventSpec {
	s.Message = msg
	return s
}

func (s *EventSpec) SetDetail(detail string) *EventSpec {
	s.Detail = detail
	return s
}

func (s *EventSpec) SetReason(reason string) *EventSpec {
	s.Reason = reason
	return s
}

func (s *EventSpec) SetResourceKind(kind string) *EventSpec {
	s.ResourceKind = kind
	return s
}

func (s *EventSpec) SetResourceName(name string) *EventSpec {
	s.ResourceName = name
	return s
}

func (s *EventSpec) SetLabel(key, value string) *EventSpec {
	if s.Label == nil {
		s.Label = map[string]string{}
	}
	if key != "" && value != "" {
		s.Label[key] = value
	}
	return s
}

func (s *EventSpec) SetMeta(key, value string) *EventSpec {
	if s.Meta == nil {
		s.Meta = map[string]string{}
	}
	if key != "" && value != "" {
		s.Meta[key] = value
	}
	return s
}

func (s *EventSpec) SetDiffDetail(fieldName, before, after string) *EventSpec {
	s.IsDiff = true
	s.DiffFieldName = fieldName
	s.Before = before
	s.After = after
	return s
}

func (s *EventSpec) SetStoragePriority(p StoragePriority) *EventSpec {
	s.StoragePriority = p
	return s
}
