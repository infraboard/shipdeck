package resource

import "strings"

// 跨云状态抽象（上层业务只认本文件封闭取值；云商原始态由同步插件映射后写入）。
//
//	云商 SDK 细态 ──(sync plugin)──► PHASE / RESTRICT / CHARGE_TYPE / RENEW_FLAG
//	上层逻辑 / 列表筛选 / 告警 只依赖统一枚举，不解析厂商字符串。

// PHASE 资源运行生命周期（跨云统一）。
type PHASE string

func (p PHASE) String() string { return string(p) }

const (
	PHASE_PENDING     PHASE = "pending"     // 创建中
	PHASE_STARTING    PHASE = "starting"    // 开机中
	PHASE_RUNNING     PHASE = "running"     // 运行中
	PHASE_STOPPING    PHASE = "stopping"    // 关机中
	PHASE_STOPPED     PHASE = "stopped"     // 已关机
	PHASE_REBOOTING   PHASE = "rebooting"   // 重启中
	PHASE_FAILED      PHASE = "failed"      // 创建/启动失败
	PHASE_TERMINATING PHASE = "terminating" // 销毁中 / 停止待销毁 / 删除中
	PHASE_DELETED     PHASE = "deleted"     // 云侧已删除
	PHASE_FREEZING    PHASE = "freezing"    // 冻结中
	PHASE_RESCUE      PHASE = "rescue"      // 救援模式（含进入/退出过程）
	PHASE_UNKNOWN     PHASE = "unknown"     // 未知 / 未映射
)

// knownPhases 封闭集合；未命中 → PHASE_UNKNOWN。
var knownPhases = map[PHASE]struct{}{
	PHASE_PENDING:     {},
	PHASE_STARTING:    {},
	PHASE_RUNNING:     {},
	PHASE_STOPPING:    {},
	PHASE_STOPPED:     {},
	PHASE_REBOOTING:   {},
	PHASE_FAILED:      {},
	PHASE_TERMINATING: {},
	PHASE_DELETED:     {},
	PHASE_FREEZING:    {},
	PHASE_RESCUE:      {},
	PHASE_UNKNOWN:     {},
}

// NormalizePhase 规范化运行态；空或未识别 → unknown。
func NormalizePhase(raw string) PHASE {
	p := PHASE(strings.ToLower(strings.TrimSpace(raw)))
	if p == "" {
		return PHASE_UNKNOWN
	}
	if _, ok := knownPhases[p]; ok {
		return p
	}
	return PHASE_UNKNOWN
}

// IsKnownPhase 是否为已登记的统一运行态（含 unknown）。
func IsKnownPhase(p PHASE) bool {
	_, ok := knownPhases[NormalizePhase(string(p))]
	return ok
}

// RESTRICT 限制/封禁态（跨云统一）。
type RESTRICT string

func (r RESTRICT) String() string { return string(r) }

const (
	RESTRICT_NORMAL           RESTRICT = "normal"           // 正常
	RESTRICT_NETWORK_RESTRICT RESTRICT = "network_restrict" // 网络封禁
	RESTRICT_UNKNOWN          RESTRICT = "unknown"          // 未知 / 云商未提供
)

var knownRestricts = map[RESTRICT]struct{}{
	RESTRICT_NORMAL:           {},
	RESTRICT_NETWORK_RESTRICT: {},
	RESTRICT_UNKNOWN:          {},
}

// NormalizeRestrict 规范化限制态；空或未识别 → unknown。
func NormalizeRestrict(raw string) RESTRICT {
	r := RESTRICT(strings.ToLower(strings.TrimSpace(raw)))
	if r == "" {
		return RESTRICT_UNKNOWN
	}
	if _, ok := knownRestricts[r]; ok {
		return r
	}
	return RESTRICT_UNKNOWN
}

// CHARGE_TYPE 计费类型（跨云统一；厂商 PREPAID/PostPaid 等在插件内映射）。
type CHARGE_TYPE string

func (c CHARGE_TYPE) String() string { return string(c) }

const (
	CHARGE_PREPAID  CHARGE_TYPE = "prepaid"  // 预付费 / 包年包月
	CHARGE_POSTPAID CHARGE_TYPE = "postpaid" // 后付费 / 按量
	CHARGE_UNKNOWN  CHARGE_TYPE = "unknown"  // 未知 / 不适用
)

var knownChargeTypes = map[CHARGE_TYPE]struct{}{
	CHARGE_PREPAID:  {},
	CHARGE_POSTPAID: {},
	CHARGE_UNKNOWN:  {},
}

// NormalizeChargeType 规范化计费类型；兼容常见云商字面量。
func NormalizeChargeType(raw string) CHARGE_TYPE {
	s := strings.ToUpper(strings.TrimSpace(raw))
	switch s {
	case "":
		return CHARGE_UNKNOWN
	case "PREPAID", "PRE_PAID", "PACKAGE", "SUBSCRIPTION":
		return CHARGE_PREPAID
	case "POSTPAID", "POST_PAID", "POSTPAID_BY_HOUR", "PAY_AS_YOU_GO",
		"TRAFFIC_POSTPAID_BY_HOUR", "BANDWIDTH_POSTPAID_BY_HOUR":
		return CHARGE_POSTPAID
	}
	c := CHARGE_TYPE(strings.ToLower(strings.TrimSpace(raw)))
	if _, ok := knownChargeTypes[c]; ok {
		return c
	}
	return CHARGE_UNKNOWN
}

// RENEW_FLAG 续费策略（跨云统一；厂商 NOTIFY_AND_* 等在插件内映射）。
type RENEW_FLAG string

func (r RENEW_FLAG) String() string { return string(r) }

const (
	RENEW_AUTO    RENEW_FLAG = "auto"    // 自动续费
	RENEW_MANUAL  RENEW_FLAG = "manual"  // 手动续费（可含到期通知）
	RENEW_NONE    RENEW_FLAG = "none"    // 不续费 / 关闭通知
	RENEW_UNKNOWN RENEW_FLAG = "unknown" // 未知 / 不适用
)

var knownRenewFlags = map[RENEW_FLAG]struct{}{
	RENEW_AUTO:    {},
	RENEW_MANUAL:  {},
	RENEW_NONE:    {},
	RENEW_UNKNOWN: {},
}

// NormalizeRenewFlag 规范化续费策略；兼容腾讯云等常见字面量。
func NormalizeRenewFlag(raw string) RENEW_FLAG {
	s := strings.ToUpper(strings.TrimSpace(raw))
	switch s {
	case "":
		return RENEW_UNKNOWN
	case "NOTIFY_AND_AUTO_RENEW", "AUTO_RENEW", "AUTO":
		return RENEW_AUTO
	case "NOTIFY_AND_MANUAL_RENEW", "MANUAL_RENEW", "MANUAL":
		return RENEW_MANUAL
	case "DISABLE_NOTIFY_AND_MANUAL_RENEW", "DISABLE_AUTO_RENEW", "NONE", "DISABLE":
		return RENEW_NONE
	}
	r := RENEW_FLAG(strings.ToLower(strings.TrimSpace(raw)))
	if _, ok := knownRenewFlags[r]; ok {
		return r
	}
	return RENEW_UNKNOWN
}
