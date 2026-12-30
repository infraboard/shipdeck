package api

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/infraboard/shipdeck/server/flow/policy"
	"github.com/infraboard/shipdeck/server/mcenter/token"

	restful "github.com/emicklei/go-restful/v3"
)

type policyHTTPStub struct {
	policy.Service
	evalIn *policy.EvaluatePolicyRequest
}

func (s *policyHTTPStub) EvaluatePolicy(_ context.Context, in *policy.EvaluatePolicyRequest) (*policy.PolicyDecision, error) {
	s.evalIn = in
	return &policy.PolicyDecision{Result: policy.POLICY_EFFECT_ALLOW}, nil
}

func servePolicyHandlers(h *PolicyRestfulApiHandler) http.Handler {
	ws := new(restful.WebService)
	ws.Path("/devsecops_policy")
	ws.Consumes(restful.MIME_JSON).Produces(restful.MIME_JSON)
	ws.Route(ws.POST("/evaluate").To(h.EvaluatePolicy))
	c := restful.NewContainer()
	c.Add(ws)
	return c
}

func TestEvaluatePolicyHTTP(t *testing.T) {
	stub := &policyHTTPStub{}
	h := &PolicyRestfulApiHandler{svc: stub}
	req := httptest.NewRequest(http.MethodPost, "/devsecops_policy/evaluate", strings.NewReader(`{"action":"deploy","input":{"criticality":"high"}}`))
	req.Header.Set("Content-Type", restful.MIME_JSON)
	req = req.WithContext(context.WithValue(req.Context(), token.CTX_TOKEN_KEY, &token.Token{UserName: "alice", NamespaceName: "team-a"}))
	rec := httptest.NewRecorder()
	servePolicyHandlers(h).ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("http=%d body=%s", rec.Code, rec.Body.String())
	}
	if stub.evalIn == nil || stub.evalIn.Namespace != "team-a" || stub.evalIn.Action != "deploy" || stub.evalIn.Input["criticality"] != "high" {
		t.Fatalf("unexpected evaluate request: %+v", stub.evalIn)
	}
}
