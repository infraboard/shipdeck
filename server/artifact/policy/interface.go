// Package policy is the Artifact Security policy subdomain. This slice owns
// quality-gate waiver records and evaluation-time waiver lookup.
package policy

import (
	"context"
	"time"

	"github.com/infraboard/mcube/v2/ioc"
	"github.com/infraboard/shipdeck/server/artifact/artifact"
)

const APP_NAME = "artifact_policy"

func GetService() Service { return ioc.Controller().Get(APP_NAME).(Service) }

type ArtifactReader interface {
	DescribeArtifact(ctx context.Context, in *artifact.DescribeArtifactRequest) (*artifact.AppArtifact, error)
	ListArtifactEvidence(ctx context.Context, in *artifact.ListArtifactEvidenceRequest) (*artifact.ArtifactEvidenceBundle, error)
}

type QualityProfileSet struct {
	Items []*artifact.ArtifactQualityProfile `json:"items" description:"列表项"`
}

type Service interface {
	GetQualityEnvSettings(ctx context.Context, in *artifact.GetQualityEnvSettingsRequest) (*artifact.ArtifactQualityEnvSettings, error)
	UpdateQualityEnvSettings(ctx context.Context, in *artifact.UpdateQualityEnvSettingsRequest) (*artifact.ArtifactQualityEnvSettings, error)
	EvaluateQuality(ctx context.Context, in *artifact.EvaluateQualityRequest) (*artifact.ArtifactQualityEval, error)
	BatchEvaluateQuality(ctx context.Context, in *artifact.BatchEvaluateQualityRequest) (*artifact.BatchEvaluateQualityResponse, error)
	CreateQualityWaiver(ctx context.Context, in *artifact.CreateArtifactQualityWaiverRequest) (*artifact.ArtifactQualityWaiver, error)
	ListQualityWaivers(ctx context.Context, in *artifact.QueryArtifactQualityWaiversRequest) (*artifact.ArtifactQualityWaiverSet, error)
	ApproveQualityWaiver(ctx context.Context, in *artifact.ApproveArtifactQualityWaiverRequest) (*artifact.ArtifactQualityWaiver, error)
	RevokeQualityWaiver(ctx context.Context, in *artifact.RevokeArtifactQualityWaiverRequest) (*artifact.ArtifactQualityWaiver, error)
	ListActiveQualityWaiversForEval(ctx context.Context, namespace, serviceID, environmentID string, now time.Time) ([]*artifact.ArtifactQualityWaiver, error)
	EnsureQualityProfiles(ctx context.Context) error
	ListQualityProfiles(ctx context.Context) ([]*artifact.ArtifactQualityProfile, error)
	GetQualityProfile(ctx context.Context, criticality string) (*artifact.ArtifactQualityProfile, error)
	UpdateQualityProfile(ctx context.Context, in *artifact.UpdateQualityProfileRequest) (*artifact.ArtifactQualityProfile, error)
	DescribeSpaceQualityPolicy(ctx context.Context, nsCode string) (*artifact.SpaceQualityPolicy, error)
	UpsertSpaceQualityPolicy(ctx context.Context, in *artifact.UpsertSpaceQualityPolicyRequest) (*artifact.SpaceQualityPolicy, error)
	LoadSpaceQualityPolicy(ctx context.Context, nsCode string) (*artifact.SpaceQualityPolicy, error)
}
