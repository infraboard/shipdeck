package agent

import (
	"fmt"
	"strings"
)

const (
	// STAUTS_NOT_READY is the unknown status
	// 未就绪, 未安装
	STAUTS_NOT_READY STATUS = iota
	// StatusOnline is the online status
	// 在线
	STATUS_ONLINE
	// StatusOffline is the offline status
	// 离线
	STATUS_OFFLINE
)

var (
	StringToStatus = map[string]STATUS{
		"NOT_READY": STAUTS_NOT_READY,
		"ONLINE":    STATUS_ONLINE,
		"OFFLINE":   STATUS_OFFLINE,
	}
	StatusToString = map[STATUS]string{
		STAUTS_NOT_READY: "NOT_READY",
		STATUS_ONLINE:    "ONLINE",
		STATUS_OFFLINE:   "OFFLINE",
	}
)

type STATUS int

func (t *STATUS) UnmarshalJSON(data []byte) error {
	// 去除JSON字符串的引号
	str := strings.Trim(string(data), `"`)
	if typ, ok := StringToStatus[str]; ok {
		*t = typ
		return nil
	}
	return fmt.Errorf("unknown deploy type: %s", str)
}

func (t STATUS) MarshalJSON() ([]byte, error) {
	if str, ok := StatusToString[t]; ok {
		return []byte(`"` + str + `"`), nil
	}
	return nil, fmt.Errorf("unknown deploy type: %d", t)
}

// ParseSTATUSFromString 从字符串解析 STATUS
func ParseSTATUSFromString(s string) STATUS {
	if status, ok := StringToStatus[strings.ToUpper(s)]; ok {
		return status
	}
	return STAUTS_NOT_READY
}

type DESCRIBE_BY int

const (
	DESCRIBE_BY_ID DESCRIBE_BY = iota
	DESCRIBE_BY_NAME
)
