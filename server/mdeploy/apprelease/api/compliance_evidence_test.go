package api

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/infraboard/shipdeck/server/mcenter/token"
	"github.com/infraboard/shipdeck/server/mdeploy/apprelease"

	restful "github.com/emicklei/go-restful/v3"
)

type complianceHTTPStub struct {
	apprelease.Service
	in *apprelease.ExportComplianceEvidenceRequest
}

func (s *complianceHTTPStub) ExportComplianceEvidence(_ context.Context, in *apprelease.ExportComplianceEvidenceRequest) (*apprelease.ComplianceEvidencePackage, error) {
	s.in = in
	return &apprelease.ComplianceEvidencePackage{SchemaVersion: apprelease.ComplianceEvidenceSchemaVersion, ReleaseId: in.ApplicationReleaseId}, nil
}

func serveComplianceHandler(h *ApplicationReleaseRestfulApiHandler) http.Handler {
	ws := new(restful.WebService)
	ws.Path("/application_release")
	ws.Consumes(restful.MIME_JSON).Produces(restful.MIME_JSON)
	ws.Route(ws.GET("/{id}/evidence-package").To(h.ExportComplianceEvidence))
	c := restful.NewContainer()
	c.Add(ws)
	return c
}

func TestExportComplianceEvidenceHTTP(t *testing.T) {
	stub := &complianceHTTPStub{}
	h := &ApplicationReleaseRestfulApiHandler{svc: stub}
	req := httptest.NewRequest(http.MethodGet, "/application_release/rel-1/evidence-package", nil)
	ctx := context.WithValue(req.Context(), token.CTX_TOKEN_KEY, &token.Token{UserName: "alice", NamespaceName: "team-a"})
	req = req.WithContext(ctx)
	rec := httptest.NewRecorder()
	serveComplianceHandler(h).ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("http=%d body=%s", rec.Code, rec.Body.String())
	}
	if stub.in == nil || stub.in.ApplicationReleaseId != "rel-1" || stub.in.Namespace != "team-a" {
		t.Fatalf("unexpected export request: %+v", stub.in)
	}
}
