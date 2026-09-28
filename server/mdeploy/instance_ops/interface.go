package instanceops

import (
	"context"
	"io"

	"github.com/infraboard/mcube/v2/exception"
	"github.com/infraboard/mcube/v2/ioc"
	"github.com/infraboard/mcube/v2/ioc/config/validator"
	"k8s.io/client-go/tools/remotecommand"
)

const APP_NAME = "instance_ops"

func GetService() Service {
	return ioc.Controller().Get(APP_NAME).(Service)
}

type Service interface {
	GetCatalog() Catalog
	// ListUnitActions 返回当前部署单元可用的单元级动作。
	ListUnitActions(context.Context, *ListUnitActionsRequest) (*ActionSet, error)
	// ListInstanceActions 返回实例级可用动作。
	ListInstanceActions(context.Context, *ListInstanceActionsRequest) (*ActionSet, error)
	ExecuteUnitAction(context.Context, *ExecuteUnitActionRequest) (*ExecuteResult, error)
	ExecuteInstanceAction(context.Context, *ExecuteInstanceActionRequest) (*ExecuteResult, error)
	// OpenInstanceLogs 打开实例日志流（调用方 Close）。
	OpenInstanceLogs(context.Context, *OpenInstanceLogsRequest) (LogStream, error)
	// ExecInstance 在实例容器内打开交互会话（由 WS handler 桥接）。
	ExecInstance(context.Context, *ExecInstanceRequest) error
}

type ActionItem struct {
	Action      Action `json:"action" description:"action"`
	Label       string `json:"label" description:"label"`
	Description string `json:"description,omitempty" description:"描述"`
	Disabled    bool   `json:"disabled,omitempty" description:"disabled"`
	Reason      string `json:"reason,omitempty" description:"原因"`
}

type ActionSet struct {
	Items []ActionItem `json:"items" description:"列表项"`
}

type ExecuteResult struct {
	Action  Action `json:"action" description:"动作"`
	Message string `json:"message" description:"说明信息"`
}

type LogStream interface {
	Read(p []byte) (int, error)
	Close() error
}

type ListUnitActionsRequest struct {
	DeployUnitId string `json:"deploy_unit_id" validate:"required" description:"部署单元 Id"`
	Namespace    string `json:"namespace" description:"所属空间 code"`
}

func (r *ListUnitActionsRequest) Validate() error { return validator.Validate(r) }

type ListInstanceActionsRequest struct {
	ServiceInstanceId string `json:"service_instance_id" validate:"required" description:"service instance Id"`
	Namespace           string `json:"namespace" description:"所属空间 code"`
}

func (r *ListInstanceActionsRequest) Validate() error { return validator.Validate(r) }

type ExecuteUnitActionRequest struct {
	DeployUnitId string `json:"deploy_unit_id" validate:"required" description:"部署单元 Id"`
	Namespace    string `json:"namespace" description:"所属空间 code"`
	Action       Action `json:"action" validate:"required"`
	Replicas     int    `json:"replicas,omitempty" description:"调整副本时的期望副本数（1–999）"`
	Operator     string `json:"-"`
}

func (r *ExecuteUnitActionRequest) Validate() error {
	if err := validator.Validate(r); err != nil {
		return err
	}
	switch r.Action {
	case ActionRestart, ActionStop, ActionRelease, ActionDelete:
		return nil
	case ActionScale:
		if r.Replicas < 1 {
			return exception.NewBadRequest("缩到 0 请用「停止」")
		}
		if r.Replicas > 999 {
			return exception.NewBadRequest("期望副本不能超过 999")
		}
		return nil
	default:
		return exception.NewBadRequest("unsupported unit action: %s", r.Action)
	}
}

type ExecuteInstanceActionRequest struct {
	ServiceInstanceId string `json:"service_instance_id" validate:"required" description:"service instance Id"`
	Namespace         string `json:"namespace" description:"所属空间 code"`
	Action            Action `json:"action" validate:"required"`
	Operator          string `json:"-"`
}

func (r *ExecuteInstanceActionRequest) Validate() error {
	if err := validator.Validate(r); err != nil {
		return err
	}
	switch r.Action {
	case ActionRestart, ActionStop:
		return nil
	default:
		return exception.NewBadRequest("unsupported instance action: %s", r.Action)
	}
}

type OpenInstanceLogsRequest struct {
	ServiceInstanceId string `json:"service_instance_id" validate:"required" description:"service instance Id"`
	Namespace         string `json:"namespace" description:"所属空间 code"`
	TailLines         int64  `json:"tail_lines"`
	Follow            bool   `json:"follow"`
}

func (r *OpenInstanceLogsRequest) Validate() error { return validator.Validate(r) }

type ExecInstanceRequest struct {
	ServiceInstanceId string                            `json:"service_instance_id" validate:"required" description:"service instance Id"`
	Namespace         string                            `json:"namespace" description:"所属空间 code"`
	Stdin             io.Reader                         `json:"-"`
	Stdout            io.Writer                         `json:"-"`
	Stderr            io.Writer                         `json:"-"`
	SizeQueue         remotecommand.TerminalSizeQueue   `json:"-"`
}

func (r *ExecInstanceRequest) Validate() error { return validator.Validate(r) }

// RuntimeContext 驱动层运行时上下文（预留多平台扩展）。
type RuntimeContext struct {
	DeployUnitId string
}
