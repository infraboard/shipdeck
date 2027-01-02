package artifact

import "github.com/infraboard/shipdeck/server/pkg/catalog"

// ARTIFACT_TYPE 制品类型。
type ARTIFACT_TYPE string

// String 返回 E 的可读 JSON 表示，用于日志和调试。
func (t ARTIFACT_TYPE) String() string { return string(t) }

const (
	// TYPE_IMAGE 表示镜像制品。
	TYPE_IMAGE ARTIFACT_TYPE = "image"
	// TYPE_PACKAGE 表示包制品。
	TYPE_PACKAGE ARTIFACT_TYPE = "package"
	// TYPE_BINARY 表示二进制制品。
	TYPE_BINARY ARTIFACT_TYPE = "binary"
	// TYPE_CHART 表示 Helm chart 制品。
	TYPE_CHART ARTIFACT_TYPE = "chart"
	// TYPE_OTHER 表示其它制品类型。
	TYPE_OTHER ARTIFACT_TYPE = "other"
)

// ARTIFACT_STATUS 制品状态。
type ARTIFACT_STATUS string

// String 返回 S 的可读 JSON 表示，用于日志和调试。
func (s ARTIFACT_STATUS) String() string { return string(s) }

const (
	// STATUS_PENDING 表示制品待可用（尚未完成登记/校验）。
	STATUS_PENDING ARTIFACT_STATUS = "pending"
	// STATUS_AVAILABLE 表示制品可用。
	STATUS_AVAILABLE ARTIFACT_STATUS = "available"
	// STATUS_DEPRECATED 表示制品已弃用但仍保留。
	STATUS_DEPRECATED ARTIFACT_STATUS = "deprecated"
	// STATUS_YANKED 表示制品已下架。
	STATUS_YANKED ARTIFACT_STATUS = "yanked"
)

// STORAGE_PRIORITY 对齐 storagegrade 字符串。
type STORAGE_PRIORITY string

// String 返回 Y 的可读 JSON 表示，用于日志和调试。
func (p STORAGE_PRIORITY) String() string { return string(p) }

const (
	// PRIORITY_LOW 表示低存储保留优先级。
	PRIORITY_LOW STORAGE_PRIORITY = "low"
	// PRIORITY_MEDIUM 表示中存储保留优先级。
	PRIORITY_MEDIUM STORAGE_PRIORITY = "medium"
	// PRIORITY_HIGH 表示高存储保留优先级。
	PRIORITY_HIGH STORAGE_PRIORITY = "high"
	// PRIORITY_PERMANENT 表示永久存储保留优先级。
	PRIORITY_PERMANENT STORAGE_PRIORITY = "permanent"
)

const (
	// SLOT_MAIN 是默认制品槽位。
	SLOT_MAIN = "main"
	// VARIANT_RELEASE 是默认发布变体。
	VARIANT_RELEASE = "release"
	// VARIANT_DEBUG 是调试变体。
	VARIANT_DEBUG = "debug"
	// VARIANT_COVERAGE 是覆盖率变体。
	VARIANT_COVERAGE = "coverage"
	// PLATFORM_MULTI 表示多架构平台。
	PLATFORM_MULTI = "multi"
	// PLATFORM_LINUX_AMD64 表示 linux/amd64 平台。
	PLATFORM_LINUX_AMD64 = "linux/amd64"
	// PLATFORM_LINUX_ARM64 表示 linux/arm64 平台。
	PLATFORM_LINUX_ARM64 = "linux/arm64"
	// LabelSource 是制品来源标签键。
	LabelSource = "source"
	// LabelSourceManual 表示手工补录来源。
	LabelSourceManual = "manual"
)

// ValidType 判断制品类型是否合法。
func ValidType(t ARTIFACT_TYPE) bool {
	switch t {
	case TYPE_IMAGE, TYPE_PACKAGE, TYPE_BINARY, TYPE_CHART, TYPE_OTHER:
		return true
	default:
		return false
	}
}

// ValidStatus 判断制品状态是否合法。
func ValidStatus(s ARTIFACT_STATUS) bool {
	switch s {
	case STATUS_PENDING, STATUS_AVAILABLE, STATUS_DEPRECATED, STATUS_YANKED:
		return true
	default:
		return false
	}
}

// ValidPriority 判断存储优先级是否合法。
func ValidPriority(p STORAGE_PRIORITY) bool {
	switch p {
	case PRIORITY_LOW, PRIORITY_MEDIUM, PRIORITY_HIGH, PRIORITY_PERMANENT:
		return true
	default:
		return false
	}
}

// TypeOptions 返回制品类型的字典选项。
func TypeOptions() []*catalog.Option {
	return []*catalog.Option{
		catalog.Opt(string(TYPE_IMAGE), "容器镜像"),
		catalog.Opt(string(TYPE_PACKAGE), "软件包"),
		catalog.Opt(string(TYPE_BINARY), "二进制"),
		catalog.Opt(string(TYPE_CHART), "Helm Chart"),
		catalog.Opt(string(TYPE_OTHER), "其他"),
	}
}

// StatusOptions 返回制品状态的字典选项。
func StatusOptions() []*catalog.Option {
	return []*catalog.Option{
		catalog.Opt(string(STATUS_PENDING), "待就绪", catalog.Desc("推送中或缺少 digest")),
		catalog.Opt(string(STATUS_AVAILABLE), "可用"),
		catalog.Opt(string(STATUS_DEPRECATED), "已弃用", catalog.Desc("仍可回滚")),
		catalog.Opt(string(STATUS_YANKED), "已下架", catalog.Desc("不可部署")),
	}
}

// VariantOptions 返回制品变体的字典选项。
func VariantOptions() []*catalog.Option {
	return []*catalog.Option{
		catalog.Opt(VARIANT_RELEASE, "正式版", catalog.Desc("默认可部署")),
		catalog.Opt(VARIANT_DEBUG, "调试版"),
		catalog.Opt(VARIANT_COVERAGE, "覆盖率版", catalog.Desc("建议不可部署")),
	}
}

// PlatformOptions 返回平台架构的字典选项。
func PlatformOptions() []*catalog.Option {
	return []*catalog.Option{
		catalog.Opt(PLATFORM_LINUX_AMD64, "linux/amd64"),
		catalog.Opt(PLATFORM_LINUX_ARM64, "linux/arm64"),
		catalog.Opt(PLATFORM_MULTI, "multi", catalog.Desc("OCI multi-arch index")),
	}
}

// PriorityOptions 返回存储优先级的字典选项。
func PriorityOptions() []*catalog.Option {
	return []*catalog.Option{
		catalog.Opt(string(PRIORITY_LOW), "低"),
		catalog.Opt(string(PRIORITY_MEDIUM), "中"),
		catalog.Opt(string(PRIORITY_HIGH), "高"),
		catalog.Opt(string(PRIORITY_PERMANENT), "永久", catalog.Desc("GC 跳过")),
	}
}
