package job

import (
	"github.com/infraboard/shipdeck/server/flow/task"
	"github.com/infraboard/shipdeck/server/mcenter/namespace"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/infraboard/mcube/v2/ioc/config/validator"
	"github.com/infraboard/mcube/v2/tools/pretty"
)

func NewJob(spec CreateJobRequest) *Job {
	return &Job{
		Id:               uuid.New().String(),
		CreateJobRequest: spec,
		CreateAt:         time.Now(),
		JobStatus:        *NewJobStatus(),
	}
}

type Job struct {
	// 对象Id
	Id string `json:"id" gorm:"column:id;primaryKey" description:"对象Id"`
	// 创建时间
	CreateAt time.Time `json:"create_at" gorm:"column:create_at" description:"创建时间"`
	// 更新时间
	UpdateAt *time.Time `json:"update_at" gorm:"column:update_at" description:"更新时间"`
	// 更新人
	UpdateBy string `json:"update_by" gorm:"column:update_by;type:varchar(60)" description:"更新人"`

	// Job定义
	CreateJobRequest
	// Job状态
	JobStatus
}

func (r *Job) TableName() string {
	return "mflow_jobs"
}

func (r *Job) String() string {
	return pretty.ToJSON(r)
}

// NormalizeParamsOrder 按 number 排序入参/出参/运行参数
func (r *Job) NormalizeParamsOrder() {
	if r == nil {
		return
	}
	SortRunnerParamsByNumber(r.RunnerSpec)
	SortParamsByNumber(r.InputParams)
	SortOutputResultsByNumber(r.OutputResult)
}

func NewCreateJobRequest() *CreateJobRequest {
	return &CreateJobRequest{
		Namespace:     namespace.DEFAULT_NS_NAME,
		CreateJobSpec: *NewCreateJobSpec(),
	}
}

type CreateJobRequest struct {
	// 所属空间
	Namespace string `json:"namespace" gorm:"column:namespace" validate:"required" description:"所属空间"`
	// 创建人
	CreateBy string `json:"create_by" gorm:"column:create_by" description:"创建人"`
	// job定义
	CreateJobSpec
}

func (r *CreateJobRequest) Validate() error {
	if err := validator.Validate(r); err != nil {
		return err
	}
	if err := NormalizePurpose(r.Purpose).Validate(); err != nil {
		return err
	}
	return NormalizeCategory(r.Category).Validate()
}

// Normalize 规范化创建请求：裁剪空白、补齐默认空间与空集合字段
func (r *CreateJobRequest) Normalize() {
	if r == nil {
		return
	}
	r.Namespace = strings.TrimSpace(r.Namespace)
	if r.Namespace == "" {
		r.Namespace = namespace.DEFAULT_NS_NAME
	}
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
	// 按当前顺序写入序号，保证拖拽调整后的顺序落库
	RenumberRunnerParams(r.RunnerSpec)
	RenumberParams(r.InputParams)
	RenumberOutputResults(r.OutputResult)
}

func (r *CreateJobRequest) SetName(name string) *CreateJobRequest {
	r.Name = name
	return r
}

func (r *CreateJobRequest) SetDescription(description string) *CreateJobRequest {
	r.Description = description
	return r
}

func (r *CreateJobRequest) SetCreateBy(createBy string) *CreateJobRequest {
	r.CreateBy = createBy
	return r
}

func (r *CreateJobRequest) SetInputParam(reqs ...*RunParam) *CreateJobRequest {
	for _, req := range reqs {
		for _, param := range r.InputParams {
			if param.Name == req.Name {
				param.Value = req.Value
				return r
			}
		}
		r.InputParams = append(r.InputParams, req)
	}
	return r
}

