package application

type APP_STATUS string

func (s APP_STATUS) String() string {
	return string(s)
}

const (
	STATUS_ACTIVE   APP_STATUS = "active"
	STATUS_DISABLED APP_STATUS = "disabled"
)

// SERVICE_CRITICALITY 服务业务关键级（制品质量门禁分档键）。
type SERVICE_CRITICALITY string

func (c SERVICE_CRITICALITY) String() string {
	return string(c)
}

const (
	CRITICALITY_CRITICAL SERVICE_CRITICALITY = "critical"
	CRITICALITY_HIGH     SERVICE_CRITICALITY = "high"
	CRITICALITY_MEDIUM   SERVICE_CRITICALITY = "medium"
	CRITICALITY_LOW      SERVICE_CRITICALITY = "low"
)

func ValidCriticality(v string) bool {
	switch SERVICE_CRITICALITY(v) {
	case CRITICALITY_CRITICAL, CRITICALITY_HIGH, CRITICALITY_MEDIUM, CRITICALITY_LOW:
		return true
	default:
		return false
	}
}
