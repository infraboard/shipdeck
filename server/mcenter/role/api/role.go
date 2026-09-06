package api

import (
	"github.com/infraboard/shipdeck/server/mcenter/authz"
	"github.com/infraboard/shipdeck/server/mcenter/permission"
	"github.com/infraboard/shipdeck/server/mcenter/role"

	"github.com/emicklei/go-restful/v3"
	"github.com/gin-gonic/gin/binding"
	"github.com/infraboard/mcube/v2/exception"
	"github.com/infraboard/mcube/v2/http/restful/response"
)

func (h *RoleRestfulApiHandler) QueryRole(r *restful.Request, w *restful.Response) {
	// 1. 获取用户的请求参数， 参数在Body里面
	req := role.NewQueryRoleRequest()
	if err := binding.Query.Bind(r.Request, req); err != nil {
		response.Failed(w, err)
		return
	}

	// 2. 执行逻辑
	tk, err := h.svc.QueryRole(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}

	// 3. 返回响应
	response.Success(w, tk)
}

func (h *RoleRestfulApiHandler) DescribeRole(r *restful.Request, w *restful.Response) {
	// 1. 获取用户的请求参数， 参数在Body里面
	req := role.NewDescribeRoleRequest()
	if err := req.SetIdByString(r.PathParameter("id")); err != nil {
		response.Failed(w, exception.NewBadRequest("parse id error, %s", err))
		return
	}

	// 2. 执行逻辑
	tk, err := h.svc.DescribeRole(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}

	// 3. 返回响应
	response.Success(w, tk)
}

func (h *RoleRestfulApiHandler) CreateRole(r *restful.Request, w *restful.Response) {
	// 1. 获取用户的请求参数， 参数在Body里面
	req := role.NewCreateRoleRequest()

	err := r.ReadEntity(req)
	if err != nil {
		response.Failed(w, err)
		return
	}

	// 2. 执行逻辑
	tk, err := h.svc.CreateRole(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}

	// 3. 返回响应
	response.Success(w, tk)
}

func (h *RoleRestfulApiHandler) UpdateRole(r *restful.Request, w *restful.Response) {
	req := role.NewUpdateRoleRequest()
	if err := r.ReadEntity(req); err != nil {
		response.Failed(w, err)
		return
	}

	ins, err := h.svc.UpdateRole(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}

	response.Success(w, ins)
}

func (h *RoleRestfulApiHandler) DeleteRole(r *restful.Request, w *restful.Response) {
	req := role.NewDeleteRoleRequest()
	if err := r.ReadEntity(req); err != nil {
		response.Failed(w, exception.NewBadRequest("parse id error, %s", err))
		return
	}

	u, err := h.svc.DeleteRole(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}

	response.Success(w, u)
}

type rolePermissionsBody struct {
	PermCodes []string `json:"perm_codes"`
}

func (h *RoleRestfulApiHandler) ListRolePermissions(r *restful.Request, w *restful.Response) {
	idReq := role.NewDescribeRoleRequest()
	if err := idReq.SetIdByString(r.PathParameter("id")); err != nil {
		response.Failed(w, exception.NewBadRequest("parse id error, %s", err))
		return
	}
	req := permission.NewListRolePermissionsRequest(idReq.Id)
	codes, err := h.permSvc.ListRolePermissions(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	preview := authz.PreviewUI(codes)
	response.Success(w, map[string]any{
		"role_id":       req.RoleId,
		"perm_codes":    codes,
		"ui_actions":    preview.UIActions,
		"visible_menus": preview.VisibleMenus,
		"menu_tree":     preview.MenuTree,
	})
}

func (h *RoleRestfulApiHandler) SetRolePermissions(r *restful.Request, w *restful.Response) {
	var body rolePermissionsBody
	if err := r.ReadEntity(&body); err != nil {
		response.Failed(w, err)
		return
	}
	req := permission.NewSetRolePermissionsRequest(0, body.PermCodes)
	idReq := role.NewDescribeRoleRequest()
	if err := idReq.SetIdByString(r.PathParameter("id")); err != nil {
		response.Failed(w, exception.NewBadRequest("parse id error, %s", err))
		return
	}
	req.RoleId = idReq.Id
	if err := h.permSvc.SetRolePermissions(r.Request.Context(), req); err != nil {
		response.Failed(w, err)
		return
	}
	codes, err := h.permSvc.ListRolePermissions(r.Request.Context(), permission.NewListRolePermissionsRequest(req.RoleId))
	if err != nil {
		response.Failed(w, err)
		return
	}
	preview := authz.PreviewUI(codes)
	response.Success(w, map[string]any{
		"role_id":       req.RoleId,
		"perm_codes":    codes,
		"ui_actions":    preview.UIActions,
		"visible_menus": preview.VisibleMenus,
		"menu_tree":     preview.MenuTree,
	})
}

type RoleSet struct {
	Total int64        `json:"total" description:"总数"`
	Items []*role.Role `json:"items" description:"列表项"`
}
