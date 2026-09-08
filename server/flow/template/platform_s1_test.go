package template

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/infraboard/shipdeck/server/flow/task"
)

type stubBroker struct {
	fail map[TokenBrokerKind]error
	ok   map[TokenBrokerKind]*TokenBrokerMintResult
}

func (s stubBroker) Mint(_ context.Context, req *TokenBrokerMintRequest) (*TokenBrokerMintResult, error) {
	if req == nil {
		return nil, errNil
	}
	if err, hit := s.fail[req.Kind]; hit {
		return nil, err
	}
	if res, hit := s.ok[req.Kind]; hit {
		return res, nil
	}
	return &TokenBrokerMintResult{Kind: req.Kind, Token: "t", ExpiresAt: time.Now().Add(time.Minute)}, nil
}

var errNil = errString("nil req")
var errMissing = errString("secret missing")

type errString string

func (e errString) Error() string { return string(e) }

func TestApplyS1TokenBrokerGate_FailClearsEligible(t *testing.T) {
	runParams := RunParamNameSet(nil)
	src := []*task.Task{sampleTask("push", "image_push", "ci")}
	ForcePlatformRunnerEnv(src[0], DefaultPlatformRunnerEnv)
	src[0].InputParamsTemplate["password"] = "${secret:registry}"
	meta := BuildForkMetaFromTasks(&Template{ID: "src"}, "u", src, runParams)
	StampPlatformEligibility(src, meta, runParams)
	if !TaskStampedPlatformEligible(src[0]) {
		t.Fatal("precondition")
	}
	broker := stubBroker{fail: map[TokenBrokerKind]error{TokenBrokerRegistry: errMissing}}
	if err := ApplyS1TokenBrokerGate(context.Background(), src, "shop", "tid", broker); err != nil {
		t.Fatal(err)
	}
	if TaskStampedPlatformEligible(src[0]) {
		t.Fatal("must clear eligible on mint fail")
	}
	if !strings.EqualFold(src[0].Extras[ExtraPlatformS1Deny], "true") {
		t.Fatal("expected s1 deny")
	}
}

func TestApplyS1TokenBrokerGate_OK(t *testing.T) {
	runParams := RunParamNameSet(nil)
	src := []*task.Task{sampleTask("push", "image_push", "ci")}
	ForcePlatformRunnerEnv(src[0], DefaultPlatformRunnerEnv)
	src[0].InputParamsTemplate["password"] = "${secret:registry}"
	meta := BuildForkMetaFromTasks(&Template{ID: "src"}, "u", src, runParams)
	StampPlatformEligibility(src, meta, runParams)
	broker := stubBroker{}
	if err := ApplyS1TokenBrokerGate(context.Background(), src, "shop", "tid", broker); err != nil {
		t.Fatal(err)
	}
	if !TaskStampedPlatformEligible(src[0]) {
		t.Fatal("must keep eligible")
	}
	if src[0].Extras[ExtraPlatformS1Minted] != "true" {
		t.Fatal("expected minted stamp")
	}
}

func TestCollectPlatformCIBrokerKinds(t *testing.T) {
	t0 := sampleTask("a", "j", "ci")
	t0.InputParamsTemplate["x"] = "${devops_api_token.value} ${secret:registry}"
	kinds := CollectPlatformCIBrokerKinds(t0)
	if len(kinds) != 2 {
		t.Fatalf("got %v", kinds)
	}
}

func TestSecretMaterialTokenBroker_Redeem(t *testing.T) {
	b := &SecretMaterialTokenBroker{}
	b.tickets.Store("t1", brokerTicket{
		Material:  "secret",
		ExpiresAt: time.Now().Add(time.Minute),
	})
	got, err := b.Redeem("t1")
	if err != nil || got != "secret" {
		t.Fatalf("got %q %v", got, err)
	}
	b.tickets.Store("t2", brokerTicket{
		Material:  "x",
		ExpiresAt: time.Now().Add(-time.Second),
	})
	if _, err := b.Redeem("t2"); err == nil {
		t.Fatal("expired must fail")
	}
}
