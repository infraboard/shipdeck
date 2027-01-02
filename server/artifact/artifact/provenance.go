package artifact

import "github.com/infraboard/mcube/v2/tools/pretty"

// ProvenanceMaterial 是 provenance 中引用的构建输入（源码 / 基础镜像 / 依赖等）。
type ProvenanceMaterial struct {
	// URI：拉取地址。
	URI string `json:"uri"`
	// Digest：内容摘要 digest。
	Digest string `json:"digest,omitempty"`
	// Name：名称。
	Name string `json:"name,omitempty"`
}

// ProvenanceEvidence 记录构建来源证明（SLSA / in-toto statement 的平台索引）。
//
// 本轮只提供结构化证据与 verified 指标，不替代密码学验签；真正的验签仍由
// 外部签名工具 / cosign 与 signature 证据承担。
type ProvenanceEvidence struct {
	EvidenceMeta
	// SubjectDigest：被证明的制品 digest。
	SubjectDigest string `json:"subject_digest,omitempty" gorm:"column:subject_digest;type:varchar(256);index" description:"被证明的制品 digest"`
	// PredicateType：SLSA provenance / in-toto predicate 类型。
	PredicateType string `json:"predicate_type,omitempty" gorm:"column:predicate_type;type:varchar(255)" description:"SLSA provenance / in-toto predicate 类型"`
	// BuilderId：构建器身份。
	BuilderId string `json:"builder_id,omitempty" gorm:"column:builder_id;type:varchar(512)" description:"构建器身份"`
	// BuildType：构建类型。
	BuildType string `json:"build_type,omitempty" gorm:"column:build_type;type:varchar(255)" description:"构建类型"`
	// Materials：构建输入引用。
	Materials []ProvenanceMaterial `json:"materials,omitempty" gorm:"column:materials;serializer:json;type:json" description:"构建输入引用"`
	// Verified：来源证明是否已通过验签（由上报方 / 验证器给出）。
	Verified bool `json:"verified" gorm:"column:verified" description:"来源证明是否已通过验签（由上报方 / 验证器给出）"`
}

// TableName 返回 e 的数据库表名。
func (e *ProvenanceEvidence) TableName() string { return "mflow_artifact_provenances" }

// String 返回 e 的可读 JSON 表示，用于日志和调试。
func (e *ProvenanceEvidence) String() string { return pretty.ToJSON(e) }

// Kind 返回 e 对应的 evidence kind。
func (e *ProvenanceEvidence) Kind() EVIDENCE_KIND {
	return EVIDENCE_PROVENANCE
}
