package pipeline

// STATUS 流水线运行状态。
type STATUS string

func (s STATUS) String() string { return string(s) }

func (s STATUS) IsComplete() bool {
	return s == STATUS_SUCCESS || s == STATUS_FAILED || s == STATUS_CANCELED
}

const (
	STATUS_PENDDING STATUS = "pending"
	STATUS_RUNNING  STATUS = "running"
	STATUS_SUCCESS  STATUS = "success"
	STATUS_FAILED   STATUS = "failed"
	STATUS_CANCELED STATUS = "canceled"
)

// TRIGGER_SOURCE 流水线运行触发来源。
type TRIGGER_SOURCE string

func (s TRIGGER_SOURCE) String() string { return string(s) }

const (
	TRIGGER_SOURCE_MANUAL    TRIGGER_SOURCE = "manual"
	TRIGGER_SOURCE_CRON      TRIGGER_SOURCE = "cron"
	TRIGGER_SOURCE_WEBHOOK   TRIGGER_SOURCE = "webhook"
	TRIGGER_SOURCE_DEPLOY    TRIGGER_SOURCE = "deploy"
	TRIGGER_SOURCE_BLUEPRINT TRIGGER_SOURCE = "blueprint"
	TRIGGER_SOURCE_API       TRIGGER_SOURCE = "api"
)

// NormalizeTriggerSource 归一化触发来源，未知值回落 manual。
func NormalizeTriggerSource(s TRIGGER_SOURCE) TRIGGER_SOURCE {
	switch s {
	case TRIGGER_SOURCE_CRON, TRIGGER_SOURCE_WEBHOOK, TRIGGER_SOURCE_DEPLOY,
		TRIGGER_SOURCE_BLUEPRINT, TRIGGER_SOURCE_API:
		return s
	default:
		return TRIGGER_SOURCE_MANUAL
	}
}
