package policy

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestOPAClientEvaluate(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/data/shipdeck/gate/decision" {
			t.Fatalf("unexpected path %s", r.URL.Path)
		}
		var body struct {
			Input map[string]any `json:"input"`
		}
		_ = json.NewDecoder(r.Body).Decode(&body)
		if body.Input["action"] != "apprelease.stage.gate" || body.Input["quality_blocked"] != true {
			t.Fatalf("unexpected input: %+v", body.Input)
		}
		_, _ = w.Write([]byte(`{"result":{"effect":"deny","rule_id":"gate.quality_blocked","message":"blocked"}}`))
	}))
	defer ts.Close()
	c := &OPAClient{BaseURL: ts.URL}
	dec, err := c.Evaluate(context.Background(), "apprelease.stage.gate", map[string]any{"quality_blocked": true})
	if err != nil {
		t.Fatal(err)
	}
	if dec.Engine != "opa" || dec.Result != POLICY_EFFECT_DENY || dec.RuleId != "gate.quality_blocked" || dec.InputDigest == "" {
		t.Fatalf("unexpected decision: %+v", dec)
	}
}

func TestOPAClientRejectsInvalidResult(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`{"result":{"effect":"explode"}}`))
	}))
	defer ts.Close()
	if _, err := (&OPAClient{BaseURL: ts.URL}).Evaluate(context.Background(), "a", nil); err == nil {
		t.Fatal("invalid effect must be rejected")
	}
}
