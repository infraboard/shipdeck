package storagegrade

import (
	"fmt"
	"strings"
)

// StoragePriority 控制历史数据保留策略：数值越高越不易被清理。
type StoragePriority int16

const (
	StoragePriorityLow StoragePriority = iota
	StoragePriorityMedium
	StoragePriorityHigh
	StoragePriorityPermanent
)

func Normalize(p StoragePriority) StoragePriority {
	switch p {
	case StoragePriorityLow, StoragePriorityMedium, StoragePriorityHigh, StoragePriorityPermanent:
		return p
	default:
		return StoragePriorityMedium
	}
}

func (p StoragePriority) String() string {
	switch Normalize(p) {
	case StoragePriorityLow:
		return "low"
	case StoragePriorityMedium:
		return "medium"
	case StoragePriorityHigh:
		return "high"
	case StoragePriorityPermanent:
		return "permanent"
	default:
		return "medium"
	}
}

func Parse(s string) (StoragePriority, error) {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "", "medium":
		return StoragePriorityMedium, nil
	case "low":
		return StoragePriorityLow, nil
	case "high":
		return StoragePriorityHigh, nil
	case "permanent":
		return StoragePriorityPermanent, nil
	default:
		return 0, fmt.Errorf("invalid storage_priority: %s", s)
	}
}

func (p StoragePriority) Validate() error {
	switch Normalize(p) {
	case StoragePriorityLow, StoragePriorityMedium, StoragePriorityHigh, StoragePriorityPermanent:
		return nil
	default:
		return fmt.Errorf("invalid storage_priority: %d", p)
	}
}

// PurgeablePriorities 可被时间清理的等级（不含 Permanent）。
func PurgeablePriorities() []StoragePriority {
	return []StoragePriority{StoragePriorityLow, StoragePriorityMedium, StoragePriorityHigh}
}
