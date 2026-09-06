package job

import (
	"context"
	"fmt"
	"strings"

	"github.com/infraboard/mcube/v2/http/request"
	"github.com/infraboard/mcube/v2/ioc"
	"github.com/infraboard/mcube/v2/ioc/config/validator"
	"github.com/infraboard/mcube/v2/tools/ptr"
	"github.com/infraboard/mcube/v2/types"
)

const (
	APP_NAME = "job"
)

func GetService() Service {
	return ioc.Controller().Get(APP_NAME).(Service)
}

type Service interface {
	// 创建Job
	CreateJob(context.Context, *CreateJobRequest) (*Job, error)
	// 更新Job（仅草案）
	UpdateJob(context.Context, *UpdateJobRequest) (*Job, error)
	// 变更生命周期状态：发布 / 撤回草案 / 废弃 / 恢复发布
	ChangeJobStatus(context.Context, *ChangeJobStatusRequest) (*Job, error)
	// 查询Job
	QueryJob(context.Context, *QueryJobRequest) (*types.Set[*Job], error)
	// 获取Job详情
	DescribeJob(context.Context, *DescribeJobRequest) (*Job, error)
	// 删除Job（仅草案或已废弃）
	DeleteJob(context.Context, *DeleteJobRequest) (*Job, error)
	// 查询 Runner 参数目录（代码静态定义）
	QueryRunnerCatalog(context.Context, *QueryRunnerCatalogRequest) (*RunnerCatalogSet, error)
	// 列出本空间某一级下已出现的二级分类（与 catalog 预置合并供筛选）
	ListJobSubcategories(context.Context, *ListJobSubcategoriesRequest) (*SubcategorySet, error)
}

func NewUpdateJobRequest(id string) *UpdateJobRequest {
	return &UpdateJobRequest{
		JobId:         id,
		CreateJobSpec: *NewCreateJobSpec(),
	}
}

type UpdateJobRequest struct {
	// Job Id
	JobId string `json:"id" validate:"required" description:"资源 Id"`
	// 更新人
	UpdateBy string `json:"update_by" description:"更新人"`
	// 操作人所在空间（用于归属校验，不入库）
	Namespace string `json:"-"`
	// 可编辑的 Job 定义
	CreateJobSpec
}

func (r *UpdateJobRequest) Validate() error {
	if r == nil || strings.TrimSpace(r.JobId) == "" {
		return fmt.Errorf("id is required")
	}
	if err := validator.Validate(r); err != nil {
		return err
	}
	if err := NormalizePurpose(r.Purpose).Validate(); err != nil {
		return err
	}
	return NormalizeCategory(r.Category).Validate()
}

func (r *UpdateJobRequest) Normalize() {
	if r == nil {
		return
	}
	r.JobId = strings.TrimSpace(r.JobId)
	r.Name = strings.TrimSpace(r.Name)
	r.Purpose = NormalizePurpose(r.Purpose)
	r.Category = NormalizeCategory(r.Category)
	r.Subcategory = NormalizeSubcategory(r.Subcategory)
	if r.Labels == nil {
		r.Labels = map[string]string{}
	}
	if r.Extension == nil {
		r.Extension = map[string]string{}
	}
	if r.RunnerSpec == nil {
		r.RunnerSpec = []*RunnerParam{}
	}
	if r.InputParams == nil {
		r.InputParams = []*RunParam{}
	}
	if r.OutputResult == nil {
		r.OutputResult = []*OutputResult{}
	}
	RenumberRunnerParams(r.RunnerSpec)
	RenumberParams(r.InputParams)
	RenumberOutputResults(r.OutputResult)
}

func NewQueryRunnerCatalogRequest() *QueryRunnerCatalogRequest {
	return &QueryRunnerCatalogRequest{}
}

type QueryRunnerCatalogRequest struct {
	// 可选：按执行器类型过滤，如 docker_runner
	RunnerType string `json:"runner_type" form:"runner_type" description:"可选：按执行器类型过滤，如 docker_runner"`
}

