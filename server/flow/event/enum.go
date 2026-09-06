package event

import "github.com/infraboard/shipdeck/server/flow/storagegrade"

// StoragePriority 事件存储等级（兼容别名，定义见 storagegrade）。
type StoragePriority = storagegrade.StoragePriority

const (
	StoragePriorityLow       = storagegrade.StoragePriorityLow
	StoragePriorityMedium    = storagegrade.StoragePriorityMedium
	StoragePriorityHigh      = storagegrade.StoragePriorityHigh
	StoragePriorityPermanent = storagegrade.StoragePriorityPermanent
)

type ORDER_BY string

const (
	ORDER_BY_DESC ORDER_BY = "DESC"
	ORDER_BY_ASC  ORDER_BY = "ASC"
)
