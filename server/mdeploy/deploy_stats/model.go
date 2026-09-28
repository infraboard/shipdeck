package deploystats

import "time"

// DailyFact 已封账日的部署计数。粒度：(stat_date, environment_id, namespace, app_id, service_id)
type DailyFact struct {
	StatDate      string `json:"stat_date" gorm:"column:stat_date;type:date;primaryKey"`
	EnvironmentId string `json:"environment_id" gorm:"column:environment_id;type:varchar(64);primaryKey;index:idx_ds_env_date,priority:1;index:idx_ds_ns_env_date,priority:2"`
	Namespace     string `json:"namespace" gorm:"column:namespace;type:varchar(100);primaryKey;index:idx_ds_ns_date,priority:1;index:idx_ds_ns_env_date,priority:1"`
	AppId         string `json:"app_id" gorm:"column:app_id;type:varchar(64);primaryKey"`
	ServiceId     string `json:"service_id" gorm:"column:service_id;type:varchar(64);primaryKey"`

	ForwardTerminal int64 `json:"forward_terminal" gorm:"column:forward_terminal"`
	Success         int64 `json:"success" gorm:"column:success"`
	Failed          int64 `json:"failed" gorm:"column:failed"`
	Cancelled       int64 `json:"cancelled" gorm:"column:cancelled"`

	RollbackTerminal  int64 `json:"rollback_terminal" gorm:"column:rollback_terminal"`
	RollbackSuccess   int64 `json:"rollback_success" gorm:"column:rollback_success"`
	RollbackFailed    int64 `json:"rollback_failed" gorm:"column:rollback_failed"`
	RollbackCancelled int64 `json:"rollback_cancelled" gorm:"column:rollback_cancelled"`
	ChangeFail        int64 `json:"change_fail" gorm:"column:change_fail"`
}

func (DailyFact) TableName() string { return "mdeploy_deploy_stat_daily" }

func (d DailyFact) IndexDate() string { return d.StatDate }

func (d *DailyFact) toCounters() Counters {
	if d == nil {
		return Counters{}
	}
	return Counters{
		ForwardTerminal:   d.ForwardTerminal,
		Success:           d.Success,
		Failed:            d.Failed,
		Cancelled:         d.Cancelled,
		RollbackTerminal:  d.RollbackTerminal,
		RollbackSuccess:   d.RollbackSuccess,
		RollbackFailed:    d.RollbackFailed,
		RollbackCancelled: d.RollbackCancelled,
		ChangeFail:        d.ChangeFail,
	}
}

// OccupancyDaily 已封账日的环境占用快照。粒度：(stat_date, environment_id, namespace)
type OccupancyDaily struct {
	StatDate      string `json:"stat_date" gorm:"column:stat_date;type:date;primaryKey"`
	EnvironmentId string `json:"environment_id" gorm:"column:environment_id;type:varchar(64);primaryKey;index:idx_occ_env_date,priority:1"`
	Namespace     string `json:"namespace" gorm:"column:namespace;type:varchar(100);primaryKey"`

	UnitCount      int64 `json:"unit_count" gorm:"column:unit_count"`
	ServiceCount   int64 `json:"service_count" gorm:"column:service_count"`
	AppCount       int64 `json:"app_count" gorm:"column:app_count"`
	UnhealthyCount int64 `json:"unhealthy_count" gorm:"column:unhealthy_count"`
	IdleCount      int64 `json:"idle_count" gorm:"column:idle_count"`
}

func (OccupancyDaily) TableName() string { return "mdeploy_env_occupancy_daily" }

// Counters 聚合计数（日表行 / 热查询 / 窗口合计共用）。
type Counters struct {
	ForwardTerminal   int64 `json:"forward_terminal"`
	Success           int64 `json:"success"`
	Failed            int64 `json:"failed"`
	Cancelled         int64 `json:"cancelled"`
	RollbackTerminal  int64 `json:"rollback_terminal"`
	RollbackSuccess   int64 `json:"rollback_success"`
	RollbackFailed    int64 `json:"rollback_failed"`
	RollbackCancelled int64 `json:"rollback_cancelled"`
	ChangeFail        int64 `json:"change_fail"`
	InFlight          int64 `json:"in_flight,omitempty"`
}

