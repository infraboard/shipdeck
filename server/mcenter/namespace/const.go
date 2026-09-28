package namespace

const (
	DEFAULT_NS_NAME = "default"
	// SYSTEM_NS_CODE 系统空间编码，启动时自动初始化，不可删除
	SYSTEM_NS_CODE = "system"
	// SYSTEM_NS_NAME 系统空间名称（Name 字段）
	SYSTEM_NS_NAME = "系统空间"
	// GLOBAL_NS_NAME 全局角色在授权时绑定的空间占位符
	GLOBAL_NS_NAME = "*"
	// PLATFORM_BASELINE_NS_CODE 平台作业规范覆盖占用的保留编码（非租户空间，不入库 Namespace）
	PLATFORM_BASELINE_NS_CODE = "_platform"
)

// IsReservedNamespaceCode 内置空间编码（不允许用户手工创建 / 删除）
func IsReservedNamespaceCode(code string) bool {
	switch code {
	case DEFAULT_NS_NAME, SYSTEM_NS_CODE, PLATFORM_BASELINE_NS_CODE:
		return true
	default:
		return false
	}
}
