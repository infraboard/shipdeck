package airesource

import (
	"strings"

	"github.com/infraboard/mcube/v2/exception"
)

// IsSafetyFloor 全员底线：standard × all × default。空间不能删、不能停用，只能追加条款。
func IsSafetyFloor(kind, audience, logicalName string) bool {
	name := strings.TrimSpace(logicalName)
	if name == "" {
		name = LogicalNameDefault
	}
	return strings.TrimSpace(kind) == KindStandard &&
		strings.TrimSpace(audience) == AudienceAll &&
		name == LogicalNameDefault
}

func SafetyFloorNeedles() []string {
	return []string{"API Key", "门禁", "审批"}
}

func AssertSafetyFloorBody(body string) error {
	for _, n := range SafetyFloorNeedles() {
		if !strings.Contains(body, n) {
			return exception.NewBadRequest("全员底线只能追加，不能删掉「%s」等安全条款", n)
		}
	}
	return nil
}

func AssertSafetyFloorWrite(kind, audience, logicalName, body string, enabled *bool) error {
	if !IsSafetyFloor(kind, audience, logicalName) {
		return nil
	}
	if enabled != nil && !*enabled {
		return exception.NewBadRequest("全员底线不能停用")
	}
	return AssertSafetyFloorBody(body)
}
