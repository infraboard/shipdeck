package executionapproval

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"time"

	"github.com/infraboard/shipdeck/server/common"
)

const (
	StatusPending   = "pending"
	StatusApproved  = "approved"
	StatusRejected  = "rejected"
	StatusConsumed  = "consumed"
	StatusExpired   = "expired"
	StatusAbandoned = "abandoned" // 发起人批准后放弃，未执行

	DefaultTTLSec         = int64(3600)
	DefaultApprovedTTLSec = int64(900) // 批准后短票有效期
)

// PendingExecution 一次 API 调用的执行审批单。
type PendingExecution struct {
	common.ResourceMeta
	Namespace      string     `json:"namespace" gorm:"column:namespace;type:varchar(128);index"`
	Status         string     `json:"status" gorm:"column:status;type:varchar(32);index"`
	Method         string     `json:"method" gorm:"column:method;type:varchar(16)"`
	Path           string     `json:"path" gorm:"column:path;type:varchar(512);index"`
	Query          string     `json:"query,omitempty" gorm:"column:query;type:text"`
	Body           []byte     `json:"-" gorm:"column:body;type:longblob"` // 不在列表回显
	BodyDigest     string     `json:"body_digest" gorm:"column:body_digest;type:varchar(64);index"`
	BodyPreview    string     `json:"body_preview,omitempty" gorm:"column:body_preview;type:varchar(512)"`
	Perm           string     `json:"perm,omitempty" gorm:"column:perm;type:varchar(128)"`
	ActorKind      string     `json:"actor_kind" gorm:"column:actor_kind;type:varchar(32)"`
	ActorID        string     `json:"actor_id" gorm:"column:actor_id;type:varchar(64)"`
	ActorName      string     `json:"actor_name" gorm:"column:actor_name;type:varchar(200)"`
	CredentialKind string     `json:"credential_kind" gorm:"column:credential_kind;type:varchar(32)"`
	CredentialID   string     `json:"credential_id" gorm:"column:credential_id;type:varchar(64);index"`
	ExpireAt       time.Time  `json:"expire_at" gorm:"column:expire_at;index"`
	Ticket         string     `json:"ticket,omitempty" gorm:"column:ticket;type:varchar(64);index"`
	DecidedBy      string     `json:"decided_by,omitempty" gorm:"column:decided_by;type:varchar(200)"`
	DecidedAt      *time.Time `json:"decided_at,omitempty" gorm:"column:decided_at"`
	Comment        string     `json:"comment,omitempty" gorm:"column:comment;type:text"`
	NotifyChannel  string     `json:"notify_channel,omitempty" gorm:"column:notify_channel;type:varchar(32)"`
	ExternalID     string     `json:"external_id,omitempty" gorm:"column:external_id;type:varchar(128);index"`
	// OriginPath 发起页相对路径（含 query），审批列表用来链回现场。只接受站内路径。
	OriginPath string `json:"origin_path,omitempty" gorm:"column:origin_path;type:varchar(512)"`
	DeepLink   string `json:"deep_link,omitempty" gorm:"-"`
	DeepLinks  any    `json:"deep_links,omitempty" gorm:"-"` // []*channel.Link；避免循环依赖用 any
}

func (p *PendingExecution) TableName() string { return "pending_executions" }

func NewPendingExecution() *PendingExecution {
	return &PendingExecution{
		ResourceMeta: *common.NewResourceMeta(),
		Status:       StatusPending,
	}
}

func RandomTicket() (string, error) {
	b := make([]byte, 24)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}

func HashBody(body []byte) string {
	sum := sha256.Sum256(body)
	return hex.EncodeToString(sum[:])
}

// PublicView 列表/详情对外视图（不含完整 body 与 ticket）。票只在批准响应和发起人 claim 里出现。
func (p *PendingExecution) PublicView() *PendingExecution {
	if p == nil {
		return nil
	}
	out := *p
	out.Body = nil
	out.Ticket = "" // 防列表泄露；Approve 调用方自行回写 ticket
	return &out
}

// PublicViewWithTicket 仅批准接口使用。
func (p *PendingExecution) PublicViewWithTicket() *PendingExecution {
	if p == nil {
		return nil
	}
	out := *p
	out.Body = nil
	return &out
}
