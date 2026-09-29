package sync

import (
	"fmt"
	"strconv"
)

type Result struct {
	FetchedDomains int
	SyncedResource int
	FailedResource int
	AppliedZones   int
	FailedZones    int
	FetchedRecords int
	MissingFilter  []string
	FirstError     string
	Mode           string
	WantApply      bool // SyncRecords=true 时要求至少 Apply 一个 Zone
}

func (r *Result) Status() string {
	if r == nil {
		return "failed"
	}
	if r.FailedResource > 0 || r.FailedZones > 0 {
		if r.SyncedResource == 0 && r.AppliedZones == 0 {
			return "failed"
		}
		return "partial"
	}
	// 精准同步且开启解析：一个 Zone 都没 Apply → failed
	if r.WantApply && r.Mode == "by_names" && r.AppliedZones == 0 {
		return "failed"
	}
	// 精准同步仅 Resource：Domain 与 Apply 均未落地 → failed
	if r.Mode == "by_names" && r.SyncedResource == 0 && r.AppliedZones == 0 {
		return "failed"
	}
	return "ok"
}

func (r *Result) ExitCode() int {
	if r == nil || r.Status() != "ok" {
		return 1
	}
	return 0
}

// OutputEnv 与 lighthouse 对齐的核心键 + 域名扩展键。
func (r *Result) OutputEnv(cfg *Config) map[string]string {
	return map[string]string{
		"status":           r.Status(),
		"sync_mode":        r.Mode,
		"fetched_count":    strconv.Itoa(r.FetchedDomains),
		"synced_count":     strconv.Itoa(r.SyncedResource),
		"failed_count":     strconv.Itoa(r.FailedResource + r.FailedZones),
		"missing_count":    strconv.Itoa(len(r.MissingFilter)),
		"applied_zones":    strconv.Itoa(r.AppliedZones),
		"failed_zones":     strconv.Itoa(r.FailedZones),
		"fetched_records":  strconv.Itoa(r.FetchedRecords),
		"fetched_domains":  strconv.Itoa(r.FetchedDomains),
		"synced_resources": strconv.Itoa(r.SyncedResource),
		"environment":      cfg.Environment,
		"environment_id":   cfg.EnvironmentID,
		"error":            r.FirstError,
	}
}

// Run 域名同步：已购域名 → Resource；DNSPod 按 apex Apply（含 Domain 列表未返回的精准名）。
func Run(cfg *Config, cli *PlatformClient) (*Result, error) {
	if cfg == nil {
		return nil, fmt.Errorf("config is required")
	}
	lg := cfg.Logger()
	if err := cfg.Validate(); err != nil {
		return nil, err
	}
	mode := "full"
	if len(cfg.DomainNames) > 0 {
		mode = "by_names"
	}
	lg.Banner("START domain sync")
	lg.Info("mode=%s environment=%s sync_records=%v dry_run=%v", mode, firstNonEmpty(cfg.Environment, cfg.EnvironmentID), cfg.SyncRecords, cfg.DryRun)

	lg.Step("resolve-env", "code=%s", firstNonEmpty(cfg.Environment, "(id)"))
	if err := cfg.ResolveEnvironmentID(); err != nil {
		return nil, err
	}
	lg.OK("resolve-env", "id=%s", cfg.EnvironmentID)

	if !cfg.DryRun && cli == nil {
		return nil, fmt.Errorf("platform client is required when dry_run=false")
	}

	lg.Step("fetch-domains", "filter=%d", len(cfg.DomainNames))
	domains, err := ListDomains(cfg, cfg.DomainNames)
	if err != nil {
		return nil, err
	}
	lg.OK("fetch-domains", "count=%d", len(domains))

	result := &Result{FetchedDomains: len(domains), Mode: mode, WantApply: cfg.SyncRecords}
	seen := map[string]struct{}{}
	domainIDByApex := map[string]string{}
	for _, d := range domains {
		seen[d.DomainName] = struct{}{}
		domainIDByApex[d.DomainName] = d.DomainID
		body := MapDomain(cfg, d)
		if cfg.DryRun {
			lg.Debug("dry_run resource upsert name=%s external_id=%s", body.Name, body.ExternalID)
			result.SyncedResource++
			continue
		}
		if err := cli.UpsertResource(body); err != nil {
			lg.Error("upsert resource %s: %v", d.DomainName, err)
			result.FailedResource++
			if result.FirstError == "" {
				result.FirstError = err.Error()
			}
			continue
		}
		result.SyncedResource++
	}

	for _, want := range cfg.DomainNames {
		if _, ok := seen[want]; !ok {
			result.MissingFilter = append(result.MissingFilter, want)
		}
	}

	if cfg.SyncRecords {
		// 解析 Apply：已购列表命中的 + 精准请求但 Domain 产品未返回的 apex（DNSPod-only）
		apexes := make([]string, 0, len(domains)+len(result.MissingFilter))
		for _, d := range domains {
			apexes = append(apexes, d.DomainName)
		}
		apexes = append(apexes, result.MissingFilter...)
		for _, apex := range apexes {
			lg.Step("fetch-records", "apex=%s", apex)
			recs, err := ListRecords(cfg, apex)
			if err != nil {
				lg.Error("list records %s: %v", apex, err)
				result.FailedZones++
				if result.FirstError == "" {
					result.FirstError = err.Error()
				}
				continue
			}
			result.FetchedRecords += len(recs)
			lg.OK("fetch-records", "apex=%s count=%d", apex, len(recs))
			apply := MapRecords(cfg, apex, domainIDByApex[apex], recs)
			if cfg.DryRun {
				result.AppliedZones++
				continue
			}
			if err := cli.ApplyZone(apply); err != nil {
				lg.Error("apply zone %s: %v", apex, err)
				result.FailedZones++
				if result.FirstError == "" {
					result.FirstError = err.Error()
				}
				continue
			}
			result.AppliedZones++
		}
	}

	if result.Mode == "by_names" && len(cfg.DomainNames) > 0 && result.AppliedZones == 0 && cfg.SyncRecords {
		if result.FirstError == "" {
			result.FirstError = "no zone applied for requested domain_names"
		}
	}

	lg.Info("done status=%s resources=%d/%d zones_applied=%d failed_zones=%d",
		result.Status(), result.SyncedResource, result.FetchedDomains, result.AppliedZones, result.FailedZones)
	return result, nil
}
