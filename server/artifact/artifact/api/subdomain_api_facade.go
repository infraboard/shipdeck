package api

import (
	"github.com/emicklei/go-restful/v3"

	artifactassessmentapi "github.com/infraboard/shipdeck/server/artifact/assessment/api"
	artifactattestation "github.com/infraboard/shipdeck/server/artifact/attestation"
	artifactattestationapi "github.com/infraboard/shipdeck/server/artifact/attestation/api"
	artifactevidenceapi "github.com/infraboard/shipdeck/server/artifact/evidence/api"
	artifactfindingapi "github.com/infraboard/shipdeck/server/artifact/finding/api"
	artifactpolicy "github.com/infraboard/shipdeck/server/artifact/policy"
	artifactpolicyapi "github.com/infraboard/shipdeck/server/artifact/policy/api"
)

// QualityProfileSet remains in core API docs for compatibility; ownership is
// the Policy module's interface type.
type QualityProfileSet = artifactpolicy.QualityProfileSet

func (h *ArtifactRestfulApiHandler) QuerySBOMDispositions(r *restful.Request, w *restful.Response) {
	artifactassessmentapi.NewHandler(h.svc).QuerySBOMDispositions(r, w)
}

func (h *ArtifactRestfulApiHandler) CreateSBOMDisposition(r *restful.Request, w *restful.Response) {
	artifactassessmentapi.NewHandler(h.svc).CreateSBOMDisposition(r, w)
}

func (h *ArtifactRestfulApiHandler) ApproveSBOMDisposition(r *restful.Request, w *restful.Response) {
	artifactassessmentapi.NewHandler(h.svc).ApproveSBOMDisposition(r, w)
}

func (h *ArtifactRestfulApiHandler) RevokeSBOMDisposition(r *restful.Request, w *restful.Response) {
	artifactassessmentapi.NewHandler(h.svc).RevokeSBOMDisposition(r, w)
}

func (h *ArtifactRestfulApiHandler) ListFindingBaselines(r *restful.Request, w *restful.Response) {
	artifactfindingapi.NewHandler(h.svc).ListFindingBaselines(r, w)
}

func (h *ArtifactRestfulApiHandler) CreateFindingBaseline(r *restful.Request, w *restful.Response) {
	artifactfindingapi.NewHandler(h.svc).CreateFindingBaseline(r, w)
}

func (h *ArtifactRestfulApiHandler) RevokeFindingBaseline(r *restful.Request, w *restful.Response) {
	artifactfindingapi.NewHandler(h.svc).RevokeFindingBaseline(r, w)
}

func (h *ArtifactRestfulApiHandler) ReportEvidence(r *restful.Request, w *restful.Response) {
	artifactevidenceapi.NewHandler(h.svc).ReportEvidence(r, w)
}

func (h *ArtifactRestfulApiHandler) CreateEvidenceUploadURL(r *restful.Request, w *restful.Response) {
	artifactevidenceapi.NewHandler(h.svc).CreateEvidenceUploadURL(r, w)
}

func (h *ArtifactRestfulApiHandler) GetEvidenceReportURL(r *restful.Request, w *restful.Response) {
	artifactevidenceapi.NewHandler(h.svc).GetEvidenceReportURL(r, w)
}

func (h *ArtifactRestfulApiHandler) GetEvidenceReport(r *restful.Request, w *restful.Response) {
	artifactevidenceapi.NewHandler(h.svc).GetEvidenceReport(r, w)
}

func (h *ArtifactRestfulApiHandler) ListEvidence(r *restful.Request, w *restful.Response) {
	artifactevidenceapi.NewHandler(h.svc).ListEvidence(r, w)
}

func (h *ArtifactRestfulApiHandler) QueryPluginManifests(r *restful.Request, w *restful.Response) {
	artifactevidenceapi.NewHandler(h.svc).QueryPluginManifests(r, w)
}

func (h *ArtifactRestfulApiHandler) RegisterPluginManifest(r *restful.Request, w *restful.Response) {
	artifactevidenceapi.NewHandler(h.svc).RegisterPluginManifest(r, w)
}

func (h *ArtifactRestfulApiHandler) ListQualityProfiles(r *restful.Request, w *restful.Response) {
	artifactpolicyapi.NewHandler(h.svc).ListQualityProfiles(r, w)
}

func (h *ArtifactRestfulApiHandler) GetQualityProfile(r *restful.Request, w *restful.Response) {
	artifactpolicyapi.NewHandler(h.svc).GetQualityProfile(r, w)
}

func (h *ArtifactRestfulApiHandler) UpdateQualityProfile(r *restful.Request, w *restful.Response) {
	artifactpolicyapi.NewHandler(h.svc).UpdateQualityProfile(r, w)
}

func (h *ArtifactRestfulApiHandler) GetQualityEnvSettings(r *restful.Request, w *restful.Response) {
	artifactpolicyapi.NewHandler(h.svc).GetQualityEnvSettings(r, w)
}

func (h *ArtifactRestfulApiHandler) UpdateQualityEnvSettings(r *restful.Request, w *restful.Response) {
	artifactpolicyapi.NewHandler(h.svc).UpdateQualityEnvSettings(r, w)
}

func (h *ArtifactRestfulApiHandler) DescribeSpaceQualityPolicy(r *restful.Request, w *restful.Response) {
	artifactpolicyapi.NewHandler(h.svc).DescribeSpaceQualityPolicy(r, w)
}

func (h *ArtifactRestfulApiHandler) UpsertSpaceQualityPolicy(r *restful.Request, w *restful.Response) {
	artifactpolicyapi.NewHandler(h.svc).UpsertSpaceQualityPolicy(r, w)
}

func (h *ArtifactRestfulApiHandler) EvaluateQuality(r *restful.Request, w *restful.Response) {
	artifactpolicyapi.NewHandler(h.svc).EvaluateQuality(r, w)
}

func (h *ArtifactRestfulApiHandler) EvaluateQualityGet(r *restful.Request, w *restful.Response) {
	artifactpolicyapi.NewHandler(h.svc).EvaluateQualityGet(r, w)
}

func (h *ArtifactRestfulApiHandler) BatchEvaluateQuality(r *restful.Request, w *restful.Response) {
	artifactpolicyapi.NewHandler(h.svc).BatchEvaluateQuality(r, w)
}

func (h *ArtifactRestfulApiHandler) ListQualityWaivers(r *restful.Request, w *restful.Response) {
	artifactpolicyapi.NewHandler(h.svc).ListQualityWaivers(r, w)
}

func (h *ArtifactRestfulApiHandler) CreateQualityWaiver(r *restful.Request, w *restful.Response) {
	artifactpolicyapi.NewHandler(h.svc).CreateQualityWaiver(r, w)
}

func (h *ArtifactRestfulApiHandler) ApproveQualityWaiver(r *restful.Request, w *restful.Response) {
	artifactpolicyapi.NewHandler(h.svc).ApproveQualityWaiver(r, w)
}

func (h *ArtifactRestfulApiHandler) RevokeQualityWaiver(r *restful.Request, w *restful.Response) {
	artifactpolicyapi.NewHandler(h.svc).RevokeQualityWaiver(r, w)
}

func (h *ArtifactRestfulApiHandler) AttestationStatus(r *restful.Request, w *restful.Response) {
	artifactattestationapi.NewHandler(artifactattestation.GetService()).AttestationStatus(r, w)
}