func NewDeleteJobRequest(idOrName string) *DeleteJobRequest {
	return &DeleteJobRequest{
		DescribeJobRequest: *NewDescribeJobRequest(idOrName),
	}
}

type DeleteJobRequest struct {
	DescribeJobRequest
	Operator string `json:"-"`
}

func NewChangeJobStatusRequest(id string) *ChangeJobStatusRequest {
	return &ChangeJobStatusRequest{JobId: id}
}

// ChangeJobStatusRequest 变更 Job 生命周期状态。
type ChangeJobStatusRequest struct {
	JobId string `json:"id" validate:"required" description:"资源 Id"`
	// 目标状态：draft / published / deprecated
	Status STATUS `json:"status" validate:"required" description:"目标状态：draft / published / deprecated"`
	// 发布版本号（进入 published 时必填）
	Version string `json:"version" description:"发布版本号（进入 published 时必填）"`
	// 变更说明
	ChangeDescribe string `json:"change_describe" description:"变更说明"`
	Operator       string `json:"-"`
	Namespace      string `json:"-"`
}

func (r *ChangeJobStatusRequest) Validate() error {
	if r == nil || strings.TrimSpace(r.JobId) == "" {
		return fmt.Errorf("id is required")
	}
	if strings.TrimSpace(string(r.Status)) == "" {
		return fmt.Errorf("status is required")
	}
	return nil
}

func (r *ChangeJobStatusRequest) Normalize() {
	if r == nil {
		return
	}
	r.JobId = strings.TrimSpace(r.JobId)
	r.Status = NormalizeStatus(r.Status)
	r.Version = strings.TrimSpace(r.Version)
	r.ChangeDescribe = strings.TrimSpace(r.ChangeDescribe)
}

func NewRunJobRequest() *RunJobRequest {
	return &RunJobRequest{
		RunParams:               []RunParam{},
		Label:                   map[string]string{},
		MaxRetry:                ptr.GetPtr(int32(0)),
		TTLSecondsAfterFinished: ptr.GetPtr(int32(300)),
	}
}

type RunJobRequest struct {
	// 任务名称
	TaskName string `json:"task_name" gorm:"column:task_name" validate:"required" description:"任务名称"`
	// 任务描述
	Description string `json:"description"  gorm:"column:description" description:"任务描述"`
	// Job名称
	JobName string `json:"job_name" gorm:"job_name" validate:"required" description:"Job名称"`
	// 设置 Job 失败时的重试次数
	MaxRetry *int32 `json:"max_retry" gorm:"column:max_retry" description:"设置 Job 失败时的重试次数"`
	// 设置 Job 的存活时间（秒），完成后 300 秒自动删除
	TTLSecondsAfterFinished *int32 `json:"ttl_seconds_after_finished" gorm:"column:ttl_seconds_after_finished" description:"设置 Job 的存活时间（秒），完成后 300 秒自动删除"`
	// 试运行
	DryRun *bool `json:"dry_run" gorm:"column:dry_run" description:"试运行"`
	// 执行器的名称
	RunnerName string `json:"runner_name" gorm:"column:runner_name" validate:"required" description:"执行器的名称"`
	// 运行时参数
	RunParams []RunParam `json:"run_params" gorm:"column:run_params" description:"运行时参数"`
	// 标签
	Label map[string]string `json:"label" gorm:"column:label" description:"标签"`
}

func (r *RunJobRequest) SetLabel(key, value string) *RunJobRequest {
	if r.Label == nil {
		r.Label = map[string]string{}
	}
	r.Label[key] = value
	return r
}

func (r *RunJobRequest) SetJobName(jobName string) *RunJobRequest {
	r.JobName = jobName
	return r
}

func (r *RunJobRequest) SetDescription(description string) *RunJobRequest {
	r.Description = description
	return r
}

func (r *RunJobRequest) SetTaskName(taskName string) *RunJobRequest {
	r.TaskName = taskName
	return r
}

func (r *RunJobRequest) SetRunnerName(rinnerName string) *RunJobRequest {
	r.RunnerName = rinnerName
	return r
}

