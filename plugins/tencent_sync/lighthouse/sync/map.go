package sync

import (
	"fmt"
	"net"
	"strings"
	"time"

	lighthouse "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/lighthouse/v20200324"
)

// UpsertBody 对齐 resource.UpsertResourceRequest JSON 契约（插件自包含，不依赖 server 包）。
type UpsertBody struct {
	ID            string            `json:"id,omitempty"` // 云商 UUID；空则服务端自动生成
	ExternalID    string            `json:"external_id" description:"external Id"`
	EnvironmentID string            `json:"environment_id" description:"环境 Id"`
	Source        string            `json:"source" description:"来源"`
	SyncBy        string            `json:"sync_by,omitempty"`
	CredentialID  string            `json:"credential_id,omitempty"`
	Vendor        string            `json:"vendor"`
	Type          string            `json:"type"`
	Category      string            `json:"category"`
	Region        string            `json:"region,omitempty"`
	Zone          string            `json:"zone,omitempty"`
	Name          string            `json:"name,omitempty" description:"名称"`
	Description   string            `json:"description,omitempty" description:"描述"`
	CreatedAt     *time.Time        `json:"created_at,omitempty"`
	ExpireAt      *time.Time        `json:"expire_at,omitempty"`
	ChargeType    string            `json:"charge_type,omitempty"`
	RenewFlag     string            `json:"renew_flag,omitempty"`
	Labels        map[string]string `json:"labels,omitempty"`
	Attrs         map[string]string `json:"attrs,omitempty"`
	Phase         string            `json:"phase,omitempty"`
	RestrictState string            `json:"restrict_state,omitempty"`
	Message       string            `json:"message,omitempty"`
	Addresses     []IPAddress       `json:"addresses,omitempty"`
}

// IPAddress 对齐 resource.IPAddress。
type IPAddress struct {
	Address string `json:"address" description:"地址"`
	Family  string `json:"family,omitempty"`
	Scope   string `json:"scope" description:"作用域"`
	Primary bool   `json:"primary,omitempty"`
}

// 官方 InstanceState → 跨云 phase（见 https://cloud.tencent.com/document/api/1207/47576#Instance）
var phaseByInstanceState = map[string]string{
	"PENDING":           "pending",
	"LAUNCH_FAILED":     "failed",
	"RUNNING":           "running",
	"STOPPED":           "stopped",
	"STARTING":          "starting",
	"STOPPING":          "stopping",
	"REBOOTING":         "rebooting",
	"SHUTDOWN":          "terminating", // 停止待销毁
	"TERMINATING":       "terminating",
	"DELETING":          "terminating",
	"FREEZING":          "freezing",
	"ENTER_RESCUE_MODE": "rescue",
	"RESCUE_MODE":       "rescue",
	"EXIT_RESCUE_MODE":  "rescue",
}

// 官方 InstanceState 中文说明（写入 Status.message）
var instanceStateLabel = map[string]string{
	"PENDING":           "创建中",
	"LAUNCH_FAILED":     "创建失败",
	"RUNNING":           "运行中",
	"STOPPED":           "关机",
	"STARTING":          "开机中",
	"STOPPING":          "关机中",
	"REBOOTING":         "重启中",
	"SHUTDOWN":          "停止待销毁",
	"TERMINATING":       "销毁中",
	"DELETING":          "删除中",
	"FREEZING":          "冻结中",
	"ENTER_RESCUE_MODE": "进入救援模式中",
	"RESCUE_MODE":       "救援模式",
	"EXIT_RESCUE_MODE":  "退出救援模式中",
}

// MapInstance 将轻量实例映射为统一 Resource Upsert DTO。
func MapInstance(ins *lighthouse.Instance, cfg *Config) *UpsertBody {
	if ins == nil {
		return nil
	}
	externalID := deref(ins.InstanceId)
	if externalID == "" {
		return nil
	}
	rawState := strings.TrimSpace(deref(ins.InstanceState))

	body := &UpsertBody{
		ID:            strings.TrimSpace(deref(ins.Uuid)),
		ExternalID:    externalID,
		EnvironmentID: cfg.EnvironmentID,
		Source:        "sync",
		SyncBy:        cfg.SyncBy,
		CredentialID:  cfg.CredentialID,
		Vendor:        "tencent",
		Type:          "vm",
		Category:      "lighthouse",
		Region:        cfg.Region,
		Zone:          deref(ins.Zone),
		Name:          deref(ins.InstanceName),
		ChargeType:    mapChargeType(deref(ins.InstanceChargeType)),
		RenewFlag:     mapRenewFlag(deref(ins.RenewFlag)),
		Phase:         mapPhase(rawState),
		RestrictState: mapRestrictState(deref(ins.InstanceRestrictState)),
		Message:       formatInstanceStateMessage(rawState),
		Labels:        mergeSyncLabels(mapLabels(ins.Tags), cfg),
		Attrs:         mapAttrs(ins),
		Addresses:     mapAddresses(ins),
	}
	if t := parseTime(deref(ins.CreatedTime)); t != nil {
		body.CreatedAt = t
	}
	if t := parseTime(deref(ins.ExpiredTime)); t != nil {
		body.ExpireAt = t
	}
	return body
}

