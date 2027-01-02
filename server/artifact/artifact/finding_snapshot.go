package artifact

import "time"

// FindingSnapshotStatus 是 finding 快照的计算状态。
type FindingSnapshotStatus string

const (
	// FINDING_SNAPSHOT_SUCCEEDED 表示 finding 快照已成功生成。
	FINDING_SNAPSHOT_SUCCEEDED FindingSnapshotStatus = "succeeded"
	// FINDING_SNAPSHOT_UNSUPPORTED 表示该 evidence kind 暂不支持 finding 快照。
	FINDING_SNAPSHOT_UNSUPPORTED FindingSnapshotStatus = "unsupported"
	// FINDING_SNAPSHOT_ERROR 表示 finding 快照生成失败。
	FINDING_SNAPSHOT_ERROR FindingSnapshotStatus = "error"
)

// ArtifactFindingSnapshot 是某条 evidence 报告解析出的 finding 快照。
//
// 它只是缓存：原始报告仍在对象存储，原始门禁计数仍来自证据专有列。
// 同一 evidence 只保留一行；重新索引时整行替换。
type ArtifactFindingSnapshot struct {
	EvidenceId    string                `json:"evidence_id" gorm:"column:evidence_id;type:varchar(64);primaryKey" description:"证据 Id"`
	Namespace     string                `json:"namespace" gorm:"column:namespace;type:varchar(100);index" description:"所属空间 code"`
	ArtifactId    string                `json:"artifact_id" gorm:"column:artifact_id;type:varchar(64);index" description:"制品 Id"`
	ServiceId     string                `json:"service_id" gorm:"column:service_id;type:varchar(64);index" description:"服务 Id"`
	EnvironmentId string                `json:"environment_id" gorm:"column:environment_id;type:varchar(64);index" description:"环境 Id"`
	Kind          EVIDENCE_KIND         `json:"kind" gorm:"column:kind;type:varchar(32);index" description:"证据类型"`
	Tool          string                `json:"tool,omitempty" gorm:"column:tool;type:varchar(64)" description:"扫描工具"`
	Status        FindingSnapshotStatus `json:"status" gorm:"column:status;type:varchar(16);index" description:"succeeded|unsupported|error"`
	Error         string                `json:"error,omitempty" gorm:"column:error;type:varchar(1000)" description:"索引失败原因"`
	Findings      []Finding             `json:"findings" gorm:"column:findings;serializer:json;type:json" description:"归一化 finding"`
	RecordedAt    time.Time             `json:"recorded_at" gorm:"column:recorded_at" description:"证据上报时间，作为 first_seen 的候选时间"`
	IndexedAt     time.Time             `json:"indexed_at" gorm:"column:indexed_at" description:"索引时间"`
	CreateAt      time.Time             `json:"create_at" gorm:"column:create_at" description:"首次索引时间"`
}

// TableName 返回 t 的数据库表名。
func (s *ArtifactFindingSnapshot) TableName() string { return "mflow_artifact_finding_snapshots" }
