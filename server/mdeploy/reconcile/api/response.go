package api

import (
	"github.com/emicklei/go-restful/v3"

	"github.com/infraboard/mcube/v2/http/restful/response"
)

// writeSuccess 统一用平台既有响应封装（与其它接口一致 ✓）。
func writeSuccess(w *restful.Response, data any) {
	response.Success(w, data)
}
