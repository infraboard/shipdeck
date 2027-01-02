// Package evidence 是 Artifact Security 的 Evidence 子域：负责证据上报、查询、报告对象存储，
// 以及校验 plugin evidence 的 manifest 契约。
package evidence

import (
	"context"
	"io"

	"github.com/infraboard/mcube/v2/ioc"
	"github.com/infraboard/shipdeck/server/artifact/artifact"
)

// APP_NAME 是 evidence 领域的 IoC 组件名；使用 artifact_ 前缀避免与其它领域重名。
const APP_NAME = "artifact_evidence"

// GetService 从 IoC 容器返回 evidence 领域的 Service 实现。
func GetService() Service { return ioc.Controller().Get(APP_NAME).(Service) }

// ArtifactReader 是读取 artifact 详情的跨域端口。
type ArtifactReader interface {
	// DescribeArtifact 通过 artifact core 读取制品详情。
	DescribeArtifact(ctx context.Context, in *artifact.DescribeArtifactRequest) (*artifact.AppArtifact, error)
}

// Service 定义 evidence 领域对外提供的业务能力。
type Service interface {
	// ReportEvidence 幂等上报并存储一类制品证据。
	ReportEvidence(ctx context.Context, in *artifact.ReportEvidenceRequest) (*artifact.EvidenceSummary, error)
	// ListArtifactEvidence 通过 Evidence 子域读取 artifact 证据聚合。
	ListArtifactEvidence(ctx context.Context, in *artifact.ListArtifactEvidenceRequest) (*artifact.ArtifactEvidenceBundle, error)
	// CreateEvidenceUploadURL 为证据报告对象生成上传预签名 URL。
	CreateEvidenceUploadURL(ctx context.Context, in *artifact.CreateEvidenceUploadURLRequest) (*artifact.CreateEvidenceUploadURLResponse, error)
	// GetEvidenceReportURL 返回证据报告的短时读取 URL。
	GetEvidenceReportURL(ctx context.Context, in *artifact.GetEvidenceReportURLRequest) (*artifact.EvidenceReportURLResponse, error)
	// OpenEvidenceReport 打开证据主报告的对象流。
	OpenEvidenceReport(ctx context.Context, evidenceID string) (io.ReadCloser, string, int64, artifact.EvidenceMeta, error)
	// OpenEvidenceReportNamed 按报告名打开证据报告的对象流。
	OpenEvidenceReportNamed(ctx context.Context, evidenceID, name string) (io.ReadCloser, string, int64, artifact.EvidenceMeta, error)
	// RegisterPluginManifest 创建或更新插件 evidence 的 manifest 契约。
	RegisterPluginManifest(ctx context.Context, in *artifact.RegisterPluginManifestRequest) (*artifact.PluginManifest, error)
	// QueryPluginManifests 按插件名、schema 等条件查询 manifest。
	QueryPluginManifests(ctx context.Context, in *artifact.QueryPluginManifestsRequest) (*artifact.PluginManifestSet, error)
	// ValidatePluginEvidence 按已注册 manifest 校验 plugin evidence 的 metrics。
	ValidatePluginEvidence(ctx context.Context, in *artifact.ReportEvidenceRequest) error
	// DeleteEvidenceForArtifact 清理指定 artifact 关联的证据。
	DeleteEvidenceForArtifact(ctx context.Context, art *artifact.AppArtifact)
	// HardDeleteArtifactRow 物理删除 artifact 行并清理关联证据。
	HardDeleteArtifactRow(ctx context.Context, art *artifact.AppArtifact)
	// GCOrphanEvidence 清理孤儿证据；dryRun 只统计不删除。
	GCOrphanEvidence(ctx context.Context, dryRun bool) (int, error)
}
