package tasklog

import "time"

type TaskLog struct {
	Id int64 `gorm:"column:id" json:"id" description:"资源 Id"`
	// 任务ID
	TaskId string `gorm:"column:task_id;index" json:"task_id" description:"任务ID"`
	// 日志内容
	Content string `gorm:"column:content" json:"content" description:"日志内容"`
	// 创建时间
	Time time.Time `gorm:"column:time;type:datetime;index" json:"time" description:"创建时间"`
	// 序列号（同一秒内的顺序）
	Sequence int64 `gorm:"column:sequence;default:0" json:"sequence" description:"序列号（同一秒内的顺序）"`
}

func (p *TaskLog) TableName() string {
	return "devops_task_log"
}
