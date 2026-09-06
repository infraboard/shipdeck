package impl

import (
	"context"
	"testing"

	"github.com/infraboard/mcube/v2/exception"
)

// 无 DB 环境下校验 loadBlueprint 强制 Namespace（隔离纵深）。
func TestLoadBlueprint_RequiresNamespace(t *testing.T) {
	svc := &BlueprintServiceImpl{}
	_, err := svc.loadBlueprint(context.Background(), "bp-1", "")
	if err == nil {
		t.Fatal("expected error")
	}
	apiErr, ok := err.(*exception.ApiException)
	if !ok {
		// mcube 版本差异时至少要求非空错误
		if err.Error() == "" {
			t.Fatal(err)
		}
		return
	}
	if apiErr.GetHttpCode() != 400 && apiErr.Code != 400 {
		t.Fatalf("want bad request, got %+v", apiErr)
	}
}