func (c Counters) Add(o Counters) Counters {
	c.ForwardTerminal += o.ForwardTerminal
	c.Success += o.Success
	c.Failed += o.Failed
	c.Cancelled += o.Cancelled
	c.RollbackTerminal += o.RollbackTerminal
	c.RollbackSuccess += o.RollbackSuccess
	c.RollbackFailed += o.RollbackFailed
	c.RollbackCancelled += o.RollbackCancelled
	c.ChangeFail += o.ChangeFail
	c.InFlight += o.InFlight
	return c
}

func (c Counters) judged() int64 { return c.Success + c.Failed }

func rate(num, den int64) *float64 {
	if den <= 0 {
		return nil
	}
	v := float64(num) / float64(den)
	return &v
}

func (c Counters) SuccessRate() *float64 { return rate(c.Success, c.judged()) }
func (c Counters) FailRate() *float64    { return rate(c.Failed, c.judged()) }
func (c Counters) RollbackRate() *float64 {
	return rate(c.RollbackSuccess, c.Success)
}
func (c Counters) ChangeFailRate() *float64 { return rate(c.ChangeFail, c.Success) }

func (c Counters) Summary() Summary {
	return Summary{
		Counters:       c,
		SuccessRate:    c.SuccessRate(),
		FailRate:       c.FailRate(),
		RollbackRate:   c.RollbackRate(),
		ChangeFailRate: c.ChangeFailRate(),
	}
}

type Summary struct {
	Counters
	SuccessRate    *float64 `json:"success_rate"`
	FailRate       *float64 `json:"fail_rate"`
	RollbackRate   *float64 `json:"rollback_rate"`
	ChangeFailRate *float64 `json:"change_fail_rate"`
}

type Occupancy struct {
	NamespaceCount int64 `json:"namespace_count"`
	UnitCount      int64 `json:"unit_count"`
	ServiceCount   int64 `json:"service_count"`
	AppCount       int64 `json:"app_count"`
	UnhealthyCount int64 `json:"unhealthy_count"`
	IdleCount      int64 `json:"idle_count"`
}

type DayPoint struct {
	Date string `json:"date"`
	Counters
}

type NamedRow struct {
	Key          string     `json:"key"`
	Name         string     `json:"name,omitempty"`
	Namespace    string     `json:"namespace,omitempty"`
	NamespaceId  uint64     `json:"namespace_id,omitempty"`
	AppId        string     `json:"app_id,omitempty"`
	ServiceId    string     `json:"service_id,omitempty"`
	UnitCount    int64      `json:"unit_count,omitempty"`
	ServiceCount int64      `json:"service_count,omitempty"`
	LastDeployAt *time.Time `json:"last_deploy_at,omitempty"`
	Summary
	Apps     []*NamedRow `json:"apps,omitempty"`
	Services []*NamedRow `json:"services,omitempty"`
}

type EnvStats struct {
	Window     WINDOW     `json:"window"`
	Timezone   string     `json:"timezone"`
	From       string     `json:"from"`
	To         string     `json:"to"`
	Health     HEALTH     `json:"health"`
	HealthHint string     `json:"health_hint,omitempty"`
	Summary    Summary    `json:"summary"`
	Occupancy  Occupancy  `json:"occupancy"`
	SelfSpace  *NamedRow  `json:"self_space,omitempty"`
	Trend      []DayPoint `json:"trend"`
}

type SpaceRanking struct {
	Window WINDOW      `json:"window"`
	Sort   SORT        `json:"sort"`
	Items  []*NamedRow `json:"items"`
}

type SpaceStats struct {
	Window     WINDOW      `json:"window"`
	Timezone   string      `json:"timezone"`
	From       string      `json:"from"`
	To         string      `json:"to"`
	Health     HEALTH      `json:"health"`
	HealthHint string      `json:"health_hint,omitempty"`
	Summary    Summary     `json:"summary"`
	Trend      []DayPoint  `json:"trend"`
	Apps       []*NamedRow `json:"apps"`
}

type CompareSeries struct {
	Key       string     `json:"key"`
	Name      string     `json:"name,omitempty"`
	Namespace string     `json:"namespace,omitempty"`
	AppId     string     `json:"app_id,omitempty"`
	Points    []DayPoint `json:"points"`
}

type CompareTrend struct {
	Window   WINDOW           `json:"window"`
	Scope    COMPARE_SCOPE    `json:"scope"`
	Metric   string           `json:"metric"`
	Timezone string           `json:"timezone"`
	From     string           `json:"from"`
	To       string           `json:"to"`
	Limit    int              `json:"limit"`
	Series   []*CompareSeries `json:"series"`
}
