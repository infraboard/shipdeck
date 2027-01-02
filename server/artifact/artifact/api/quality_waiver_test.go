package api

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/infraboard/shipdeck/server/artifact/artifact"
	"github.com/infraboard/shipdeck/server/mcenter/token"

	"github.com/emicklei/go-restful/v3"
)

// 只覆盖本测试用到的 3 个方法；其它方法由嵌入的 nil Service 接口占位。
type waiverHTTPStub struct {
	artifact.Service

	createIn  *artifact.CreateArtifactQualityWaiverRequest
	listIn    *artifact.QueryArtifactQualityWaiversRequest
	revokeIn  *artifact.RevokeArtifactQualityWaiverRequest
	approveIn *artifact.ApproveArtifactQualityWaiverRequest

	created  *artifact.ArtifactQualityWaiver
	listed   *artifact.ArtifactQualityWaiverSet
	revoked  *artifact.ArtifactQualityWaiver
	approved *artifact.ArtifactQualityWaiver
}

func (s *waiverHTTPStub) CreateQualityWaiver(_ context.Context, in *artifact.CreateArtifactQualityWaiverRequest) (*artifact.ArtifactQualityWaiver, error) {
	s.createIn = in
	if s.created != nil {
		return s.created, nil
	}
	return &artifact.ArtifactQualityWaiver{Id: "w-new", Namespace: in.Namespace, CreatedBy: in.CreatedBy}, nil
}

func (s *waiverHTTPStub) ListQualityWaivers(_ context.Context, in *artifact.QueryArtifactQualityWaiversRequest) (*artifact.ArtifactQualityWaiverSet, error) {
	s.listIn = in
	if s.listed != nil {
		return s.listed, nil
	}
	return &artifact.ArtifactQualityWaiverSet{Items: []*artifact.ArtifactQualityWaiver{}}, nil
}

func (s *waiverHTTPStub) RevokeQualityWaiver(_ context.Context, in *artifact.RevokeArtifactQualityWaiverRequest) (*artifact.ArtifactQualityWaiver, error) {
	s.revokeIn = in
	if s.revoked != nil {
		return s.revoked, nil
	}
	return &artifact.ArtifactQualityWaiver{Id: in.Id, Namespace: in.Namespace, RevokedBy: in.RevokedBy}, nil
}

func (s *waiverHTTPStub) ApproveQualityWaiver(_ context.Context, in *artifact.ApproveArtifactQualityWaiverRequest) (*artifact.ArtifactQualityWaiver, error) {
	s.approveIn = in
	if s.approved != nil {
		return s.approved, nil
	}
	return &artifact.ArtifactQualityWaiver{Id: in.Id, Namespace: in.Namespace, ApprovedBy: in.ApprovedBy}, nil
}

func serveWaiverHandlers(h *ArtifactRestfulApiHandler) http.Handler {
	ws := new(restful.WebService)
	ws.Path("/artifact")
	ws.Consumes(restful.MIME_JSON).Produces(restful.MIME_JSON)
	ws.Route(ws.GET("/quality-waivers").To(h.ListQualityWaivers))
	ws.Route(ws.POST("/quality-waivers").To(h.CreateQualityWaiver))
	ws.Route(ws.POST("/quality-waivers/{id}/revoke").To(h.RevokeQualityWaiver))
	ws.Route(ws.POST("/quality-waivers/{id}/approve").To(h.ApproveQualityWaiver))
	c := restful.NewContainer()
	c.Add(ws)
	return c
}

func waiverRequestWithToken(method, path, body string) *http.Request {
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	if method != http.MethodGet {
		req.Header.Set("Content-Type", restful.MIME_JSON)
	}
	ctx := context.WithValue(req.Context(), token.CTX_TOKEN_KEY, &token.Token{
		UserName:      "alice",
		NamespaceName: "team-a",
	})
	return req.WithContext(ctx)
}

func TestListQualityWaiversHTTP(t *testing.T) {
	stub := &waiverHTTPStub{}
	h := &ArtifactRestfulApiHandler{svc: stub}
	rec := httptest.NewRecorder()
	req := waiverRequestWithToken(http.MethodGet,
		"/artifact/quality-waivers?service_id=svc-1&environment_id=env-1&kind=sast&active_only=true", "")
	serveWaiverHandlers(h).ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("http=%d body=%s", rec.Code, rec.Body.String())
	}
	if stub.listIn == nil {
		t.Fatal("ListQualityWaivers was not called")
	}
	if stub.listIn.Namespace != "team-a" || stub.listIn.ServiceId != "svc-1" ||
		stub.listIn.EnvironmentId != "env-1" || stub.listIn.Kind != artifact.EVIDENCE_SAST || !stub.listIn.ActiveOnly {
		t.Fatalf("unexpected list request: %+v", stub.listIn)
	}
}

func TestCreateQualityWaiverHTTP(t *testing.T) {
	stub := &waiverHTTPStub{}
	h := &ArtifactRestfulApiHandler{svc: stub}
	body := `{"service_id":"svc-1","environment_id":"env-1","kind":"sast","owner":"alice","reason":"legacy","ticket":"SEC-1","expires_at":"` +
		time.Now().Add(24*time.Hour).Format(time.RFC3339) + `"}`
	rec := httptest.NewRecorder()
	req := waiverRequestWithToken(http.MethodPost, "/artifact/quality-waivers", body)
	serveWaiverHandlers(h).ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("http=%d body=%s", rec.Code, rec.Body.String())
	}
	if stub.createIn == nil {
		t.Fatal("CreateQualityWaiver was not called")
	}
	if stub.createIn.Namespace != "team-a" || stub.createIn.CreatedBy != "alice" ||
		stub.createIn.ServiceId != "svc-1" || stub.createIn.Kind != artifact.EVIDENCE_SAST {
		t.Fatalf("unexpected create request: %+v", stub.createIn)
	}
	var payload map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &payload); err != nil {
		t.Fatalf("response is not JSON: %v", err)
	}
}

func TestRevokeQualityWaiverHTTP(t *testing.T) {
	stub := &waiverHTTPStub{}
	h := &ArtifactRestfulApiHandler{svc: stub}
	rec := httptest.NewRecorder()
	req := waiverRequestWithToken(http.MethodPost, "/artifact/quality-waivers/w-1/revoke", "")
	serveWaiverHandlers(h).ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("http=%d body=%s", rec.Code, rec.Body.String())
	}
	if stub.revokeIn == nil {
		t.Fatal("RevokeQualityWaiver was not called")
	}
	if stub.revokeIn.Id != "w-1" || stub.revokeIn.Namespace != "team-a" || stub.revokeIn.RevokedBy != "alice" {
		t.Fatalf("unexpected revoke request: %+v", stub.revokeIn)
	}
}

func TestApproveQualityWaiverHTTP(t *testing.T) {
	stub := &waiverHTTPStub{}
	h := &ArtifactRestfulApiHandler{svc: stub}
	rec := httptest.NewRecorder()
	req := waiverRequestWithToken(http.MethodPost, "/artifact/quality-waivers/w-1/approve", "")
	serveWaiverHandlers(h).ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("http=%d body=%s", rec.Code, rec.Body.String())
	}
	if stub.approveIn == nil {
		t.Fatal("ApproveQualityWaiver was not called")
	}
	if stub.approveIn.Id != "w-1" || stub.approveIn.Namespace != "team-a" || stub.approveIn.ApprovedBy != "alice" {
		t.Fatalf("unexpected approve request: %+v", stub.approveIn)
	}
}
