package domain

const APP_NAME = "domain"

// PROVIDER DNS 云商/实现。
type PROVIDER string

func (p PROVIDER) String() string { return string(p) }

const (
	PROVIDER_TENCENT PROVIDER = "tencent"
	PROVIDER_OTHER   PROVIDER = "other"
)

// SYNC_STATUS Zone 最近一次同步状态。
type SYNC_STATUS string

func (s SYNC_STATUS) String() string { return string(s) }

const (
	SYNC_NEVER   SYNC_STATUS = "never"
	SYNC_OK      SYNC_STATUS = "ok"
	SYNC_FAILED  SYNC_STATUS = "failed"
	SYNC_RUNNING SYNC_STATUS = "running"
)

// RECORD_PHASE 本地镜像相对云侧的相位。
type RECORD_PHASE string

func (p RECORD_PHASE) String() string { return string(p) }

const (
	PHASE_ACTIVE  RECORD_PHASE = "active"  // 云侧仍存在
	PHASE_MISSING RECORD_PHASE = "missing" // 上次同步云侧已不见
)

// HOST_CHECK_STATUS CheckGatewayHosts 单项结果。
type HOST_CHECK_STATUS string

func (s HOST_CHECK_STATUS) String() string { return string(s) }

const (
	HOST_OK      HOST_CHECK_STATUS = "ok"
	HOST_MISSING HOST_CHECK_STATUS = "missing"
	HOST_DRIFT   HOST_CHECK_STATUS = "drift"
	HOST_NO_ZONE HOST_CHECK_STATUS = "no_zone"
	HOST_UNKNOWN HOST_CHECK_STATUS = "unknown"
)

// 常见 RR 类型（catalog 用；入库允许扩展字符串）。
const (
	RR_A     = "A"
	RR_AAAA  = "AAAA"
	RR_CNAME = "CNAME"
	RR_TXT   = "TXT"
	RR_MX    = "MX"
	RR_NS    = "NS"
	RR_SRV   = "SRV"
)