// MapDeletedInstance 云侧未返回的 InstanceId：标记 phase=deleted。
func MapDeletedInstance(externalID string, cfg *Config) *UpsertBody {
	externalID = strings.TrimSpace(externalID)
	if externalID == "" || cfg == nil {
		return nil
	}
	return &UpsertBody{
		ExternalID:    externalID,
		EnvironmentID: cfg.EnvironmentID,
		Source:        "sync",
		SyncBy:        cfg.SyncBy,
		CredentialID:  cfg.CredentialID,
		Vendor:        "tencent",
		Type:          "vm",
		Category:      "lighthouse",
		Region:        cfg.Region,
		Name:          externalID,
		Phase:         "deleted",
		RestrictState: "unknown",
		Message:       "云侧不存在（DescribeInstances 未返回，可能已销毁）",
		Labels:        mergeSyncLabels(nil, cfg),
		Attrs: map[string]string{
			"cloud.absent": "true",
		},
	}
}

func mergeSyncLabels(base map[string]string, cfg *Config) map[string]string {
	out := map[string]string{}
	for k, v := range base {
		out[k] = v
	}
	if cfg == nil {
		return out
	}
	if j := strings.TrimSpace(cfg.SyncJob); j != "" {
		out["sync.job"] = j
	}
	if t := strings.TrimSpace(cfg.SyncTaskID); t != "" {
		out["sync.task_id"] = t
	}
	if len(cfg.InstanceIDs) > 0 {
		out["sync.mode"] = "instance_ids"
	} else {
		out["sync.mode"] = "full"
	}
	return out
}

func mapPhase(state string) string {
	key := strings.ToUpper(strings.TrimSpace(state))
	if key == "" {
		return "unknown"
	}
	if p, ok := phaseByInstanceState[key]; ok {
		return p
	}
	return "unknown"
}

func formatInstanceStateMessage(state string) string {
	key := strings.ToUpper(strings.TrimSpace(state))
	if key == "" {
		return ""
	}
	if label, ok := instanceStateLabel[key]; ok {
		return key + "（" + label + "）"
	}
	return key
}

// mapRestrictState → 统一 RESTRICT（normal|network_restrict|unknown）。
func mapRestrictState(state string) string {
	switch strings.ToUpper(strings.TrimSpace(state)) {
	case "NORMAL":
		return "normal"
	case "NETWORK_RESTRICT":
		return "network_restrict"
	default:
		return "unknown"
	}
}

// mapChargeType → 统一 CHARGE_TYPE（prepaid|postpaid|unknown）。
func mapChargeType(raw string) string {
	switch strings.ToUpper(strings.TrimSpace(raw)) {
	case "PREPAID":
		return "prepaid"
	case "POSTPAID", "POSTPAID_BY_HOUR", "TRAFFIC_POSTPAID_BY_HOUR", "BANDWIDTH_POSTPAID_BY_HOUR":
		return "postpaid"
	default:
		if strings.TrimSpace(raw) == "" {
			return "unknown"
		}
		return "unknown"
	}
}

// mapRenewFlag → 统一 RENEW_FLAG（auto|manual|none|unknown）。
func mapRenewFlag(raw string) string {
	switch strings.ToUpper(strings.TrimSpace(raw)) {
	case "NOTIFY_AND_AUTO_RENEW":
		return "auto"
	case "NOTIFY_AND_MANUAL_RENEW":
		return "manual"
	case "DISABLE_NOTIFY_AND_MANUAL_RENEW":
		return "none"
	default:
		return "unknown"
	}
}

func mapLabels(tags []*lighthouse.Tag) map[string]string {
	out := map[string]string{}
	for _, t := range tags {
		if t == nil {
			continue
		}
		key := strings.TrimSpace(deref(t.Key))
		if key == "" {
			continue
		}
		labelKey := normalizeLabelKey("cloud.tag." + key)
		out[labelKey] = deref(t.Value)
		if len(out) >= 64 {
			break
		}
	}
	return out
}

