package sync

import (
	"strings"
	"time"
)

// UpsertBody 对齐 resource.UpsertResourceRequest。
type UpsertBody struct {
	ExternalID    string            `json:"external_id"`
	EnvironmentID string            `json:"environment_id"`
	Source        string            `json:"source"`
	SyncBy        string            `json:"sync_by,omitempty"`
	CredentialID  string            `json:"credential_id,omitempty"`
	Vendor        string            `json:"vendor"`
	Type          string            `json:"type"`
	Category      string            `json:"category"`
	Region        string            `json:"region,omitempty"`
	Name          string            `json:"name,omitempty"`
	Description   string            `json:"description,omitempty"`
	CreatedAt     *time.Time        `json:"created_at,omitempty"`
	ExpireAt      *time.Time        `json:"expire_at,omitempty"`
	RenewFlag     string            `json:"renew_flag,omitempty"`
	Labels        map[string]string `json:"labels,omitempty"`
	Attrs         map[string]string `json:"attrs,omitempty"`
	Phase         string            `json:"phase,omitempty"`
	Message       string            `json:"message,omitempty"`
}

// ApplyBody 对齐 domain.ApplyZoneSyncRequest。
type ApplyBody struct {
	Apex             string           `json:"apex"`
	FacilityRef      string           `json:"facility_ref,omitempty"`
	Provider         string           `json:"provider,omitempty"`
	ExternalDomainId string           `json:"external_domain_id,omitempty"`
	Records          []ApplyRecordDTO `json:"records"`
	SyncBy           string           `json:"sync_by,omitempty"`
}

type ApplyRecordDTO struct {
	ExternalId string `json:"external_id"`
	Name       string `json:"name"`
	Type       string `json:"type"`
	Value      string `json:"value"`
	TTL        int    `json:"ttl,omitempty"`
	Line       string `json:"line,omitempty"`
	Enabled    bool   `json:"enabled"`
}

func MapDomain(cfg *Config, d CloudDomain) *UpsertBody {
	ext := strings.TrimSpace(d.DomainID)
	if ext == "" {
		ext = d.DomainName
	}
	labels := map[string]string{}
	if cfg.SyncJob != "" {
		labels["sync.job"] = cfg.SyncJob
	}
	if cfg.SyncTaskID != "" {
		labels["sync.task_id"] = cfg.SyncTaskID
	}
	attrs := map[string]string{
		"buy_status": d.BuyStatus,
		"tld":        d.Tld,
	}
	phase := "running"
	msg := "ok"
	if !strings.EqualFold(d.BuyStatus, "ok") {
		phase = "unknown"
		msg = "buy_status=" + d.BuyStatus
	}
	renew := "unknown"
	switch d.AutoRenew {
	case 1:
		renew = "auto"
	case 0:
		renew = "manual"
	}
	body := &UpsertBody{
		ExternalID:    ext,
		EnvironmentID: cfg.EnvironmentID,
		Source:        "sync",
		SyncBy:        firstNonEmpty(cfg.SyncBy, "tencent_domain_sync"),
		CredentialID:  cfg.CredentialID,
		Vendor:        "tencent",
		Type:          "domain",
		Category:      "tencent_domain",
		Region:        cfg.Region,
		Name:          d.DomainName,
		Description:   "tencent registered domain",
		RenewFlag:     renew,
		Labels:        labels,
		Attrs:         attrs,
		Phase:         phase,
		Message:       msg,
	}
	if t, err := time.Parse("2006-01-02", d.CreateDate); err == nil {
		body.CreatedAt = &t
	}
	if t, err := time.Parse("2006-01-02", d.ExpireDate); err == nil {
		body.ExpireAt = &t
	}
	return body
}

func MapRecords(cfg *Config, apex string, domainID string, records []CloudRecord) *ApplyBody {
	items := make([]ApplyRecordDTO, 0, len(records))
	for _, r := range records {
		items = append(items, ApplyRecordDTO{
			ExternalId: r.RecordID,
			Name:       r.Name,
			Type:       r.Type,
			Value:      r.Value,
			TTL:        int(r.TTL),
			Line:       r.Line,
			Enabled:    strings.EqualFold(r.Status, "ENABLE"),
		})
	}
	return &ApplyBody{
		Apex:             apex,
		FacilityRef:      cfg.FacilityRef,
		Provider:         "tencent",
		ExternalDomainId: domainID,
		Records:          items,
		SyncBy:           firstNonEmpty(cfg.SyncBy, "tencent_domain_sync"),
	}
}
