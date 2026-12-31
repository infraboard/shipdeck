package serviceinstance

import (
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/infraboard/mcube/v2/exception"
	"github.com/infraboard/mcube/v2/ioc/config/validator"
	"github.com/infraboard/mcube/v2/tools/pretty"
)

func NewServiceInstance(spec CreateServiceInstanceSpec) *ServiceInstance {
	return &ServiceInstance{
		Id:                        uuid.NewString(),
		CreateAt:                  time.Now(),
		CreateServiceInstanceSpec: spec,
		ServiceInstanceStatus: ServiceInstanceStatus{
			Status: INSTANCE_STATUS_UNKNOWN,
			Extras: map[string]string{},
		},
	}
}

// ServiceInstance 部署单元下的多态运行成员
type ServiceInstance struct {
	Id       string     `json:"id" gorm:"column:id;type:varchar(64);primaryKey" description:"资源 Id"`
	CreateAt time.Time  `json:"create_at" gorm:"column:create_at" description:"创建时间"`
	UpdateAt *time.Time `json:"update_at" gorm:"column:update_at" description:"更新时间"`

	CreateServiceInstanceSpec
	ServiceInstanceStatus
}

func (s *ServiceInstance) TableName() string { return "mdeploy_service_instances" }
func (s *ServiceInstance) String() string    { return pretty.ToJSON(s) }

type CreateServiceInstanceSpec struct {
	Namespace       string `json:"namespace" gorm:"column:namespace;type:varchar(100);index" validate:"required" description:"所属空间 code"`
	DeployUnitId    string `json:"deploy_unit_id" gorm:"column:deploy_unit_id;type:varchar(64);index;uniqueIndex:idx_si_unit_key" validate:"required" description:"部署单元 Id"`
	InstanceKey     string `json:"instance_key" gorm:"column:instance_key;type:varchar(256);uniqueIndex:idx_si_unit_key" validate:"required" description:"实例键"`
	CreateBy        string `json:"create_by" gorm:"column:create_by;type:varchar(60)" description:"创建人"`
	ServiceDeployId string `json:"service_deploy_id" gorm:"column:service_deploy_id;type:varchar(64);index" description:"service deploy Id"`

	Kind             INSTANCE_KIND `json:"kind" gorm:"column:kind;type:varchar(32);index" validate:"required" description:"类型/形态"`
	ParentInstanceId string        `json:"parent_instance_id" gorm:"column:parent_instance_id;type:varchar(64);index" description:"父实例 Id"`

	Location InstanceLocation `json:"location" gorm:"column:location;serializer:json;type:json" description:"位置"`
	Runtime  InstanceRuntime  `json:"runtime" gorm:"column:runtime;serializer:json;type:json" description:"运行时信息"`
}

func (r *CreateServiceInstanceSpec) Validate() error {
	if err := validator.Validate(r); err != nil {
		return err
	}
	if strings.TrimSpace(r.DeployUnitId) == "" {
		return exception.NewBadRequest("deploy_unit_id is required")
	}
	if strings.TrimSpace(r.InstanceKey) == "" {
		return exception.NewBadRequest("instance_key is required")
	}
	if r.Kind == "" {
		return exception.NewBadRequest("kind is required")
	}
	return nil
}

func (r *CreateServiceInstanceSpec) Normalize() {
	if r == nil {
		return
	}
	r.Namespace = strings.TrimSpace(r.Namespace)
	r.DeployUnitId = strings.TrimSpace(r.DeployUnitId)
	r.InstanceKey = strings.TrimSpace(r.InstanceKey)
	r.CreateBy = strings.TrimSpace(r.CreateBy)
	r.ServiceDeployId = strings.TrimSpace(r.ServiceDeployId)
	r.ParentInstanceId = strings.TrimSpace(r.ParentInstanceId)
	if r.Location.Extras == nil {
		r.Location.Extras = map[string]string{}
	}
	if r.Runtime.Extras == nil {
		r.Runtime.Extras = map[string]string{}
	}
}

// InstanceLocation 定位信息（按 Kind 解释）
type InstanceLocation struct {
	Hostname string `json:"hostname,omitempty" description:"hostname"`
	NodeName string `json:"node_name,omitempty" description:"node name"`
	Address  string `json:"address,omitempty" description:"地址"`
	Zone     string `json:"zone,omitempty" description:"zone"`

	PodName       string `json:"pod_name,omitempty" description:"pod name"`
	PodUID        string `json:"pod_uid,omitempty" description:"pod uid"`
	PodNamespace  string `json:"pod_namespace,omitempty" description:"pod namespace"`
	ContainerName string `json:"container_name,omitempty" description:"container name"`

	HostId              string `json:"host_id,omitempty" description:"host id"`
	RuntimeEngine       string `json:"runtime_engine,omitempty" description:"runtime engine"`
	ContainerID         string `json:"container_id,omitempty" description:"container id"`
	ContainerNameOnHost string `json:"container_name_on_host,omitempty" description:"container name on host"`

	VMId       string `json:"vm_id,omitempty" description:"vm id"`
	Hypervisor string `json:"hypervisor,omitempty" description:"hypervisor"`
	PrivateIP  string `json:"private_ip,omitempty" description:"private ip"`
	PublicIP   string `json:"public_ip,omitempty" description:"public ip"`

	Extras map[string]string `json:"extras,omitempty" description:"extras"`
}

// InstanceRuntime 运行画像
type InstanceRuntime struct {
	Image        string            `json:"image,omitempty" description:"image"`
	ImageID      string            `json:"image_id,omitempty" description:"image id"`
	ArtifactRef  string            `json:"artifact_ref,omitempty" description:"artifact ref"`
	ArtifactTag  string            `json:"artifact_tag,omitempty" description:"artifact tag"`
	InstanceType string            `json:"instance_type,omitempty" description:"instance type"`
	OSImage      string            `json:"os_image,omitempty" description:"os image"`
	CPUMillis    int               `json:"cpu_millis,omitempty" description:"cpu millis"`
	MemoryMB     int               `json:"memory_mb,omitempty" description:"memory mb"`
	RestartCount int               `json:"restart_count,omitempty" description:"restart count"`
	Extras       map[string]string `json:"extras,omitempty" description:"extras"`
}

// ServiceInstanceStatus 状态
type ServiceInstanceStatus struct {
	Status      INSTANCE_STATUS `json:"status" gorm:"column:status;type:varchar(32);index" description:"状态"`
	Ready       bool            `json:"ready" gorm:"column:ready" description:"是否就绪"`
	Phase       string          `json:"phase" gorm:"column:phase;type:varchar(64)" description:"阶段/运行态"`
	Message     string          `json:"message" gorm:"column:message;type:text" description:"说明信息"`
	StartedAt   *time.Time      `json:"started_at" gorm:"column:started_at" description:"启动时间（容器 state.running.startedAt）"`
	ReadyAt     *time.Time      `json:"ready_at" gorm:"column:ready_at" description:"就绪时间（k8s Ready 条件跃迁时间；首次观测到就绪则记为观测时刻）"`
	HeartbeatAt *time.Time      `json:"heartbeat_at" gorm:"column:heartbeat_at" description:"心跳时间"`
	// ObservedAt 是 kubelet 实例观测时间（仅 k8s sync 写入）；新鲜度以它为准，不使用 HeartbeatAt。
	ObservedAt *time.Time        `json:"observed_at" gorm:"column:observed_at" description:"最近一次 kubelet 实例观测时间"`
	Extras     map[string]string `json:"status_extras" gorm:"column:status_extras;serializer:json;type:json" description:"状态扩展字段"`
}
