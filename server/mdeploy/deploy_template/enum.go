package deploytemplate

import (
	deployunit "github.com/infraboard/shipdeck/server/mdeploy/deploy_unit"
	"github.com/infraboard/shipdeck/server/pkg/catalog"
)

// 复用部署单元的平台 / 形态枚举，保证与创建页下拉一致。
type PLATFORM = deployunit.PLATFORM
type UNIT_KIND = deployunit.UNIT_KIND

const (
	PLATFORM_K8S = deployunit.PLATFORM_K8S
	PLATFORM_VM  = deployunit.PLATFORM_VM
	PLATFORM_AWS = deployunit.PLATFORM_AWS
)

// SCOPE 模版作用域（由 language / tech_stack 推导）
type SCOPE string

func (s SCOPE) String() string { return string(s) }

const (
	SCOPE_ENVIRONMENT_DEFAULT SCOPE = "environment_default" // 所有语言 · 所有技术栈
	SCOPE_LANGUAGE            SCOPE = "language"            // 指定语言 · 该语言全部技术栈
	SCOPE_TECH_STACK          SCOPE = "tech_stack"          // 指定语言 · 指定技术栈
)

// CONTENT_FORMAT 正文格式
type CONTENT_FORMAT string

func (f CONTENT_FORMAT) String() string { return string(f) }

const (
	CONTENT_YAML_GOTMPL CONTENT_FORMAT = "yaml_gotmpl"
	CONTENT_JSON_GOTMPL CONTENT_FORMAT = "json_gotmpl"
	CONTENT_RAW_YAML    CONTENT_FORMAT = "raw_yaml"
)

func PlatformOptions() []*catalog.Option {
	return []*catalog.Option{
		catalog.Opt(string(PLATFORM_K8S), "Kubernetes", catalog.Desc("容器编排")),
		catalog.Opt(string(PLATFORM_VM), "虚拟机", catalog.Desc("主机 / 实例组投放")),
		catalog.Opt(string(PLATFORM_AWS), "AWS", catalog.Desc("云原生工作负载")),
	}
}

func KindOptions(platform PLATFORM) []*catalog.Option {
	switch platform {
	case PLATFORM_K8S:
		return []*catalog.Option{
			catalog.Opt(string(deployunit.KIND_DEPLOYMENT), "Deployment"),
			catalog.Opt(string(deployunit.KIND_STATEFULSET), "StatefulSet"),
			catalog.Opt(string(deployunit.KIND_DAEMONSET), "DaemonSet"),
			catalog.Opt(string(deployunit.KIND_JOB), "Job"),
			catalog.Opt(string(deployunit.KIND_CRONJOB), "CronJob"),
		}
	case PLATFORM_VM:
		return []*catalog.Option{
			catalog.Opt(string(deployunit.KIND_INSTANCE_GROUP), "实例组"),
			catalog.Opt(string(deployunit.KIND_SINGLE_HOST), "单主机"),
			catalog.Opt(string(deployunit.KIND_BLUE_GREEN), "蓝绿双组", catalog.Desc("长期蓝/绿两组共存")),
			catalog.Opt(string(deployunit.KIND_MASTER_SLAVE), "主从 / 主备"),
			catalog.Opt(string(deployunit.KIND_DOCKER_COMPOSE), "Docker Compose"),
			catalog.Opt(string(deployunit.KIND_CONTAINER_GROUP), "容器组"),
		}
	case PLATFORM_AWS:
		return []*catalog.Option{
			catalog.Opt(string(deployunit.KIND_LAMBDA), "Lambda"),
			catalog.Opt(string(deployunit.KIND_CFN_STACK), "CloudFormation"),
			catalog.Opt(string(deployunit.KIND_ASG), "Auto Scaling Group"),
			catalog.Opt(string(deployunit.KIND_ECS_SERVICE), "ECS Service"),
		}
	default:
		return nil
	}
}

func AllKindOptions() []*catalog.Option {
	out := []*catalog.Option{}
	for _, p := range []PLATFORM{PLATFORM_K8S, PLATFORM_VM, PLATFORM_AWS} {
		for _, o := range KindOptions(p) {
			if o != nil {
				cp := *o
				cp.Group = string(p)
				out = append(out, &cp)
			}
		}
	}
	return out
}

func ScopeOptions() []*catalog.Option {
	return []*catalog.Option{
		catalog.Opt(string(SCOPE_ENVIRONMENT_DEFAULT), "环境默认", catalog.Desc("所有语言 · 所有技术栈；同形态仅一条")),
		catalog.Opt(string(SCOPE_LANGUAGE), "语言级", catalog.Desc("指定语言下全部技术栈")),
		catalog.Opt(string(SCOPE_TECH_STACK), "技术栈专用", catalog.Desc("按服务 language + tech_stack 精确匹配")),
	}
}

func ContentFormatOptions() []*catalog.Option {
	return []*catalog.Option{
		catalog.Opt(string(CONTENT_YAML_GOTMPL), "YAML + Go Template"),
		catalog.Opt(string(CONTENT_JSON_GOTMPL), "JSON + Go Template"),
		catalog.Opt(string(CONTENT_RAW_YAML), "纯 YAML（不渲染）"),
	}
}
