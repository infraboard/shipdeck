package crontab

import "fmt"

// TARGET_TYPE 定时调度触发目标类型。
type TARGET_TYPE string

const (
	TARGET_TYPE_JOB               TARGET_TYPE = "job"
	TARGET_TYPE_PIPELINE_TEMPLATE TARGET_TYPE = "pipeline_template"
	TARGET_TYPE_TRIGGER_POLICY    TARGET_TYPE = "trigger_policy"
)

func (t TARGET_TYPE) String() string { return string(t) }

func (t TARGET_TYPE) Validate() error {
	switch t {
	case TARGET_TYPE_JOB, TARGET_TYPE_PIPELINE_TEMPLATE, TARGET_TYPE_TRIGGER_POLICY:
		return nil
	default:
		return fmt.Errorf("unsupported target_type: %s", t)
	}
}

// TRIGGER_SOURCE 触发来源。
type TRIGGER_SOURCE string

const (
	TRIGGER_SOURCE_CRON   TRIGGER_SOURCE = "cron"
	TRIGGER_SOURCE_MANUAL TRIGGER_SOURCE = "manual"
)

func (s TRIGGER_SOURCE) String() string { return string(s) }

// RECORD_STATUS 单次触发执行状态。
type RECORD_STATUS string

const (
	RECORD_STATUS_RECEIVED RECORD_STATUS = "received"
	RECORD_STATUS_SUCCESS  RECORD_STATUS = "success"
	RECORD_STATUS_FAILED   RECORD_STATUS = "failed"
	RECORD_STATUS_SKIPPED  RECORD_STATUS = "skipped"
)

func (s RECORD_STATUS) String() string { return string(s) }