func (r *CreateJobRequest) SetOutputResult(items ...*OutputResult) *CreateJobRequest {
	for _, item := range items {
		if item == nil || item.Name == "" {
			continue
		}
		found := false
		for _, existing := range r.OutputResult {
			if existing.Name == item.Name {
				existing.NameDesc = item.NameDesc
				existing.ValueType = item.ValueType
				existing.ValueExample = item.ValueExample
				existing.Label = item.Label
				existing.Extensions = item.Extensions
				found = true
				break
			}
		}
		if !found {
			r.OutputResult = append(r.OutputResult, item)
		}
	}
	return r
}

func (r *CreateJobRequest) SetLabel(key, value string) *CreateJobRequest {
	if r.Labels == nil {
		r.Labels = map[string]string{}
	}
	r.Labels[key] = value
	return r
}

func (r *CreateJobRequest) SetParamLabel(key, value string) *CreateJobRequest {
	for _, param := range r.InputParams {
		if param.Name == key {
			param.SetLabel(key, value)
			return r
		}
	}
	return r
}

func (r *CreateJobRequest) SetParamEnumOptions(key string, options []*EnumOption) *CreateJobRequest {
	for _, param := range r.InputParams {
		if param.Name == key {
			param.EnumOptions = options
			return r
		}
	}
	return r
}

func NewCreateJobSpec() *CreateJobSpec {
	return &CreateJobSpec{
		Purpose:      PURPOSE_GENERAL,
		Category:     CATEGORY_UTILITY,
		RunnerType:   task.RUNNER_TYPE_DOCKER_RUNNER,
		RunnerSpec:   []*RunnerParam{},
		InputParams:  []*RunParam{},
		OutputResult: []*OutputResult{},
	}
}

