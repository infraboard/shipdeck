package sync

import (
	"fmt"
	"strings"
)

// Upserter 写入平台资源的回调（Docker 用 HTTP；服务端用 resource.UpsertResource）。
// 把插件当成「远程/本地函数」时，只替换 Upserter，云侧逻辑不变。
type Upserter func(body *UpsertBody) error

// Result 一次 Run 的统计结果。
type Result struct {
	Synced       int
	Failed       int
	Fetched      int
	Deleted      int
	MissingIDs   []string
	RequestedIDs []string
	FirstError   string
	Mode         string // full | by_ids
}

// Status 汇总状态：ok / partial / failed。
func (r *Result) Status() string {
	if r == nil {
		return "failed"
	}
	if r.Failed > 0 && r.Synced == 0 {
		return "failed"
	}
	if r.Failed > 0 {
		return "partial"
	}
	return "ok"
}

// ExitCode 供 Docker Job 退出码使用。
func (r *Result) ExitCode() int {
	if r == nil || r.Status() != "ok" {
		return 1
	}
	return 0
}

// Run 执行轻量同步核心逻辑（全量或 instance_ids 精准同步）。
// upsert 为 nil 且非 DryRun 时返回错误；DryRun 时不调用 upsert。
func Run(cfg *Config, upsert Upserter) (*Result, error) {
	if cfg == nil {
		return nil, fmt.Errorf("config is required")
	}
	lg := cfg.Logger()
	if err := cfg.Validate(); err != nil {
		return nil, err
	}

	mode := "full"
	if len(cfg.InstanceIDs) > 0 {
		mode = "by_ids"
	}

	lg.Banner("START lighthouse sync")
	lg.Info("mode=%s region=%s environment=%s dry_run=%v debug=%v",
		mode, cfg.Region, firstNonEmpty(cfg.Environment, cfg.EnvironmentID), cfg.DryRun, cfg.Debug)
	lg.Debug("server_url=%s api_token=%s secret_id=%s instance_ids=%d sync_by=%s",
		cfg.ServerURL, MaskToken(cfg.APIToken), MaskToken(cfg.SecretID), len(cfg.InstanceIDs), cfg.SyncBy)

	lg.Step("resolve-env", "code=%s", firstNonEmpty(cfg.Environment, "(id)"))
	if err := cfg.ResolveEnvironmentID(); err != nil {
		lg.Error("resolve environment failed: %v", err)
		return nil, err
	}
	lg.OK("resolve-env", "environment=%s id=%s", cfg.Environment, cfg.EnvironmentID)

	if !cfg.DryRun && upsert == nil {
		return nil, fmt.Errorf("upserter is required when dry_run=false")
	}

	lg.Step("fetch-cloud", "region=%s mode=%s", cfg.Region, mode)
	listed, err := ListInstances(cfg)
	if err != nil {
		lg.Error("fetch cloud failed: %v", err)
		return nil, err
	}
	lg.OK("fetch-cloud", "fetched=%d missing=%d", len(listed.Instances), len(listed.MissingIDs))
	if cfg.Debug {
		for i, ins := range listed.Instances {
			if ins == nil || ins.InstanceId == nil {
				continue
			}
			name := ""
			if ins.InstanceName != nil {
				name = *ins.InstanceName
			}
			state := ""
			if ins.InstanceState != nil {
				state = *ins.InstanceState
			}
			lg.Debug("cloud[%d] id=%s name=%s state=%s", i, *ins.InstanceId, name, state)
		}
		for _, id := range listed.MissingIDs {
			lg.Debug("missing id=%s (will mark deleted)", id)
		}
	}

	out := &Result{
		Fetched:      len(listed.Instances),
		MissingIDs:   append([]string{}, listed.MissingIDs...),
		RequestedIDs: append([]string{}, cfg.InstanceIDs...),
		Mode:         mode,
	}

	upsertOne := func(body *UpsertBody, asDeleted bool) {
		if body == nil {
			out.Failed++
			lg.Warn("skip nil upsert body")
			return
		}
		if cfg.DryRun {
			if asDeleted {
				lg.Info("dry-run mark-deleted external_id=%s", body.ExternalID)
				out.Deleted++
			} else {
				lg.Info("dry-run upsert external_id=%s name=%s phase=%s", body.ExternalID, body.Name, body.Phase)
			}
			out.Synced++
			return
		}
		lg.Step("upsert", "external_id=%s name=%s phase=%s deleted=%v",
			body.ExternalID, body.Name, body.Phase, asDeleted)
		lg.Debug("upsert body vendor=%s type=%s category=%s region=%s zone=%s env_id=%s addrs=%d labels=%d",
			body.Vendor, body.Type, body.Category, body.Region, body.Zone, body.EnvironmentID,
			len(body.Addresses), len(body.Labels))
		if err := upsert(body); err != nil {
			out.Failed++
			lg.Error("upsert failed external_id=%s: %v", body.ExternalID, err)
			if out.FirstError == "" {
				out.FirstError = err.Error()
			}
			return
		}
		out.Synced++
		if asDeleted {
			out.Deleted++
			lg.OK("upsert", "marked deleted external_id=%s", body.ExternalID)
			return
		}
		lg.OK("upsert", "external_id=%s name=%s phase=%s", body.ExternalID, body.Name, body.Phase)
	}

	for _, ins := range listed.Instances {
		upsertOne(MapInstance(ins, cfg), false)
	}
	for _, id := range listed.MissingIDs {
		upsertOne(MapDeletedInstance(id, cfg), true)
	}

	lg.Banner(fmt.Sprintf("DONE status=%s synced=%d failed=%d fetched=%d deleted=%d missing=%d",
		out.Status(), out.Synced, out.Failed, out.Fetched, out.Deleted, len(out.MissingIDs)))
	lg.Info("view in UI: 资源检索 → 选择环境「%s」(%s) 后刷新",
		firstNonEmpty(cfg.Environment, "-"), cfg.EnvironmentID)
	return out, nil
}

// OutputEnv 将 Result 写成 Job output.env 键值。
func (r *Result) OutputEnv(cfg *Config) map[string]string {
	if r == nil {
		return map[string]string{"status": "failed"}
	}
	out := map[string]string{
		"status":         r.Status(),
		"synced_count":   fmt.Sprintf("%d", r.Synced),
		"failed_count":   fmt.Sprintf("%d", r.Failed),
		"fetched_count":  fmt.Sprintf("%d", r.Fetched),
		"deleted_count":  fmt.Sprintf("%d", r.Deleted),
		"missing_count":  fmt.Sprintf("%d", len(r.MissingIDs)),
		"sync_mode":      r.Mode,
		"environment":    "",
		"environment_id": "",
		"region":         "",
	}
	if cfg != nil {
		out["environment"] = cfg.Environment
		out["environment_id"] = cfg.EnvironmentID
		out["region"] = cfg.Region
		out["debug"] = fmt.Sprintf("%v", cfg.Debug)
		if len(cfg.InstanceIDs) > 0 {
			out["requested_count"] = fmt.Sprintf("%d", len(cfg.InstanceIDs))
			out["instance_ids"] = strings.Join(cfg.InstanceIDs, ",")
		}
	}
	if len(r.MissingIDs) > 0 {
		out["missing_ids"] = strings.Join(r.MissingIDs, ",")
	}
	if r.FirstError != "" {
		out["error"] = r.FirstError
	}
	return out
}

func firstNonEmpty(vals ...string) string {
	for _, v := range vals {
		if strings.TrimSpace(v) != "" {
			return strings.TrimSpace(v)
		}
	}
	return ""
}
