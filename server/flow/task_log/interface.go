package tasklog

import (
	"context"
	"time"

	"github.com/infraboard/mcube/v2/http/request"
	"github.com/infraboard/mcube/v2/ioc"
	"github.com/infraboard/mcube/v2/types"
)

const (
	APP_NAME = "task_log"
)

func GetService() Service {
	return ioc.Controller().Get(APP_NAME).(Service)
}

type Service interface {
	// 保存任务日志
	SaveTaskLog(ctx context.Context, in *TaskLog) error
	// ClearTaskLogs 清空指定任务全部运行日志（有状态步骤 rotate_progress 用）
	ClearTaskLogs(ctx context.Context, taskId string) error
	// NotifyLogUploadDone 投递「日志上传结束」事件到与日志同一管道；
	// 消费者会先刷尽该任务缓冲日志，再标记 log_upload_done_at（避免 eof 早于落库）。
	NotifyLogUploadDone(ctx context.Context, taskId string) error
	// 查询任务日志
	QueryTaskLog(ctx context.Context, in *QueryTaskLogRequest) (*types.Set[*TaskLog], error)
}

func NewQueryTaskLogRequest(taskId string) *QueryTaskLogRequest {
	return &QueryTaskLogRequest{
		PageRequest: *request.NewDefaultPageRequest(),
		TaskId:      taskId,
	}
}

type QueryTaskLogRequest struct {
	request.PageRequest
	// 任务ID, 必须填写
	TaskId string `json:"task_id" form:"task_id" query:"task_id" description:"任务ID, 必须填写"`
	// 日志开始时间
	StartAt *time.Time `json:"start_at" form:"start_at" query:"start_at" description:"日志开始时间"`
	// 日志的开始序号
	StartSequence int64 `json:"start_sequence" form:"start_sequence" query:"start_sequence" description:"日志的开始序号"`
}