type CreateJobSpec struct {
	// 用途场景：general / pipeline / blueprint / secret_rotation / cron（适用场景，非货架分类）
	Purpose PURPOSE `json:"purpose" gorm:"column:purpose;type:varchar(32);default:'general';index" diff:"适用场景" description:"用途场景：general / pipeline / blueprint / secret_rotation / cron（适用场景，非货架分类）"`
	// 一级能力分类（插件市场货架主轴）：source/build/test/security/deploy/notify/ops/utility/other
	Category CATEGORY `json:"category" gorm:"column:category;type:varchar(32);default:'utility';index" diff:"分类" description:"一级能力分类（插件市场货架主轴）：source/build/test/security/deploy/notify/ops/utility/other"`
	// 二级细分（可选）：catalog 预置或用户自定义
	Subcategory string `json:"subcategory" gorm:"column:subcategory;type:varchar(64);index" diff:"细分" description:"二级细分（可选）：catalog 预置或用户自定义"`
	// 执行器类型, 默认采用k8s job执行
	RunnerType task.RUNNER_TYPE `json:"runner_type" gorm:"column:runner_type;type:varchar(32)" validate:"required" diff:"执行器" description:"执行器类型, 默认采用k8s job执行"`
	// 执行器运行参数（来自 runner catalog，用户填写值）
	RunnerSpec []*RunnerParam `json:"runner_spec" gorm:"column:runner_spec;serializer:json;type:json" diff:"执行器参数" description:"执行器运行参数（来自 runner catalog，用户填写值）"`
	// 任务参数
	InputParams []*RunParam `json:"input_params" gorm:"column:input_params;serializer:json;type:json" diff:"输入参数" description:"任务参数"`
	// 任务输出描述（定义 Job 产出字段）
	OutputResult []*OutputResult `json:"output_result" gorm:"column:output_result;serializer:json;type:json" diff:"输出描述" description:"任务输出描述（定义 Job 产出字段）"`
	// 图片
	Logo string `json:"logo" gorm:"column:logo" description:"图片"`
	// 图标
	Icon string `json:"icon" gorm:"column:icon" description:"图标"`
	// 名称, 不能包含特殊字符(. , #)
	Name string `json:"name" validate:"required" gorm:"column:name;type:varchar(128)" diff:"名称" description:"名称, 不能包含特殊字符(. , #)"`
	// 展示名称
	DisplayName string `json:"display_name" gorm:"column:display_name;type:varchar(128)" diff:"展示名称" description:"展示名称"`
	// 是否公开：false=仅本空间可见；true=所有空间可见（相当于发布 Job）；仅归属空间可改删
	IsPublic bool `json:"is_public" gorm:"column:is_public;type:bool;default:false;index" diff:"公开" description:"是否公开：false=仅本空间可见；true=所有空间可见（相当于发布 Job）；仅归属空间可改删"`
	// 描述, Job功能概述
	Description string `json:"description" gorm:"column:description;type:text" diff:"描述" description:"描述, Job功能概述"`
	// Job 的Readme说明文档, 支持Markdown格式
	Readme string `json:"readme" gorm:"column:readme;type:text" diff:"说明文档" description:"Job 的Readme说明文档, 支持Markdown格式"`
	// 文档的URL地址
	DocumentUrl string `json:"document_url" gorm:"column:document_url;type:varchar(512)" diff:"文档链接" description:"文档的URL地址"`
	// 标签
	Labels map[string]string `json:"labels" gorm:"column:labels;serializer:json" diff:"标签" description:"标签"`
	// 扩展属性
	Extension map[string]string `json:"extension" gorm:"column:extension;serializer:json" description:"扩展属性"`
	// MaxRetry 步骤失败时自动重试次数（0=不重试，流水线物化时写入 Task）
	MaxRetry int32 `json:"max_retry" gorm:"column:max_retry;default:0" diff:"失败重试" description:"MaxRetry 步骤失败时自动重试次数（0=不重试，流水线物化时写入 Task）"`
	// OnFailurePolicy 失败传播：block / continue / pause；默认 block
	OnFailurePolicy string `json:"on_failure_policy" gorm:"column:on_failure_policy;type:varchar(32);default:'block'" diff:"失败策略" description:"OnFailurePolicy 失败传播：block / continue / pause；默认 block"`
	// DefaultPollIntervalSec 有状态步骤（exit 42）默认唤醒间隔；0 用平台默认
	DefaultPollIntervalSec int32 `json:"default_poll_interval_sec" gorm:"column:default_poll_interval_sec;default:0" diff:"轮询间隔秒" description:"DefaultPollIntervalSec 有状态步骤（exit 42）默认唤醒间隔；0 用平台默认"`
	// AuditTimeoutSec pause 待审核超时秒数；0=不超时
	AuditTimeoutSec int32 `json:"audit_timeout_sec" gorm:"column:audit_timeout_sec;default:0" diff:"审核超时秒" description:"AuditTimeoutSec pause 待审核超时秒数；0=不超时"`
}

func (r *CreateJobSpec) GetMatchedInputParamsByLabel(key, valut string) []*RunParam {
	params := []*RunParam{}
	for _, param := range r.InputParams {
		if param.IsMatchLabel(key, valut) {
			params = append(params, param)
		}
	}

	return params
}

func NewJobStatus() *JobStatus {
	return &JobStatus{
		Status: STATUS_DRAFT,
	}
}

type JobStatus struct {
	// Job 生命周期状态：draft / published / deprecated
	Status STATUS `json:"status" gorm:"column:status;type:varchar(32)" diff:"状态" description:"Job 生命周期状态：draft / published / deprecated"`
	// 发布的版本（发布时填写；草案可为空）
	Version string `json:"version" gorm:"column:version;type:varchar(64)" diff:"版本" description:"发布的版本（发布时填写；草案可为空）"`
	// 发布时间
	ChangeAt int64 `json:"change_at" gorm:"column:change_at" description:"发布时间"`
	// 发布人
	ChangeBy string `json:"change_by" gorm:"column:change_by;type:varchar(60)" description:"发布人"`
	// 发布描述
	ChangeDescribe string `json:"change_describe" gorm:"column:change_describe;type:text" diff:"变更说明" description:"发布描述"`
}
