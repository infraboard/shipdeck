package deployunit

// PLATFORM 平台族
type PLATFORM string

func (p PLATFORM) String() string { return string(p) }

const (
	PLATFORM_K8S PLATFORM = "k8s"
	PLATFORM_VM  PLATFORM = "vm"
	PLATFORM_AWS PLATFORM = "aws"
)

// UNIT_KIND 部署单元形态（按 Platform 解释，可扩展）
type UNIT_KIND string

func (k UNIT_KIND) String() string { return string(k) }

const (
	// k8s
	KIND_DEPLOYMENT  UNIT_KIND = "deployment"
	KIND_STATEFULSET UNIT_KIND = "statefulset"
	KIND_DAEMONSET   UNIT_KIND = "daemonset"
	KIND_JOB         UNIT_KIND = "job"
	KIND_CRONJOB     UNIT_KIND = "cronjob"
	// vm — 运行拓扑 / 交付形态（按 Platform=vm 解释；≠ ServiceDeploy 发布策略）
	KIND_INSTANCE_GROUP  UNIT_KIND = "instance_group"  // 对等实例组
	KIND_SINGLE_HOST     UNIT_KIND = "single_host"     // 单机
	KIND_BLUE_GREEN      UNIT_KIND = "blue_green"      // 蓝绿双组长期共存
	KIND_MASTER_SLAVE    UNIT_KIND = "master_slave"    // 主从 / 主备
	KIND_DOCKER_COMPOSE  UNIT_KIND = "docker_compose"
	KIND_CONTAINER_GROUP UNIT_KIND = "container_group"
	// aws / cloud
	KIND_CFN_STACK   UNIT_KIND = "cfn_stack"
	KIND_ASG         UNIT_KIND = "asg"
	KIND_ECS_SERVICE UNIT_KIND = "ecs_service"
	KIND_LAMBDA      UNIT_KIND = "lambda"
	// 未注册形态仍可入库，由适配器解释
	KIND_OPAQUE UNIT_KIND = "opaque"
)

// INSTANCE_MODEL 实例拓扑：决定 ServiceInstance 如何理解
type INSTANCE_MODEL string

func (m INSTANCE_MODEL) String() string { return string(m) }

const (
	INSTANCE_MODEL_REPLICAS  INSTANCE_MODEL = "replicas"
	INSTANCE_MODEL_MEMBERS   INSTANCE_MODEL = "members"
	INSTANCE_MODEL_SINGLETON INSTANCE_MODEL = "singleton"
	INSTANCE_MODEL_RESOURCES INSTANCE_MODEL = "resources"
)

// UNIT_STATUS 部署单元生命周期
type UNIT_STATUS string

func (s UNIT_STATUS) String() string { return string(s) }

const (
	UNIT_STATUS_ACTIVE   UNIT_STATUS = "active"
	UNIT_STATUS_DISABLED UNIT_STATUS = "disabled"
	UNIT_STATUS_DELETING UNIT_STATUS = "deleting"
)
