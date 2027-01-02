package mdeploy_test

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// closedHandlers must not have OpenAPI(true) in the same Route() block (docs/AI_CD_FIRST_CLASS.md §4.1).
var closedHandlers = []struct {
	rel string
	doc string
}{
	{"apprelease/api/api.go", "阶段准入通过"},
	{"apprelease/api/api.go", "阶段准入驳回"},
	{"apprelease/api/api.go", "ApprovalTicket 通过"},
	{"apprelease/api/api.go", "ApprovalTicket 驳回"},
	{"release_program/api/api.go", "创建全链路发布"},
	{"service_deploy/api/api.go", "创建部署记录"},
	{"space_release_policy/api/api.go", "创建或更新空间发版策略"},
	{"deploy_control/api/api.go", "部署管控预检"},
	{"deploy_control/api/api.go", "管控策略列表"},
	{"deploy_control/api/api.go", "生效管控策略"},
	{"deploy_control/api/api.go", "管控策略详情"},
	{"deploy_control/api/api.go", "变更窗口 / 封网列表"},
	{"deploy_control/api/api.go", "窗口详情"},
	{"deploy_control/api/api.go", "破窗审计列表"},
	{"deploy_control/api/api.go", "破窗审计详情"},
	{"deploy_control/api/api.go", "审阅破窗审计记录"},
	{"deploy_unit/api/api.go", "创建部署单元"},
	{"deploy_unit/api/api.go", "更新部署单元"},
	{"deploy_unit/api/api.go", "删除部署单元"},
	{"deploy_unit/api/api.go", "保存部署配置"},
	{"deploy_unit/api/api.go", "标记运行面已释放"},
	{"gateway/api/api.go", "登记网关"},
	{"gateway/api/api.go", "更新网关"},
	{"gateway/api/api.go", "删除网关"},
	{"../artifact/artifact/api/api.go", "创建或更新空间质量门禁策略"},
	{"../flow/space_build_policy/api/api.go", "创建或更新空间构建策略"},
}

func TestPavedRoadClosedRoutesHaveNoOpenAPI(t *testing.T) {
	_, thisFile, _, _ := runtime.Caller(0)
	root := filepath.Dir(thisFile)
	for _, c := range closedHandlers {
		raw, err := os.ReadFile(filepath.Join(root, c.rel))
		if err != nil {
			t.Fatalf("read %s: %v", c.rel, err)
		}
		block, ok := routeBlockContainingDoc(string(raw), c.doc)
		if !ok {
			t.Errorf("%s: Doc %q not found", c.rel, c.doc)
			continue
		}
		if strings.Contains(block, "OpenAPI(true)") {
			t.Errorf("%s Doc %q still OpenAPI(true) (must be closed for API Key)", c.rel, c.doc)
		}
	}
}

func TestPavedRoadAdmitStillAudited(t *testing.T) {
	_, thisFile, _, _ := runtime.Caller(0)
	raw, err := os.ReadFile(filepath.Join(filepath.Dir(thisFile), "apprelease/api/api.go"))
	if err != nil {
		t.Fatal(err)
	}
	block, ok := routeBlockContainingDoc(string(raw), "阶段准入通过")
	if !ok {
		t.Fatal("admit route missing")
	}
	if !strings.Contains(block, "RequiredAudit(true)") {
		t.Fatal("admit must stay RequiredAudit")
	}
}

func routeBlockContainingDoc(src, docSnippet string) (string, bool) {
	idx := strings.Index(src, `Doc("`+docSnippet)
	if idx < 0 {
		return "", false
	}
	start := strings.LastIndex(src[:idx], "ws.Route(")
	if start < 0 {
		return "", false
	}
	rest := src[start:]
	end := strings.Index(rest, "\n\n\tws.Route(")
	if end < 0 {
		end = strings.Index(rest, "\n\n\treturn")
	}
	if end < 0 {
		end = len(rest)
	}
	return rest[:end], true
}
