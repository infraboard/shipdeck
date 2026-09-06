package usage

import (
	"encoding/json"
	"net"
	"net/http"
	"strconv"
	"strings"
	"time"
)

const (
	AppName = "credential_usage"

	RedisPrefix = "mcenter:cred_usage:"
	RedisDirty  = RedisPrefix + "dirty"
	RecentCap   = 20
	FlushBatch  = 500
	ChanBuf     = 4096

	// StaleAfter 对齐 AWS Access Key 闲置卫生常见阈值。
	StaleAfter = 90 * 24 * time.Hour

	UsageStatusNeverUsed = "never_used"
	UsageStatusActive    = "active"
	UsageStatusStale     = "stale"

	FieldReq        = "req"
	FieldOK         = "ok"
	FieldErr        = "err"
	FieldDeny       = "deny"
	FieldLastAt     = "last_at"
	FieldFirstAt    = "first_at"
	FieldLastIP     = "last_ip"
	FieldLastMethod = "last_method"
	FieldLastPath   = "last_path"
	FieldLastUA     = "last_ua"
)

func HashKey(tokenID uint64) string {
	return RedisPrefix + "h:" + strconv.FormatUint(tokenID, 10)
}

func RecentKey(tokenID uint64) string {
	return RedisPrefix + "r:" + strconv.FormatUint(tokenID, 10)
}

// Event 一次用量观测（不含 Authorization / body）。
type Event struct {
	TokenID   uint64
	Namespace string
	Kind      string
	Denied    bool
	Status    int
	Method    string
	Path      string
	IP        string
	UserAgent string
	At        time.Time
}

// RecentCall 近 N 条摘要。
type RecentCall struct {
	Time   string `json:"time"`
	IP     string `json:"ip"`
	Method string `json:"method"`
	Path   string `json:"path"`
	Status int    `json:"status"`
	Denied bool   `json:"denied,omitempty"`
}

func (c RecentCall) MarshalJSONLine() string {
	b, err := json.Marshal(c)
	if err != nil {
		return "{}"
	}
	return string(b)
}

func ParseRecentLine(s string) (RecentCall, error) {
	var c RecentCall
	err := json.Unmarshal([]byte(s), &c)
	return c, err
}

// UsageView API 响应。
type UsageView struct {
	TokenID        uint64       `json:"token_id"`
	Namespace      string       `json:"namespace,omitempty"`
	Kind           string       `json:"kind,omitempty"`
	RequestCount   int64        `json:"request_count"`
	SuccessCount   int64        `json:"success_count"`
	ErrorCount     int64        `json:"error_count"`
	DenyCount      int64        `json:"deny_count"`
	FirstUsedAt    string       `json:"first_used_at,omitempty"`
	LastUsedAt     string       `json:"last_used_at,omitempty"`
	LastUsedIP     string       `json:"last_used_ip,omitempty"`
	LastUsedMethod string       `json:"last_used_method,omitempty"`
	LastUsedPath   string       `json:"last_used_path,omitempty"`
	LastUserAgent  string       `json:"last_user_agent,omitempty"`
	UsageStatus    string       `json:"usage_status,omitempty"` // never_used|active|stale
	Recent         []RecentCall `json:"recent,omitempty"`
	Source         string       `json:"source,omitempty"`
	SyncedAt       string       `json:"synced_at,omitempty"`
}

// TokenUsageStats 冷存储。
type TokenUsageStats struct {
	TokenID        uint64     `json:"token_id" gorm:"column:token_id;primaryKey"`
	Namespace      string     `json:"namespace" gorm:"column:namespace;type:varchar(100);index"`
	Kind           string     `json:"kind" gorm:"column:kind;type:varchar(32);index"`
	RequestCount   int64      `json:"request_count" gorm:"column:request_count;type:bigint;default:0"`
	SuccessCount   int64      `json:"success_count" gorm:"column:success_count;type:bigint;default:0"`
	ErrorCount     int64      `json:"error_count" gorm:"column:error_count;type:bigint;default:0"`
	DenyCount      int64      `json:"deny_count" gorm:"column:deny_count;type:bigint;default:0"`
	FirstUsedAt    *time.Time `json:"first_used_at,omitempty" gorm:"column:first_used_at;index"`
	LastUsedAt     *time.Time `json:"last_used_at,omitempty" gorm:"column:last_used_at;index"`
	LastUsedIP     string     `json:"last_used_ip,omitempty" gorm:"column:last_used_ip;type:varchar(64)"`
	LastUsedMethod string     `json:"last_used_method,omitempty" gorm:"column:last_used_method;type:varchar(16)"`
	LastUsedPath   string     `json:"last_used_path,omitempty" gorm:"column:last_used_path;type:varchar(256)"`
	LastUserAgent  string     `json:"last_user_agent,omitempty" gorm:"column:last_user_agent;type:varchar(128)"`
	RecentJSON     string     `json:"-" gorm:"column:recent_json;type:json"`
	SyncedAt       time.Time  `json:"synced_at" gorm:"column:synced_at"`
}

func (TokenUsageStats) TableName() string { return "token_usage_stats" }

// ClientIP 解析客户端 IP。
func ClientIP(r *http.Request) string {
	if r == nil {
		return ""
	}
	if xff := strings.TrimSpace(r.Header.Get("X-Forwarded-For")); xff != "" {
		parts := strings.Split(xff, ",")
		if ip := strings.TrimSpace(parts[0]); ip != "" {
			return truncate(ip, 64)
		}
	}
	if xri := strings.TrimSpace(r.Header.Get("X-Real-IP")); xri != "" {
		return truncate(xri, 64)
	}
	host, _, err := net.SplitHostPort(strings.TrimSpace(r.RemoteAddr))
	if err == nil && host != "" {
		return truncate(host, 64)
	}
	return truncate(r.RemoteAddr, 64)
}

func TruncateUA(ua string) string { return truncate(ua, 128) }

func truncate(s string, n int) string {
	s = strings.TrimSpace(s)
	if n <= 0 || len(s) <= n {
		return s
	}
	return s[:n]
}

func FormatTime(t time.Time) string {
	if t.IsZero() {
		return ""
	}
	return t.UTC().Format(time.RFC3339)
}

// ParseTimeRFC3339 解析用量时间字段。
func ParseTimeRFC3339(s string) (time.Time, bool) {
	s = strings.TrimSpace(s)
	if s == "" {
		return time.Time{}, false
	}
	t, err := time.Parse(time.RFC3339, s)
	if err != nil {
		return time.Time{}, false
	}
	return t, true
}

// ClassifyUsageStatus 从未使用 / 活跃 / 闲置（90 天未用）。
func ClassifyUsageStatus(lastUsed *time.Time, now time.Time) string {
	if lastUsed == nil || lastUsed.IsZero() {
		return UsageStatusNeverUsed
	}
	if now.Sub(lastUsed.UTC()) >= StaleAfter {
		return UsageStatusStale
	}
	return UsageStatusActive
}

// EarlierTime 取较早非空时间。
func EarlierTime(a, b string) string {
	ta, oka := ParseTimeRFC3339(a)
	tb, okb := ParseTimeRFC3339(b)
	if !oka {
		return b
	}
	if !okb {
		return a
	}
	if ta.Before(tb) {
		return FormatTime(ta)
	}
	return FormatTime(tb)
}
