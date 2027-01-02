package api

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/infraboard/shipdeck/server/artifact/artifact"

	"github.com/emicklei/go-restful/v3"
)

type sbomHTTPStub struct {
	artifact.Service
	queryIn *artifact.QuerySBOMComponentsRequest
	indexIn *artifact.IndexArtifactSBOMRequest
}

func (s *sbomHTTPStub) QuerySBOMComponents(_ context.Context, in *artifact.QuerySBOMComponentsRequest) (*artifact.SBOMComponentHitSet, error) {
	s.queryIn = in
	return &artifact.SBOMComponentHitSet{Items: []*artifact.SBOMComponentHit{}}, nil
}

func (s *sbomHTTPStub) IndexArtifactSBOM(_ context.Context, in *artifact.IndexArtifactSBOMRequest) (*artifact.SBOMIndexResult, error) {
	s.indexIn = in
	return &artifact.SBOMIndexResult{ArtifactId: in.ArtifactId, ComponentCount: 2}, nil
}

func serveSBOMHandlers(h *ArtifactRestfulApiHandler) http.Handler {
	ws := new(restful.WebService)
	ws.Path("/artifact")
	ws.Consumes(restful.MIME_JSON).Produces(restful.MIME_JSON)
	ws.Route(ws.GET("/sbom-components").To(h.QuerySBOMComponents))
	ws.Route(ws.POST("/{id}/sbom-index").To(h.IndexArtifactSBOM))
	c := restful.NewContainer()
	c.Add(ws)
	return c
}

func TestQuerySBOMComponentsHTTP(t *testing.T) {
	stub := &sbomHTTPStub{}
	h := &ArtifactRestfulApiHandler{svc: stub}
	rec := httptest.NewRecorder()
	req := waiverRequestWithToken(http.MethodGet,
		"/artifact/sbom-components?name=openssl&version=3.0&environment_id=env-1&limit=20", "")
	serveSBOMHandlers(h).ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("http=%d body=%s", rec.Code, rec.Body.String())
	}
	if stub.queryIn == nil || stub.queryIn.Namespace != "team-a" || stub.queryIn.Name != "openssl" ||
		stub.queryIn.Version != "3.0" || stub.queryIn.EnvironmentId != "env-1" || stub.queryIn.Limit != 20 {
		t.Fatalf("unexpected query: %+v", stub.queryIn)
	}
}

func TestIndexArtifactSBOMHTTP(t *testing.T) {
	stub := &sbomHTTPStub{}
	h := &ArtifactRestfulApiHandler{svc: stub}
	rec := httptest.NewRecorder()
	req := waiverRequestWithToken(http.MethodPost, "/artifact/art-1/sbom-index", "")
	serveSBOMHandlers(h).ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("http=%d body=%s", rec.Code, rec.Body.String())
	}
	if stub.indexIn == nil || stub.indexIn.ArtifactId != "art-1" || stub.indexIn.Namespace != "team-a" {
		t.Fatalf("unexpected index request: %+v", stub.indexIn)
	}
}
