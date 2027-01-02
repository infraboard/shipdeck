package api

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/infraboard/shipdeck/server/artifact/artifact"

	"github.com/emicklei/go-restful/v3"
)

type findingBaselineHTTPStub struct {
	artifact.Service

	createIn *artifact.CreateFindingBaselineRequest
	listIn   *artifact.QueryFindingBaselinesRequest
	revokeIn *artifact.RevokeFindingBaselineRequest
}

func (s *findingBaselineHTTPStub) CreateFindingBaseline(_ context.Context, in *artifact.CreateFindingBaselineRequest) (*artifact.ArtifactFindingBaseline, error) {
	s.createIn = in
	return &artifact.ArtifactFindingBaseline{Id: "fb-new", Namespace: in.Namespace, CreatedBy: in.CreatedBy}, nil
}

func (s *findingBaselineHTTPStub) ListFindingBaselines(_ context.Context, in *artifact.QueryFindingBaselinesRequest) (*artifact.ArtifactFindingBaselineSet, error) {
	s.listIn = in
	return &artifact.ArtifactFindingBaselineSet{Items: []*artifact.ArtifactFindingBaseline{}}, nil
}

func (s *findingBaselineHTTPStub) RevokeFindingBaseline(_ context.Context, in *artifact.RevokeFindingBaselineRequest) (*artifact.ArtifactFindingBaseline, error) {
	s.revokeIn = in
	return &artifact.ArtifactFindingBaseline{Id: in.Id, Namespace: in.Namespace, RevokedBy: in.RevokedBy}, nil
}

func serveFindingBaselineHandlers(h *ArtifactRestfulApiHandler) http.Handler {
	ws := new(restful.WebService)
	ws.Path("/artifact")
	ws.Consumes(restful.MIME_JSON).Produces(restful.MIME_JSON)
	ws.Route(ws.GET("/finding-baselines").To(h.ListFindingBaselines))
	ws.Route(ws.POST("/finding-baselines").To(h.CreateFindingBaseline))
	ws.Route(ws.POST("/finding-baselines/{id}/revoke").To(h.RevokeFindingBaseline))
	c := restful.NewContainer()
	c.Add(ws)
	return c
}

func TestListFindingBaselinesHTTP(t *testing.T) {
	stub := &findingBaselineHTTPStub{}
	h := &ArtifactRestfulApiHandler{svc: stub}
	rec := httptest.NewRecorder()
	req := waiverRequestWithToken(http.MethodGet,
		"/artifact/finding-baselines?service_id=svc-1&environment_id=env-1&kind=sast&active_only=true", "")
	serveFindingBaselineHandlers(h).ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("http=%d body=%s", rec.Code, rec.Body.String())
	}
	if stub.listIn == nil || stub.listIn.Namespace != "team-a" || stub.listIn.ServiceId != "svc-1" ||
		stub.listIn.EnvironmentId != "env-1" || stub.listIn.Kind != artifact.EVIDENCE_SAST || !stub.listIn.ActiveOnly {
		t.Fatalf("unexpected list request: %+v", stub.listIn)
	}
}

func TestCreateFindingBaselineHTTP(t *testing.T) {
	stub := &findingBaselineHTTPStub{}
	h := &ArtifactRestfulApiHandler{svc: stub}
	body := `{"service_id":"svc-1","environment_id":"env-1","kind":"sast","source_artifact_id":"art-1","owner":"alice","reason":"legacy","ticket":"SEC-1","expires_at":"` +
		time.Now().Add(24*time.Hour).Format(time.RFC3339) + `"}`
	rec := httptest.NewRecorder()
	req := waiverRequestWithToken(http.MethodPost, "/artifact/finding-baselines", body)
	serveFindingBaselineHandlers(h).ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("http=%d body=%s", rec.Code, rec.Body.String())
	}
	if stub.createIn == nil || stub.createIn.Namespace != "team-a" || stub.createIn.CreatedBy != "alice" ||
		stub.createIn.SourceArtifactId != "art-1" || stub.createIn.Kind != artifact.EVIDENCE_SAST {
		t.Fatalf("unexpected create request: %+v", stub.createIn)
	}
}

func TestRevokeFindingBaselineHTTP(t *testing.T) {
	stub := &findingBaselineHTTPStub{}
	h := &ArtifactRestfulApiHandler{svc: stub}
	rec := httptest.NewRecorder()
	req := waiverRequestWithToken(http.MethodPost, "/artifact/finding-baselines/fb-1/revoke", "")
	serveFindingBaselineHandlers(h).ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("http=%d body=%s", rec.Code, rec.Body.String())
	}
	if stub.revokeIn == nil || stub.revokeIn.Id != "fb-1" || stub.revokeIn.Namespace != "team-a" || stub.revokeIn.RevokedBy != "alice" {
		t.Fatalf("unexpected revoke request: %+v", stub.revokeIn)
	}
}
