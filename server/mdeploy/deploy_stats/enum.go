package deploystats

type WINDOW string

func (s WINDOW) String() string { return string(s) }

const (
	WINDOW_1D      WINDOW = "1d"
	WINDOW_7D      WINDOW = "7d"
	WINDOW_30D     WINDOW = "30d"
	WINDOW_90D     WINDOW = "90d"
	WINDOW_DEFAULT        = WINDOW_30D
)

func ParseWindow(raw string) WINDOW {
	switch WINDOW(raw) {
	case WINDOW_1D, WINDOW_7D, WINDOW_30D, WINDOW_90D:
		return WINDOW(raw)
	default:
		return WINDOW_DEFAULT
	}
}

func (s WINDOW) Days() int {
	switch s {
	case WINDOW_1D:
		return 1
	case WINDOW_7D:
		return 7
	case WINDOW_90D:
		return 90
	default:
		return 30
	}
}

type SORT string

func (s SORT) String() string { return string(s) }

const (
	SORT_DEPLOYS  SORT = "deploys"
	SORT_FAIL     SORT = "fail"
	SORT_ROLLBACK SORT = "rollback_rate"
	SORT_UNITS    SORT = "units"
	SORT_IDLE     SORT = "idle"
	SORT_DEFAULT       = SORT_DEPLOYS
)

func ParseSort(raw string) SORT {
	switch SORT(raw) {
	case SORT_DEPLOYS, SORT_FAIL, SORT_ROLLBACK, SORT_UNITS, SORT_IDLE:
		return SORT(raw)
	default:
		return SORT_DEFAULT
	}
}

type HEALTH string

func (s HEALTH) String() string { return string(s) }

const (
	HEALTH_ABNORMAL HEALTH = "abnormal"
	HEALTH_BUSY     HEALTH = "busy"
	HEALTH_STEADY   HEALTH = "steady"
)
