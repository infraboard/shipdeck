package environment

import (
	"fmt"
	"strings"

	"github.com/infraboard/mcube/v2/exception"
)

// NormalizeStatus 将请求/存量状态归一为规范编码。
// 兼容：deprecating → sunsetting，disabled → retired。
func NormalizeStatus(s STATUS) STATUS {
	s = STATUS(strings.ToLower(strings.TrimSpace(string(s))))
	switch s {
	case "deprecating":
		return STATUS_SUNSETTING
	case "disabled":
		return STATUS_RETIRED
	default:
		return s
	}
}

// AllowedStatusTransitions 合法下一跳（不含自身）。
// 回退边：active→setup、sunsetting→active、retired→sunsetting。
var AllowedStatusTransitions = map[STATUS][]STATUS{
	STATUS_SETUP:      {STATUS_ACTIVE, STATUS_RETIRED},
	STATUS_ACTIVE:     {STATUS_SUNSETTING, STATUS_SETUP},
	STATUS_SUNSETTING: {STATUS_ACTIVE, STATUS_RETIRED},
	STATUS_RETIRED:    {STATUS_SUNSETTING, STATUS_ARCHIVED},
	STATUS_ARCHIVED:   {},
}

// CanTransitionStatus 是否允许 from → to（同状态视为允许）。
func CanTransitionStatus(from, to STATUS) bool {
	from = NormalizeStatus(from)
	to = NormalizeStatus(to)
	if from == "" || to == "" {
		return false
	}
	if from == to {
		return true
	}
	for _, next := range AllowedStatusTransitions[from] {
		if next == to {
			return true
		}
	}
	return false
}

// ValidateStatusTransition 校验状态转移及进入目标态的必填约束。
func ValidateStatusTransition(from, to STATUS, spec *UpdateEnvironmentSpec) error {
	from = NormalizeStatus(from)
	to = NormalizeStatus(to)
	if to == "" {
		return nil
	}
	if from == "" {
		from = STATUS_SETUP
	}
	if !isValidStatus(to) {
		return exception.NewBadRequest("status 无效，可选: setup/active/sunsetting/retired/archived")
	}
	if !CanTransitionStatus(from, to) {
		return exception.NewBadRequest(
			"非法状态转移: %s → %s（合法路径: setup→active→sunsetting→retired→archived，详见生命周期文档）",
			from, to,
		)
	}
	if from == to {
		// 同态更新：若仍处于 sunsetting，保持公告完整
		if to == STATUS_SUNSETTING {
			return requireSunsettingFields(spec)
		}
		if to == STATUS_ARCHIVED {
			return requireArchivedRelease(spec)
		}
		return nil
	}

	switch to {
	case STATUS_SUNSETTING:
		return requireSunsettingFields(spec)
	case STATUS_ARCHIVED:
		return requireArchivedRelease(spec)
	default:
		return nil
	}
}

func requireSunsettingFields(spec *UpdateEnvironmentSpec) error {
	if spec == nil {
		return exception.NewBadRequest("即将关闭状态必须填写关闭公告与建议迁移环境")
	}
	if strings.TrimSpace(spec.DeprecationNotice) == "" {
		return exception.NewBadRequest("即将关闭状态必须填写关闭公告 (deprecation_notice，Markdown)")
	}
	if strings.TrimSpace(spec.MigrateTo) == "" {
		return exception.NewBadRequest("即将关闭状态必须指定建议迁移环境 (migrate_to)")
	}
	if spec.DeprecationPolicy == "" {
		spec.DeprecationPolicy = DEPRECATION_WARN
	}
	return nil
}

func requireArchivedRelease(spec *UpdateEnvironmentSpec) error {
	if spec == nil {
		return exception.NewBadRequest("归档前须确认资源已释放 (resource_release_status=released|external)")
	}
	st := NormalizeResourceRelease(spec.ResourceReleaseStatus)
	if st != RELEASE_RELEASED && st != RELEASE_EXTERNAL {
		return exception.NewBadRequest(
			"归档前须将 resource_release_status 设为 released（已释放）或 external（平台不托管），表示资源已回收完毕",
		)
	}
	return nil
}

// StatusLabel 中文文案（日志/错误信息）。
func StatusLabel(s STATUS) string {
	switch NormalizeStatus(s) {
	case STATUS_SETUP:
		return "筹备中"
	case STATUS_ACTIVE:
		return "可用"
	case STATUS_SUNSETTING:
		return "即将关闭"
	case STATUS_RETIRED:
		return "已关闭"
	case STATUS_ARCHIVED:
		return "已归档"
	default:
		return string(s)
	}
}

// DescribeTransition 人类可读转移说明。
func DescribeTransition(from, to STATUS) string {
	return fmt.Sprintf("%s(%s) → %s(%s)", StatusLabel(from), from, StatusLabel(to), to)
}
