package agent

import (
	"net/http"
	"testing"

	"github.com/infraboard/mcube/v2/exception"
)

func TestHTTPStatusOfDrainingIsConflict(t *testing.T) {
	if HTTPStatusOf(CodeAgentDraining) != http.StatusConflict {
		t.Fatalf("draining http=%d", HTTPStatusOf(CodeAgentDraining))
	}
	if HTTPStatusOf(CodeScheduleNoCandidate) != http.StatusConflict {
		t.Fatal("no candidate should be 409")
	}
	if HTTPStatusOf(CodePresenceUnavailable) != http.StatusServiceUnavailable {
		t.Fatal("presence down should be 503")
	}
	if HTTPStatusOf(CodeQueueFull) != http.StatusTooManyRequests {
		t.Fatal("queue full should be 429")
	}
}

func TestAsAPIExceptionReasonIsStableCode(t *testing.T) {
	err := AsAPIException(NewError(CodeAgentDraining, "draining"))
	api, ok := err.(*exception.ApiException)
	if !ok {
		t.Fatalf("got %T", err)
	}
	if api.GetHttpCode() != http.StatusConflict {
		t.Fatalf("http=%d", api.GetHttpCode())
	}
	if api.GetReason() != CodeAgentDraining {
		t.Fatalf("reason=%s", api.GetReason())
	}
	if api.Message != "draining" {
		t.Fatalf("msg=%s", api.Message)
	}
}

func TestAsAPIExceptionPassthrough(t *testing.T) {
	var orig error = exception.NewBadRequest("x")
	if AsAPIException(orig) != orig {
		t.Fatal("api exception should pass through")
	}
}
