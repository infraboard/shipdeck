package artifact

import "github.com/infraboard/shipdeck/server/pkg/catalog"

// ARTIFACT_TYPE 制品类型。
type ARTIFACT_TYPE string

func (t ARTIFACT_TYPE) String() string { return string(t) }

const (
	TYPE_IMAGE   ARTIFACT_TYPE = "image"
	TYPE_PACKAGE ARTIFACT_TYPE = "package"
	TYPE_BINARY  ARTIFACT_TYPE = "binary"
	TYPE_CHART   ARTIFACT_TYPE = "chart"
	TYPE_OTHER   ARTIFACT_TYPE = "other"
)

// ARTIFACT_STATUS 制品状态。
type ARTIFACT_STATUS string

func (s ARTIFACT_STATUS) String() string { return string(s) }

const (
	STATUS_PENDING    ARTIFACT_STATUS = "pending"
	STATUS_AVAILABLE  ARTIFACT_STATUS = "available"
	STATUS_DEPRECATED ARTIFACT_STATUS = "deprecated"
	STATUS_YANKED     ARTIFACT_STATUS = "yanked"
)

// STORAGE_PRIORITY 对齐 storagegrade 字符串。
type STORAGE_PRIORITY string

func (p STORAGE_PRIORITY) String() string { return string(p) }

const (
	PRIORITY_LOW       STORAGE_PRIORITY = "low"
	PRIORITY_MEDIUM    STORAGE_PRIORITY = "medium"
	PRIORITY_HIGH      STORAGE_PRIORITY = "high"
	PRIORITY_PERMANENT STORAGE_PRIORITY = "permanent"
)

const (
	SLOT_MAIN            = "main"
	VARIANT_RELEASE      = "release"
	VARIANT_DEBUG        = "debug"
	VARIANT_COVERAGE     = "coverage"
	PLATFORM_MULTI       = "multi"
	PLATFORM_LINUX_AMD64 = "linux/amd64"
	PLATFORM_LINUX_ARM64 = "linux/arm64"
	LabelSource          = "source"
	LabelSourceManual    = "manual"
)

func ValidType(t ARTIFACT_TYPE) bool {
	switch t {
	case TYPE_IMAGE, TYPE_PACKAGE, TYPE_BINARY, TYPE_CHART, TYPE_OTHER:
		return true
	default:
		return false
	}
}

func ValidStatus(s ARTIFACT_STATUS) bool {
	switch s {
	case STATUS_PENDING, STATUS_AVAILABLE, STATUS_DEPRECATED, STATUS_YANKED:
		return true
	default:
		return false
	}
}

func ValidPriority(p STORAGE_PRIORITY) bool {
	switch p {
	case PRIORITY_LOW, PRIORITY_MEDIUM, PRIORITY_HIGH, PRIORITY_PERMANENT:
		return true
	default:
		return false
	}
}

func TypeOptions() []*catalog.Option {
	return []*catalog.Option{
		catalog.Opt(string(TYPE_IMAGE), "容器镜像"),
		catalog.Opt(string(TYPE_PACKAGE), "软件包"),
		catalog.Opt(string(TYPE_BINARY), "二进制"),
		catalog.Opt(string(TYPE_CHART), "Helm Chart"),
		catalog.Opt(string(TYPE_OTHER), "其他"),
	}
}

func StatusOptions() []*catalog.Option {
	return []*catalog.Option{
		catalog.Opt(string(STATUS_PENDING), "待就绪", catalog.Desc("推送中或缺少 digest")),
		catalog.Opt(string(STATUS_AVAILABLE), "可用"),
		catalog.Opt(string(STATUS_DEPRECATED), "已弃用", catalog.Desc("仍可回滚")),
		catalog.Opt(string(STATUS_YANKED), "已下架", catalog.Desc("不可部署")),
	}
}

func VariantOptions() []*catalog.Option {
	return []*catalog.Option{
		catalog.Opt(VARIANT_RELEASE, "正式版", catalog.Desc("默认可部署")),
		catalog.Opt(VARIANT_DEBUG, "调试版"),
		catalog.Opt(VARIANT_COVERAGE, "覆盖率版", catalog.Desc("建议不可部署")),
	}
}

func PlatformOptions() []*catalog.Option {
	return []*catalog.Option{
		catalog.Opt(PLATFORM_LINUX_AMD64, "linux/amd64"),
		catalog.Opt(PLATFORM_LINUX_ARM64, "linux/arm64"),
		catalog.Opt(PLATFORM_MULTI, "multi", catalog.Desc("OCI multi-arch index")),
	}
}

func PriorityOptions() []*catalog.Option {
	return []*catalog.Option{
		catalog.Opt(string(PRIORITY_LOW), "低"),
		catalog.Opt(string(PRIORITY_MEDIUM), "中"),
		catalog.Opt(string(PRIORITY_HIGH), "高"),
		catalog.Opt(string(PRIORITY_PERMANENT), "永久", catalog.Desc("GC 跳过")),
	}
}
