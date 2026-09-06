package deployspec

import (
	"github.com/infraboard/shipdeck/server/pkg/catalog"
)

// DEPLOY_MODE 对齐创建页四卡（非裸 platform）。
type DEPLOY_MODE string

func (m DEPLOY_MODE) String() string { return string(m) }

const (
	MODE_K8S       DEPLOY_MODE = "k8s"
	MODE_VM        DEPLOY_MODE = "vm"
	MODE_LAMBDA    DEPLOY_MODE = "lambda"
	MODE_AWS_STACK DEPLOY_MODE = "aws_stack"
)

// PROFILE 资源画像类型（行业 workload 特征）。
type PROFILE string

func (p PROFILE) String() string { return string(p) }

const (
	PROFILE_GENERAL PROFILE = "general"
	PROFILE_CPU     PROFILE = "cpu"
	PROFILE_MEMORY  PROFILE = "memory"
	PROFILE_IO      PROFILE = "io"
	PROFILE_CUSTOM  PROFILE = "custom"
)

// SIZE 规格尺码（T-shirt sizing，行业常用）。
type SIZE string

func (s SIZE) String() string { return string(s) }

const (
	SIZE_TINY   SIZE = "tiny"   // 超小
	SIZE_SMALL  SIZE = "small"  // 小
	SIZE_MEDIUM SIZE = "medium" // 中
	SIZE_LARGE  SIZE = "large"  // 大
	SIZE_XLARGE SIZE = "xlarge" // 超大
)

func ModeOptions() []*catalog.Option {
	return []*catalog.Option{
		catalog.Opt(string(MODE_K8S), "K8s 部署", catalog.Desc("容器工作负载资源")),
		catalog.Opt(string(MODE_VM), "虚拟机部署", catalog.Desc("主机 / 实例组资源")),
		catalog.Opt(string(MODE_LAMBDA), "Lambda 部署", catalog.Desc("函数内存与超时")),
		catalog.Opt(string(MODE_AWS_STACK), "AWS Stack", catalog.Desc("栈资源提示")),
	}
}

func ProfileOptions() []*catalog.Option {
	return []*catalog.Option{
		catalog.Opt(string(PROFILE_GENERAL), "通用", catalog.Desc("均衡配比，适合大多数业务服务")),
		catalog.Opt(string(PROFILE_CPU), "CPU 型", catalog.Desc("计算密集：编解码、批处理、高并发计算")),
		catalog.Opt(string(PROFILE_MEMORY), "内存型", catalog.Desc("内存密集：JVM、缓存、大数据内存计算")),
		catalog.Opt(string(PROFILE_IO), "IO 型", catalog.Desc("存储/吞吐密集：日志、文件、本地缓存盘")),
		catalog.Opt(string(PROFILE_CUSTOM), "自定义", catalog.Desc("导入后自拟名称")),
	}
}

func SizeOptions() []*catalog.Option {
	return []*catalog.Option{
		catalog.Opt(string(SIZE_TINY), "超小", catalog.Desc("边车/探测/极轻量；成本体感最低")),
		catalog.Opt(string(SIZE_SMALL), "小", catalog.Desc("轻量 API / 低流量服务")),
		catalog.Opt(string(SIZE_MEDIUM), "中", catalog.Desc("常规业务默认档；成本基准")),
		catalog.Opt(string(SIZE_LARGE), "大", catalog.Desc("中高负载；成本约为中档约 2×")),
		catalog.Opt(string(SIZE_XLARGE), "超大", catalog.Desc("高峰/核心链路；成本约为中档约 4×")),
	}
}

func ValidMode(m DEPLOY_MODE) bool {
	switch m {
	case MODE_K8S, MODE_VM, MODE_LAMBDA, MODE_AWS_STACK:
		return true
	default:
		return false
	}
}

func ValidProfile(p PROFILE) bool {
	switch p {
	case PROFILE_GENERAL, PROFILE_CPU, PROFILE_MEMORY, PROFILE_IO, PROFILE_CUSTOM:
		return true
	default:
		return false
	}
}

func ValidSize(s SIZE) bool {
	switch s {
	case SIZE_TINY, SIZE_SMALL, SIZE_MEDIUM, SIZE_LARGE, SIZE_XLARGE, "":
		return true
	default:
		return false
	}
}

func BuiltinProfiles() []PROFILE {
	return []PROFILE{PROFILE_GENERAL, PROFILE_CPU, PROFILE_MEMORY, PROFILE_IO}
}

func BuiltinSizes() []SIZE {
	return []SIZE{SIZE_TINY, SIZE_SMALL, SIZE_MEDIUM, SIZE_LARGE, SIZE_XLARGE}
}

// CostIndexBySize 相对成本指数：中档=4，便于对比「选大一档大概贵多少」。
func CostIndexBySize(s SIZE) int {
	switch s {
	case SIZE_TINY:
		return 1
	case SIZE_SMALL:
		return 2
	case SIZE_MEDIUM:
		return 4
	case SIZE_LARGE:
		return 8
	case SIZE_XLARGE:
		return 16
	default:
		return 4
	}
}
