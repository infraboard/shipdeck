package assistant

import (
	"context"
	"fmt"
	"strings"

	"github.com/infraboard/mcube/v2/exception"
	"github.com/infraboard/shipdeck/server/mcenter/token"
)

// EnforceAPIKeyNamespace 设计 M2：API Key 请求的 namespace 须与凭证绑定空间一致。
// namespace 为空时回填绑定空间；不一致则 BadRequest。
func EnforceAPIKeyNamespace(ctx context.Context, namespace *string) error {
	if namespace == nil {
		return nil
	}
	tk := token.GetTokenFromCtx(ctx)
	if tk == nil || !tk.IsAPIToken() {
		return nil
	}
	bound := strings.TrimSpace(tk.CurrentNamespace())
	want := strings.TrimSpace(*namespace)
	if want == "" {
		*namespace = bound
		return nil
	}
	if bound != "" && want != bound {
		return exception.NewBadRequest(
			"namespace %q 与 API Key 绑定空间 %q 不一致（设计 M2）", want, bound)
	}
	return nil
}

// FormatNamespaceMismatch 供 MCP 客户端本地校验文案。
func FormatNamespaceMismatch(configured, bound string) string {
	return fmt.Sprintf("SHIPDECK_NAMESPACE=%q 与 Key 绑定空间 %q 不一致（设计 M2）", configured, bound)
}