func mapAttrs(ins *lighthouse.Instance) map[string]string {
	attrs := map[string]string{}
	putAttr := func(k, v string) {
		v = strings.TrimSpace(v)
		if v == "" {
			return
		}
		attrs[k] = v
	}
	putBool := func(k string, p *bool) {
		if p == nil {
			return
		}
		attrs[k] = fmt.Sprintf("%t", *p)
	}

	if ins.CPU != nil {
		putAttr("cpu", fmt.Sprintf("%d", *ins.CPU))
	}
	if ins.Memory != nil {
		putAttr("memory_gb", fmt.Sprintf("%d", *ins.Memory))
	}
	putAttr("blueprint_id", deref(ins.BlueprintId))
	putAttr("bundle_id", deref(ins.BundleId))
	putAttr("os_name", deref(ins.OsName))
	putAttr("platform", deref(ins.Platform))
	putAttr("platform_type", deref(ins.PlatformType))
	putAttr("init_invocation_id", deref(ins.InitInvocationId))
	putAttr("isolated_time", deref(ins.IsolatedTime))

	// 最近操作（官方 LatestOperation*）
	putAttr("latest_operation", deref(ins.LatestOperation))
	putAttr("latest_operation_state", deref(ins.LatestOperationState))
	putAttr("latest_operation_request_id", deref(ins.LatestOperationRequestId))
	putAttr("latest_operation_started_time", deref(ins.LatestOperationStartedTime))

	if ins.SystemDisk != nil {
		putAttr("system_disk_id", deref(ins.SystemDisk.DiskId))
		putAttr("system_disk_type", deref(ins.SystemDisk.DiskType))
		if ins.SystemDisk.DiskSize != nil {
			putAttr("system_disk_size_gb", fmt.Sprintf("%d", *ins.SystemDisk.DiskSize))
		}
	}
	if ins.InternetAccessible != nil {
		putAttr("internet_charge_type", deref(ins.InternetAccessible.InternetChargeType))
		if ins.InternetAccessible.InternetMaxBandwidthOut != nil {
			putAttr("internet_max_bandwidth_out", fmt.Sprintf("%d", *ins.InternetAccessible.InternetMaxBandwidthOut))
		}
		putBool("public_ip_assigned", ins.InternetAccessible.PublicIpAssigned)
	}
	if d := ins.SupportIpv6Detail; d != nil {
		putBool("ipv6_support", d.IsSupport)
		putAttr("ipv6_support_detail", deref(d.Detail))
		putAttr("ipv6_support_message", deref(d.Message))
	}
	if v := ins.InstanceViolationDetail; v != nil {
		putAttr("violation_source", deref(v.Source))
		putAttr("violation_state", deref(v.State))
		putAttr("violation_reason", deref(v.Reason))
		putAttr("violation_content", deref(v.Content))
	}
	return attrs
}

func mapAddresses(ins *lighthouse.Instance) []IPAddress {
	var addrs []IPAddress
	primarySet := false
	appendAddrs := func(list []*string, scope string) {
		for _, p := range list {
			ip := strings.TrimSpace(deref(p))
			if ip == "" {
				continue
			}
			primary := !primarySet && scope == "private"
			if primary {
				primarySet = true
			}
			addrs = append(addrs, IPAddress{
				Address: ip,
				Family:  detectFamily(ip),
				Scope:   scope,
				Primary: primary,
			})
		}
	}
	appendAddrs(ins.PrivateAddresses, "private")
	appendAddrs(ins.PublicAddresses, "public")
	appendAddrs(ins.PublicIpv6Addresses, "public")
	if !primarySet && len(addrs) > 0 {
		addrs[0].Primary = true
	}
	return addrs
}

func detectFamily(address string) string {
	ip := net.ParseIP(strings.TrimSpace(address))
	if ip == nil {
		return ""
	}
	if ip.To4() != nil {
		return "ipv4"
	}
	return "ipv6"
}

func normalizeLabelKey(key string) string {
	key = strings.ToLower(strings.TrimSpace(key))
	key = strings.ReplaceAll(key, " ", "_")
	return key
}

func parseTime(s string) *time.Time {
	s = strings.TrimSpace(s)
	if s == "" {
		return nil
	}
	layouts := []string{
		time.RFC3339,
		"2006-01-02T15:04:05Z",
		"2006-01-02 15:04:05",
	}
	for _, layout := range layouts {
		if t, err := time.Parse(layout, s); err == nil {
			return &t
		}
	}
	return nil
}

func deref(p *string) string {
	if p == nil {
		return ""
	}
	return *p
}
