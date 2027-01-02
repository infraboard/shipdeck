package impl

import (
	"context"

	"github.com/infraboard/shipdeck/server/flow/artifact"

	"github.com/infraboard/mcube/v2/ioc"
	"github.com/infraboard/mcube/v2/ioc/config/datasource"
	"github.com/infraboard/mcube/v2/ioc/config/log"
	"github.com/rs/zerolog"
)

func init() {
	ioc.Controller().Registry(&ArtifactServiceImpl{})
}

var _ artifact.Service = (*ArtifactServiceImpl)(nil)

type ArtifactServiceImpl struct {
	ioc.ObjectImpl
	log *zerolog.Logger
}

func (i *ArtifactServiceImpl) Name() string { return artifact.APP_NAME }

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
			&artifact.ArtifactSBOMFindingDisposition{},
		); err != nil {
			i.log.Error().Msgf("auto migrate error, %s", err)
			return err
		}
	}
	if err := i.ensureQualityProfiles(context.Background()); err != nil {
		i.log.Warn().Msgf("seed quality profiles: %s", err)
	}
	return nil
}

func (i *ArtifactServiceImpl) Catalog(ctx context.Context) (*artifact.CatalogResponse, error) {
	return artifact.DefaultCatalog(), nil
}
