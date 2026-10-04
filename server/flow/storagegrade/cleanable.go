package storagegrade

import (
	"context"
	"sync"
	"time"
)

// StockCutoffs 各可清理等级的过期时间点。零值表示该等级不按时间清理。
type StockCutoffs struct {
	Low    time.Time
	Medium time.Time
	High   time.Time
}

// PriorityCount 某一存储等级的现存与已过期数量。已过期口径与 PurgeBatch 相同。
type PriorityCount struct {
	Priority StoragePriority
	Total    int64
	Expired  int64
}

// Cleanable 可按存储等级批量清理的资源。
type Cleanable interface {
	ResourceKind() string
	PurgeBatch(ctx context.Context, priority StoragePriority, olderThan time.Time, limit int) (int64, error)
	// Stock 按等级统计现存与已过期。已过期必须沿用 PurgeBatch 的过滤（结束状态、时间列）。
	Stock(ctx context.Context, cutoffs StockCutoffs) ([]PriorityCount, error)
}

var (
	regMu      sync.RWMutex
	cleanables []Cleanable
)

// RegisterCleanable 注册清理实现（各业务 Init 中调用）。
func RegisterCleanable(c Cleanable) {
	if c == nil {
		return
	}
	regMu.Lock()
	defer regMu.Unlock()
	cleanables = append(cleanables, c)
}

// ListCleanables 返回当前注册的清理器快照。
func ListCleanables() []Cleanable {
	regMu.RLock()
	defer regMu.RUnlock()
	out := make([]Cleanable, len(cleanables))
	copy(out, cleanables)
	return out
}

// RetentionLevel 单等级保留配置。
type RetentionLevel struct {
	RetentionDays int `json:"retention_days" description:"保留天数"` // -1 不按时间清；>=0 保留天数
}

// RetentionConfig 全局存储等级清理配置。
type RetentionConfig struct {
	Low        RetentionLevel `json:"low" description:"low"`
	Medium     RetentionLevel `json:"medium" description:"medium"`
	High       RetentionLevel `json:"high" description:"high"`
	Permanent  RetentionLevel `json:"permanent" description:"permanent"`
	PurgeCron  string         `json:"purge_cron" description:"purge cron"`
	PurgeBatch int            `json:"purge_batch" description:"purge batch"`
}

const ConfigKeyStorageRetention = "storage.retention"

func DefaultRetentionConfig() RetentionConfig {
	return RetentionConfig{
		Low:        RetentionLevel{RetentionDays: 7},
		Medium:     RetentionLevel{RetentionDays: 30},
		High:       RetentionLevel{RetentionDays: 180},
		Permanent:  RetentionLevel{RetentionDays: -1},
		PurgeCron:  "@every 6h",
		PurgeBatch: 5000,
	}
}

func (c *RetentionConfig) Normalize() {
	if c == nil {
		return
	}
	d := DefaultRetentionConfig()
	if c.PurgeCron == "" {
		c.PurgeCron = d.PurgeCron
	}
	if c.PurgeBatch <= 0 {
		c.PurgeBatch = d.PurgeBatch
	}
	if c.Permanent.RetentionDays == 0 {
		c.Permanent.RetentionDays = -1
	}
}

func (c RetentionConfig) DaysFor(p StoragePriority) int {
	c.Normalize()
	switch Normalize(p) {
	case StoragePriorityLow:
		return c.Low.RetentionDays
	case StoragePriorityMedium:
		return c.Medium.RetentionDays
	case StoragePriorityHigh:
		return c.High.RetentionDays
	default:
		return -1
	}
}

// RetentionProvider 由 sysconfig 注入，供 worker 读取最新配置。
type RetentionProvider interface {
	GetStorageRetention(ctx context.Context) (*RetentionConfig, error)
}

var retentionProvider RetentionProvider

// SetRetentionProvider 设置配置提供者（sysconfig Init 调用）。
func SetRetentionProvider(p RetentionProvider) {
	retentionProvider = p
}

func GetRetentionProvider() RetentionProvider {
	return retentionProvider
}

// ResolveConfig 优先从 Provider 取配置，失败则用默认。
func ResolveConfig(ctx context.Context) RetentionConfig {
	if retentionProvider != nil {
		if cfg, err := retentionProvider.GetStorageRetention(ctx); err == nil && cfg != nil {
			cfg.Normalize()
			return *cfg
		}
	}
	return DefaultRetentionConfig()
}