func (r *RunJobRequest) SetDryRun(dryRun bool) *RunJobRequest {
	r.DryRun = &dryRun
	return r
}

func (r *RunJobRequest) AddRunParam(params ...*RunParam) *RunJobRequest {
	for _, param := range params {
		r.RunParams = append(r.RunParams, *param)
	}
	return r
}

func (r *RunJobRequest) Validate() error {
	return validator.Validate(r)
}

func NewQueryJobRequest() *QueryJobRequest {
	return &QueryJobRequest{
		PageRequest: *request.NewDefaultPageRequest(),
	}
}

type QueryJobRequest struct {
	request.PageRequest
	// 所属空间编码
	Namespace string `json:"namespace" form:"namespace" description:"所属空间编码"`
	// 关键词：匹配名称/展示名/描述
	Keywords string `json:"keywords" form:"keywords" description:"关键词：匹配名称/展示名/描述"`
	// 按名称精确查询
	Name string `json:"name" form:"name" description:"按名称精确查询"`
	// 按状态过滤：draft / published / deprecated
	Status string `json:"status" form:"status" description:"按状态过滤：draft / published / deprecated"`
	// 执行器类型
	RunnerType string `json:"runner_type" form:"runner_type" description:"执行器类型"`
	// 用途场景：general / pipeline / blueprint / secret_rotation / cron
	Purpose string `json:"purpose" form:"purpose" description:"用途场景：general / pipeline / blueprint / secret_rotation / cron"`
	// 一级能力分类
	Category string `json:"category" form:"category" description:"一级能力分类"`
	// 二级细分
	Subcategory string `json:"subcategory" form:"subcategory" description:"二级细分"`
}

func NewListJobSubcategoriesRequest() *ListJobSubcategoriesRequest {
	return &ListJobSubcategoriesRequest{}
}

// ListJobSubcategoriesRequest 列出本空间可见 Job 在某一级下已出现的二级值。
type ListJobSubcategoriesRequest struct {
	Namespace string `json:"namespace" form:"namespace" description:"所属空间 code"`
	Category  string `json:"category" form:"category" validate:"required"`
}

func (r *ListJobSubcategoriesRequest) Normalize() {
	if r == nil {
		return
	}
	r.Namespace = strings.TrimSpace(r.Namespace)
	r.Category = string(NormalizeCategory(CATEGORY(r.Category)))
}

func (r *ListJobSubcategoriesRequest) Validate() error {
	if r == nil || strings.TrimSpace(r.Category) == "" {
		return fmt.Errorf("category is required")
	}
	return NormalizeCategory(CATEGORY(r.Category)).Validate()
}

// SubcategorySet 二级分类 distinct 结果（value=label，前端再与 catalog 合并展示名）。
type SubcategorySet struct {
	Items []*CatalogOption `json:"items" description:"列表项"`
}

func (r *QueryJobRequest) SetNamespace(ns string) *QueryJobRequest {
	r.Namespace = ns
	return r
}

func (r *QueryJobRequest) SetKeywords(keywords string) *QueryJobRequest {
	r.Keywords = keywords
	return r
}

func (r *QueryJobRequest) SetStatus(status string) *QueryJobRequest {
	r.Status = status
	return r
}

func NewDescribeJobRequest(idOrName string) *DescribeJobRequest {
	return &DescribeJobRequest{
		JobIdOrName: idOrName,
	}
}

type DescribeJobRequest struct {
	JobIdOrName string `json:"id_or_name"`
	// 按名称查询时限定空间；按 ID 查询时可为空
	Namespace string `json:"namespace" description:"按名称查询时限定空间；按 ID 查询时可为空"`
}

func (r *DescribeJobRequest) SetNamespace(ns string) *DescribeJobRequest {
	r.Namespace = ns
	return r
}

func (r *DescribeJobRequest) Validate() error {
	if r == nil || strings.TrimSpace(r.JobIdOrName) == "" {
		return fmt.Errorf("id_or_name is required")
	}
	return nil
}
