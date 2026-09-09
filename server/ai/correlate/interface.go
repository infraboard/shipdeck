package correlate

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/infraboard/mcube/v2/ioc"
)

// APP_NAME IoC 名（告警→变更；P2）。
const APP_NAME = "ai_correlate"

// DefaultWindowBefore 告警时刻前默认回看窗口（设计 A1）。
const DefaultWindowBefore = 2 * time.Hour

// MaxWindow 时间窗上限。
const MaxWindow = 24 * time.Hour

func GetService() Service {
	return ioc.Controller().Get(APP_NAME).(Service)
}

func TryService() Service {
	defer func() { _ = recover() }()
	v := ioc.Controller().Get(APP_NAME)
	if v == nil {
		return nil
	}
	s, _ := v.(Service)
	return s
}

// Request 告警指纹（设计 §9.1）。
type Request struct {
	Namespace         string    `json:"namespace"`
	ServiceID         string    `json:"service_id"`
	EnvironmentID     string    `json:"environment_id"`
	WindowStart       time.Time `json:"window_start"`
	WindowEnd         time.Time `json:"window_end"`
	ExternalAlertID   string    `json:"external_alert_id,omitempty"`
	ExternalTicketURL string    `json:"external_ticket_url,omitempty"`
}

func (r *Request) Normalize() {
	if r == nil {
		return
	}
	r.Namespace = strings.TrimSpace(r.Namespace)
	r.ServiceID = strings.TrimSpace(r.ServiceID)
	r.EnvironmentID = strings.TrimSpace(r.EnvironmentID)
	r.ExternalAlertID = strings.TrimSpace(r.ExternalAlertID)
	r.ExternalTicketURL = strings.TrimSpace(r.ExternalTicketURL)
}

// ApplyWindowDefaults A1：缺省窗 = WindowEnd（或 now）前 2h；跨度封顶 24h。
func (r *Request) ApplyWindowDefaults() {
	if r == nil {
		return
	}
	end := r.WindowEnd
	if end.IsZero() {
		end = time.Now()
		r.WindowEnd = end
	}
	if r.WindowStart.IsZero() {
		r.WindowStart = end.Add(-DefaultWindowBefore)
	}
	if r.WindowEnd.Before(r.WindowStart) {
		r.WindowStart, r.WindowEnd = r.WindowEnd, r.WindowStart
	}
	if r.WindowEnd.Sub(r.WindowStart) > MaxWindow {
		r.WindowStart = r.WindowEnd.Add(-MaxWindow)
	}
}

func (r *Request) Validate() error {
	if r == nil {
		return fmt.Errorf("correlate request is required")
	}
	r.Normalize()
	r.ApplyWindowDefaults()
	if r.ServiceID == "" && r.EnvironmentID == "" {
		return fmt.Errorf("service_id or environment_id is required")
	}
	return nil
}

// Candidate 时间窗内疑似变更。
type Candidate struct {
	Kind      string    `json:"kind" description:"release_session|deploy|traffic_op"`
	ID        string    `json:"id"`
	Label     string    `json:"label,omitempty"`
	Status    string    `json:"status,omitempty"`
	UIPath    string    `json:"ui_path,omitempty"`
	Digest    string    `json:"digest,omitempty"`
	GitSHA    string    `json:"git_sha,omitempty"`
	GitRef    string    `json:"git_ref,omitempty"`
	Repository string   `json:"repository,omitempty"`
	ArtifactID string   `json:"artifact_id,omitempty"`
	CreateAt  time.Time `json:"create_at,omitempty"`
	ServiceID string    `json:"service_id,omitempty"`
	EnvironmentID string `json:"environment_id,omitempty"`
}

// Result 关联结果（不拉外部遥测）。
type Result struct {
	WindowStart time.Time   `json:"window_start"`
	WindowEnd   time.Time   `json:"window_end"`
	Candidates  []Candidate `json:"candidates"`
	Notes       []string    `json:"notes,omitempty"`
}

// Service 告警 → 变更关联。
type Service interface {
	Correlate(ctx context.Context, in *Request) (*Result, error)
}
