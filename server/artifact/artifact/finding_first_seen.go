package artifact

import "time"

// ArtifactFindingFirstSeen 记录一个 fingerprint 在 服务 × 环境 × kind 下最早 / 最近被发现的时间。
//
// 它只用于展示和追溯，不参与“是否新增”的判断；是否新增由 baseline 的 accepted_count 决定。
// 时间来自被索引证据的 recorded_at，不使用服务器第一次看到它的时刻。
type ArtifactFindingFirstSeen struct {
	// Id：资源 Id。
	Id string `json:"id" gorm:"column:id;type:varchar(64);primaryKey" description:"资源 Id"`
	// Namespace：所属空间 code。
	Namespace string `json:"namespace" gorm:"column:namespace;type:varchar(100);not null;uniqueIndex:idx_finding_first_seen_key,priority:1"`
	// ServiceId：服务 Id。
	ServiceId string `json:"service_id" gorm:"column:service_id;type:varchar(64);not null;uniqueIndex:idx_finding_first_seen_key,priority:2"`
	// EnvironmentId：环境 Id。
	EnvironmentId string `json:"environment_id" gorm:"column:environment_id;type:varchar(64);not null;uniqueIndex:idx_finding_first_seen_key,priority:3"`
	// Kind：类型。
	Kind EVIDENCE_KIND `json:"kind" gorm:"column:kind;type:varchar(32);not null;uniqueIndex:idx_finding_first_seen_key,priority:4"`
	// FingerprintVersion：指纹规则版本。
	FingerprintVersion string `json:"fingerprint_version" gorm:"column:fingerprint_version;type:varchar(16);not null;uniqueIndex:idx_finding_first_seen_key,priority:5"`
	// Fingerprint：finding 指纹。
	Fingerprint string `json:"fingerprint" gorm:"column:fingerprint;type:varchar(64);not null;uniqueIndex:idx_finding_first_seen_key,priority:6"`
	// FirstSeenAt：最早发现时间。
	FirstSeenAt time.Time `json:"first_seen_at" gorm:"column:first_seen_at" description:"最早发现时间"`
	// LastSeenAt：最近发现时间。
	LastSeenAt time.Time `json:"last_seen_at" gorm:"column:last_seen_at" description:"最近发现时间"`
	// CreateAt：创建时间。
	CreateAt time.Time `json:"create_at" gorm:"column:create_at" description:"创建时间"`
}

// TableName 返回 n 的数据库表名。
func (s *ArtifactFindingFirstSeen) TableName() string {
	return "mflow_artifact_finding_first_seen"
}
