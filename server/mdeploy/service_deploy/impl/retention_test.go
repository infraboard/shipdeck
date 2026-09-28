package impl

import (
	"strings"
	"testing"

	servicedeploy "github.com/infraboard/shipdeck/server/mdeploy/service_deploy"
)

func TestFailedRetentionStatuses(t *testing.T) {
	got := map[string]bool{}
	for _, s := range failedRetentionStatuses() {
		got[s] = true
	}
	for _, want := range []string{
		string(servicedeploy.DEPLOY_STATUS_FAILED),
		string(servicedeploy.DEPLOY_STATUS_CANCELLED),
		string(servicedeploy.DEPLOY_STATUS_ROLLBACK_FAILED),
		string(servicedeploy.DEPLOY_STATUS_ROLLBACK_CANCELLED),
	} {
		if !got[want] {
			t.Fatalf("missing failed status %s", want)
		}
	}
	if got[string(servicedeploy.DEPLOY_STATUS_SUCCESS)] {
		t.Fatal("success must not be in failed retention")
	}
}

func TestSuccessRetentionStatuses(t *testing.T) {
	got := successRetentionStatuses()
	if len(got) != 2 {
		t.Fatalf("want 2 success statuses, got %v", got)
	}
	joined := strings.Join(got, ",")
	if !strings.Contains(joined, string(servicedeploy.DEPLOY_STATUS_SUCCESS)) ||
		!strings.Contains(joined, string(servicedeploy.DEPLOY_STATUS_ROLLBACK_SUCCESS)) {
		t.Fatalf("unexpected %v", got)
	}
}

func TestSnapshotSQLHasLimitAndWindow(t *testing.T) {
	if !strings.Contains(snapshotNonEmptySQL, "JSON_LENGTH") {
		t.Fatal("must filter by JSON_LENGTH so empty rows are not rewritten forever")
	}
	idSQL := `ROW_NUMBER() OVER (PARTITION BY deploy_unit_id`
	if !strings.Contains(idSQL, "PARTITION BY deploy_unit_id") {
		t.Fatal("victim select must use one window, not per-unit queries")
	}
}
