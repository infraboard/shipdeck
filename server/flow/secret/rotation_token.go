package secret

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
)

// 平台注入 / Job 契约参数名
const (
	ParamRotationToken       = "rotation_token"
	ParamSecretID            = "secret_id"
	ParamSecretName          = "secret_name"
	ParamRotationAPIBase     = "rotation_api_base"
	ParamTaskID              = "task_id"
	ParamNamespace           = "namespace"
	ParamRotationStep        = "ROTATION_STEP"
	ParamRotationAttemptID   = "rotation_attempt_id"
	ParamDeleteOldCredential = "delete_old_credential"
	ParamSecretKind          = "secret_kind"
	ParamSecurityLevel       = "security_level"
	ParamRotationExpiresAt   = "rotation_expires_at"

	ExtSupportsDeleteOld = "rotation_supports_delete_old_credential"

	HeaderRotationToken = "X-Rotation-Token"

	ScopeRotateWrite = "rotate_write"
	ScopeRotateMeta  = "rotate_meta"

	RotationStepAll = "all"

	DefaultRotationTokenTTLSeconds = 1800
	MinRotationTokenTTLSeconds     = 60
)

// 最近一轮轮转状态（可观测）
const (
	RotationStatusSucceeded  = "succeeded"
	RotationStatusFailed     = "failed"
	RotationStatusIncomplete = "incomplete"
)

// ErrRotationIncomplete Task 成功但 token 未消费（空转）。
var ErrRotationIncomplete = errors.New("rotation incomplete: token not consumed")

// RotationToken 一次性轮转凭证（独立表）。
type RotationToken struct {
	Id                   string     `json:"id" gorm:"column:id;primaryKey;type:varchar(64)" description:"资源 Id"`
	TokenHash            string     `json:"-" gorm:"column:token_hash;type:varchar(128);uniqueIndex;not null"`
	SecretId             string     `json:"secret_id" gorm:"column:secret_id;type:varchar(64);index;not null" description:"secret Id"`
	Namespace            string     `json:"namespace" gorm:"column:namespace;type:varchar(100);index;not null" description:"所属空间 code"`
	TaskId               string     `json:"task_id,omitempty" gorm:"column:task_id;type:varchar(64);index" description:"任务 Id"`
	ScheduleId           string     `json:"schedule_id,omitempty" gorm:"column:schedule_id;type:varchar(64);index"`
	CronRecordId         string     `json:"cron_record_id,omitempty" gorm:"column:cron_record_id;type:varchar(64);index"`
	Scopes               string     `json:"scopes" gorm:"column:scopes;type:varchar(128)" description:"范围枚举"`
	DeleteOldCredential  bool       `json:"delete_old_credential" gorm:"column:delete_old_credential;type:bool;default:false"`
	ExpiresAt            time.Time  `json:"expires_at" gorm:"column:expires_at;index;not null" description:"expires 时间"`
	ConsumedAt           *time.Time `json:"consumed_at,omitempty" gorm:"column:consumed_at"`
	RevokedAt            *time.Time `json:"revoked_at,omitempty" gorm:"column:revoked_at"`
	ConsumedVersion      int        `json:"consumed_version,omitempty" gorm:"column:consumed_version"`
	CreateAt             time.Time  `json:"create_at" gorm:"column:create_at" description:"创建时间"`
}

func (RotationToken) TableName() string { return "mflow_secret_rotation_tokens" }

func (t *RotationToken) IsActive(now time.Time) bool {
	if t == nil {
		return false
	}
	if t.ConsumedAt != nil || t.RevokedAt != nil {
		return false
	}
	return now.Before(t.ExpiresAt) || now.Equal(t.ExpiresAt)
}

func HashRotationToken(plain string) string {
	sum := sha256.Sum256([]byte(strings.TrimSpace(plain)))
	return hex.EncodeToString(sum[:])
}

func NewRotationTokenPlain() (plain string, err error) {
	buf := make([]byte, 32)
	if _, err = rand.Read(buf); err != nil {
		return "", err
	}
	return hex.EncodeToString(buf), nil
}

func NewRotationTokenRecord(secretID, ns string, ttl time.Duration, deleteOld bool) (*RotationToken, string, error) {
	plain, err := NewRotationTokenPlain()
	if err != nil {
		return nil, "", err
	}
	if ttl < time.Duration(MinRotationTokenTTLSeconds)*time.Second {
		ttl = time.Duration(MinRotationTokenTTLSeconds) * time.Second
	}
	now := time.Now().UTC()
	tok := &RotationToken{
		Id:                  uuid.New().String(),
		TokenHash:           HashRotationToken(plain),
		SecretId:            strings.TrimSpace(secretID),
		Namespace:           strings.TrimSpace(ns),
		Scopes:              strings.Join([]string{ScopeRotateWrite, ScopeRotateMeta}, ","),
		DeleteOldCredential: deleteOld,
		ExpiresAt:           now.Add(ttl),
		CreateAt:            now,
	}
	if tok.SecretId == "" || tok.Namespace == "" {
		return nil, "", fmt.Errorf("secret_id and namespace required")
	}
	return tok, plain, nil
}

// JobSupportsDeleteOldCredential Job 是否声明支持删旧。
func JobSupportsDeleteOldCredential(extension map[string]string, inputParamNames []string) bool {
	if extension != nil {
		v := strings.ToLower(strings.TrimSpace(extension[ExtSupportsDeleteOld]))
		if v == "true" || v == "1" || v == "yes" {
			return true
		}
		if v == "false" || v == "0" || v == "no" {
			return false
		}
	}
	for _, n := range inputParamNames {
		if strings.TrimSpace(n) == ParamDeleteOldCredential {
			return true
		}
	}
	return false
}

func ResolveRotationTokenTTL(timeoutSecond int64) time.Duration {
	sec := timeoutSecond
	if sec <= 0 {
		sec = DefaultRotationTokenTTLSeconds
	}
	if sec < MinRotationTokenTTLSeconds {
		sec = MinRotationTokenTTLSeconds
	}
	if sec > DefaultRotationTokenTTLSeconds*2 {
		// 上限：避免超长悬挂
		sec = DefaultRotationTokenTTLSeconds * 2
	}
	return time.Duration(sec) * time.Second
}

// RedactRotationSecrets 脱敏 Task.message / 日志中的轮转敏感片段。
func RedactRotationSecrets(msg string) string {
	if msg == "" {
		return msg
	}
	out := msg
	patterns := []struct {
		prefix string
	}{
		{"rotation_token="},
		{"rotation_token:"},
		{"X-Rotation-Token:"},
		{"secret_value="},
		{"secret_value:"},
		{"Bearer "},
	}
	for _, p := range patterns {
		out = redactAfterPrefix(out, p.prefix)
	}
	return out
}

func redactAfterPrefix(s, prefix string) string {
	lower := strings.ToLower(s)
	pl := strings.ToLower(prefix)
	var b strings.Builder
	start := 0
	for {
		idx := strings.Index(lower[start:], pl)
		if idx < 0 {
			b.WriteString(s[start:])
			break
		}
		idx += start
		b.WriteString(s[start:idx])
		b.WriteString(prefix)
		b.WriteString("***")
		// 跳过原值直到空白或引号结束
		i := idx + len(prefix)
		for i < len(s) {
			c := s[i]
			if c == ' ' || c == '\t' || c == '\n' || c == '\r' || c == '"' || c == '\'' {
				break
			}
			i++
		}
		start = i
	}
	return b.String()
}
