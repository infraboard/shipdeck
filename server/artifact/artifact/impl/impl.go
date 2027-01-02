package impl

import (
	"context"

	"github.com/infraboard/shipdeck/server/artifact/artifact"
	artifactsbomimpl "github.com/infraboard/shipdeck/server/artifact/sbom/impl"

	"github.com/infraboard/mcube/v2/ioc"
	"github.com/infraboard/mcube/v2/ioc/config/datasource"
	"github.com/infraboard/mcube/v2/ioc/config/log"
	"github.com/rs/zerolog"
)

func init() {
	ioc.Controller().Registry(&ArtifactServiceImpl{})
}

var _ artifact.Service = (*ArtifactServiceImpl)(nil)

// ArtifactServiceImpl 是 Artifact Core 的 IoC 实现与旧服务兼容 facade。
type ArtifactServiceImpl struct {
	ioc.ObjectImpl
	log *zerolog.Logger
}

// Name 返回当前组件在 IoC 容器中的名称。
func (i *ArtifactServiceImpl) Name() string { return artifact.APP_NAME }

// Init 初始化 artifact 核心服务、数据库迁移与幂等种子。
func (i *ArtifactServiceImpl) Init() error {
	i.log = log.Sub(i.Name())
	if datasource.Get().AutoMigrate {
		if err := datasource.DB().AutoMigrate(
			&artifact.AppArtifact{},
			&artifact.ArtifactRetentionPolicy{},
			&artifact.UnitTestEvidence{},
			&artifact.CoverageEvidence{},
			&artifact.CodeQualityEvidence{},
			&artifact.SastEvidence{},
			&artifact.ScaEvidence{},
			&artifact.ImageScanEvidence{},
			&artifact.SbomEvidence{},
			&artifact.SignatureEvidence{},
			&artifact.ProvenanceEvidence{},
			&artifact.IacPlanEvidence{},
			&artifact.PluginEvidence{},
			&artifact.PluginManifest{},
			&artifact.MiscEvidence{},
			&artifact.EvidenceReport{},
			&artifact.ArtifactQualityProfile{},
			&artifact.ArtifactQualityEnvSettings{},
			&artifact.SpaceQualityPolicy{},
			&artifact.ArtifactQualityWaiver{},
			&artifact.ArtifactFindingSnapshot{},
			&artifact.ArtifactFindingBaseline{},
			&artifact.ArtifactFindingFirstSeen{},
			&artifact.ArtifactSBOMComponent{},
			&artifact.SBOMComponentMaster{},
			&artifact.ArtifactSBOMComponentLink{},
			&artifact.ArtifactSBOMFindingDisposition{},
		); err != nil {
			i.log.Error().Msgf("auto migrate error, %s", err)
			return err
		}
	}
	// One-time, idempotent migration from the legacy artifact×component mirror
	// to component master + link rows. The legacy table is kept for rollback.
	if err := artifactsbomimpl.BackfillLegacySBOMComponents(context.Background()); err != nil {
		i.log.Warn().Err(err).Msg("backfill legacy sbom components failed")
	}
	if err := i.ensureQualityProfiles(context.Background()); err != nil {
		i.log.Warn().Msgf("seed quality profiles: %s", err)
	}
	return nil
}

// Catalog 返回制品字典。
func (i *ArtifactServiceImpl) Catalog(ctx context.Context) (*artifact.CatalogResponse, error) {
	return artifact.DefaultCatalog(), nil
}
