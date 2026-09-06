package agent_metric

import (
	"time"
)

// Metric 是 Agent 运行实例的一次上报（按 agent_id），不是 Gateway 进程指标。
type Metric struct {
	Id         int64     `gorm:"column:id;primary_key" json:"id"`
	AgentId    string    `gorm:"column:agent_id;type:varchar(100);index" json:"agent_id"`
	ReportTime time.Time `gorm:"column:report_time;type:datetime;index" json:"report_time"`

	CPUUsagePercent float64 `gorm:"column:cpu_usage_percent;type:double" json:"cpu_usage_percent"`
	CPUCores        int     `gorm:"column:cpu_cores;type:int" json:"cpu_cores"`

	MemoryUsedMB       int64   `gorm:"column:memory_used_mb;type:bigint" json:"memory_used_mb"`
	MemoryTotalMB      int64   `gorm:"column:memory_total_mb;type:bigint" json:"memory_total_mb"`
	MemoryUsagePercent float64 `gorm:"column:memory_usage_percent;type:double" json:"memory_usage_percent"`

	DiskUsedGB       int64   `gorm:"column:disk_used_gb;type:bigint" json:"disk_used_gb"`
	DiskTotalGB      int64   `gorm:"column:disk_total_gb;type:bigint" json:"disk_total_gb"`
	DiskUsagePercent float64 `gorm:"column:disk_usage_percent;type:double" json:"disk_usage_percent"`

	LoadAverage1  float64 `gorm:"column:load_average_1;type:double" json:"load_average_1"`
	LoadAverage5  float64 `gorm:"column:load_average_5;type:double" json:"load_average_5"`
	LoadAverage15 float64 `gorm:"column:load_average_15;type:double" json:"load_average_15"`

	ProcessCount           int     `gorm:"column:process_count;type:int" json:"process_count"`
	InodeUsagePercent      float64 `gorm:"column:inode_usage_percent;type:double" json:"inode_usage_percent"`
	FileHandleUsagePercent float64 `gorm:"column:file_handle_usage_percent;type:double" json:"file_handle_usage_percent"`

	RunningTasks   int `gorm:"column:running_tasks;type:int" json:"running_tasks"`
	GoroutineCount int `gorm:"column:goroutine_count;type:int" json:"goroutine_count"`
}

func (m *Metric) TableName() string {
	return "devops_node_metrics"
}
