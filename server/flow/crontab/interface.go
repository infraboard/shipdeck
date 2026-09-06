package crontab

import (
	"context"
	"fmt"
	"strings"

	"github.com/infraboard/mcube/v2/http/request"
	"github.com/infraboard/mcube/v2/ioc"
	"github.com/infraboard/mcube/v2/types"
)

// APP_NAME IoC 注册名，用于 GetService() 获取实现。
const APP_NAME = "crontab"

// GetService 获取定时调度服务单例。
func GetService() Service {
	return ioc.Controller().Get(APP_NAME).(Service)
}

// Service 定时调度服务：调度 CRUD、手动触发、执行记录查询及内部到期扫描。
type Service interface {
	CreateSchedule(ctx context.Context, req *CreateScheduleRequest) (*Schedule, error)
	UpdateSchedule(ctx context.Context, req *UpdateScheduleRequest) (*Schedule, error)
	DeleteSchedule(ctx context.Context, req *DeleteScheduleRequest) error
	DescribeSchedule(ctx context.Context, req *DescribeScheduleRequest) (*Schedule, error)
	QuerySchedule(ctx context.Context, req *QueryScheduleRequest) (*types.Set[*Schedule], error)

	ManualTrigger(ctx context.Context, req *ManualTriggerRequest) (*CronRecord, error)

	DescribeCronRecord(ctx context.Context, req *DescribeCronRecordRequest) (*CronRecord, error)
	QueryCronRecord(ctx context.Context, req *QueryCronRecordRequest) (*types.Set[*CronRecord], error)

	// TickDueSchedules 扫描 next_triggered_at 到期的启用调度并异步执行（mcron 内部调用）。
	TickDueSchedules(ctx context.Context) error
}

func NewCreateScheduleRequest() *CreateScheduleRequest {
	return &CreateScheduleRequest{
		ScheduleSpec: ScheduleSpec{
			Target: map[string]any{},
		},
	}
}

type CreateScheduleRequest struct {
	Namespace     string `json:"namespace" description:"所属空间 code"`
	Creator       string `json:"creator,omitempty" description:"creator"`
	CreatorUserId int    `json:"creator_user_id,omitempty" description:"creator user id（Id）"`
	ScheduleSpec
}

func (r *CreateScheduleRequest) Validate() error {
	if r == nil {
		return fmt.Errorf("request is required")
	}
	if strings.TrimSpace(r.Name) == "" {
		return fmt.Errorf("name is required")
	}
	if strings.TrimSpace(r.CronExpr) == "" {
		return fmt.Errorf("cron_expr is required")
	}
	if err := r.TargetType.Validate(); err != nil {
		return err
	}
	if _, _, err := ParseCronSchedule(r.CronExpr, r.Timezone); err != nil {
		return err
	}
	if err := ValidateSchedulePolicies(&r.ScheduleSpec); err != nil {
		return err
	}
	return ValidateTarget(r.TargetType, r.Target)
}

func NewUpdateScheduleRequest(id string) *UpdateScheduleRequest {
	return &UpdateScheduleRequest{
		ID: id,
		ScheduleSpec: ScheduleSpec{
			Target: map[string]any{},
		},
	}
}

type UpdateScheduleRequest struct {
	ID string `json:"id" validate:"required" description:"资源 Id"`
	ScheduleSpec
}

func (r *UpdateScheduleRequest) Validate() error {
	if r == nil || strings.TrimSpace(r.ID) == "" {
		return fmt.Errorf("id is required")
	}
	if strings.TrimSpace(r.Name) == "" {
		return fmt.Errorf("name is required")
	}
	if strings.TrimSpace(r.CronExpr) == "" {
		return fmt.Errorf("cron_expr is required")
	}
	if err := r.TargetType.Validate(); err != nil {
		return err
	}
	if _, _, err := ParseCronSchedule(r.CronExpr, r.Timezone); err != nil {
		return err
	}
	if err := ValidateSchedulePolicies(&r.ScheduleSpec); err != nil {
		return err
	}
	return ValidateTarget(r.TargetType, r.Target)
}

func NewDeleteScheduleRequest(id string) *DeleteScheduleRequest {
	return &DeleteScheduleRequest{ID: id}
}

type DeleteScheduleRequest struct {
	ID        string `json:"id" description:"资源 Id"`
	Namespace string `json:"namespace,omitempty"`
}

func NewDescribeScheduleRequest(id string) *DescribeScheduleRequest {
	return &DescribeScheduleRequest{ID: id}
}

type DescribeScheduleRequest struct {
	ID        string `json:"id" description:"资源 Id"`
	Namespace string `json:"namespace,omitempty"`
}

func NewQueryScheduleRequest() *QueryScheduleRequest {
	return &QueryScheduleRequest{
		PageRequest: *request.NewDefaultPageRequest(),
	}
}

type QueryScheduleRequest struct {
	request.PageRequest
	Namespace  string      `json:"namespace" form:"namespace" description:"所属空间 code"`
	Keywords   string      `json:"keywords" form:"keywords" description:"关键词"`
	Enabled    *bool       `json:"enabled" form:"enabled" description:"是否启用"`
	TargetType TARGET_TYPE `json:"target_type" form:"target_type" description:"目标类型"`
}

func NewManualTriggerRequest(scheduleId string) *ManualTriggerRequest {
	return &ManualTriggerRequest{ScheduleId: scheduleId}
}

type ManualTriggerRequest struct {
	ScheduleId  string `json:"schedule_id" description:"schedule Id"`
	Namespace   string `json:"namespace,omitempty"`
	TriggerUser string `json:"trigger_user,omitempty"`
}

func (r *ManualTriggerRequest) Validate() error {
	if r == nil || strings.TrimSpace(r.ScheduleId) == "" {
		return fmt.Errorf("schedule_id is required")
	}
	return nil
}

func NewDescribeCronRecordRequest(id string) *DescribeCronRecordRequest {
	return &DescribeCronRecordRequest{ID: id}
}

type DescribeCronRecordRequest struct {
	ID        string `json:"id" description:"资源 Id"`
	Namespace string `json:"namespace,omitempty"`
}

func NewQueryCronRecordRequest() *QueryCronRecordRequest {
	return &QueryCronRecordRequest{
		PageRequest: *request.NewDefaultPageRequest(),
	}
}

type QueryCronRecordRequest struct {
	request.PageRequest
	Namespace     string         `json:"namespace" form:"namespace" description:"所属空间 code"`
	ScheduleId    string         `json:"schedule_id" form:"schedule_id" description:"schedule Id"`
	Status        RECORD_STATUS  `json:"status" form:"status" description:"状态"`
	TriggerSource TRIGGER_SOURCE `json:"trigger_source" form:"trigger_source"`
	TargetType    TARGET_TYPE    `json:"target_type" form:"target_type" description:"目标类型"`
}
