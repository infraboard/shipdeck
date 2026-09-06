package api

import (
	"strconv"
	"strings"

	"github.com/infraboard/shipdeck/server/mcenter/token"
	"github.com/infraboard/shipdeck/server/mcenter/token/encryption"
	deployconfig "github.com/infraboard/shipdeck/server/mdeploy/deploy_config"

	"github.com/emicklei/go-restful/v3"
	"github.com/gin-gonic/gin/binding"
	"github.com/infraboard/mcube/v2/exception"
	"github.com/infraboard/mcube/v2/http/restful/response"
)

func (h *DeployConfigRestfulApiHandler) Catalog(r *restful.Request, w *restful.Response) {
	response.Success(w, deployconfig.DefaultDeployConfigCatalog())
}

func nsFromToken(r *restful.Request) string {
	if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil {
		return tk.CurrentNamespace()
	}
	return ""
}

func userFromToken(r *restful.Request) string {
	if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil {
		return tk.UserName
	}
	return ""
}

func (h *DeployConfigRestfulApiHandler) CreateConfigBlock(r *restful.Request, w *restful.Response) {
	req := deployconfig.NewCreateConfigBlockRequest()
	if err := r.ReadEntity(req); err != nil {
		response.Failed(w, err)
		return
	}
	req.CreateBy = userFromToken(r)
	if req.Namespace == "" {
		req.Namespace = nsFromToken(r)
	}
	ins, err := h.svc.CreateConfigBlock(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, ins)
}

func (h *DeployConfigRestfulApiHandler) UpdateConfigBlock(r *restful.Request, w *restful.Response) {
	req := &deployconfig.UpdateConfigBlockRequest{}
	if err := r.ReadEntity(req); err != nil {
		response.Failed(w, err)
		return
	}
	req.ConfigBlockId = r.PathParameter("id")
	req.Namespace = nsFromToken(r)
	req.UpdateBy = userFromToken(r)
	ins, err := h.svc.UpdateConfigBlock(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, ins)
}

func (h *DeployConfigRestfulApiHandler) UpdateConfigBlockMeta(r *restful.Request, w *restful.Response) {
	req := &deployconfig.UpdateConfigBlockMetaRequest{}
	if err := r.ReadEntity(req); err != nil {
		response.Failed(w, err)
		return
	}
	req.ConfigBlockId = r.PathParameter("id")
	req.Namespace = nsFromToken(r)
	req.UpdateBy = userFromToken(r)
	ins, err := h.svc.UpdateConfigBlockMeta(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, ins)
}

func (h *DeployConfigRestfulApiHandler) QueryConfigBlock(r *restful.Request, w *restful.Response) {
	req := deployconfig.NewQueryConfigBlockRequest()
	if err := binding.Query.Bind(r.Request, req); err != nil {
		response.Failed(w, err)
		return
	}
	if req.Namespace == "" {
		req.Namespace = nsFromToken(r)
	}
	set, err := h.svc.QueryConfigBlock(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, &ConfigBlockSet{Total: set.Total, Items: set.Items})
}

func (h *DeployConfigRestfulApiHandler) DescribeConfigBlock(r *restful.Request, w *restful.Response) {
	req := &deployconfig.DescribeConfigBlockRequest{
		ConfigBlockId: r.PathParameter("id"),
		Namespace:     nsFromToken(r),
	}
	ins, err := h.svc.DescribeConfigBlock(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, ins)
}

func (h *DeployConfigRestfulApiHandler) DisableConfigBlock(r *restful.Request, w *restful.Response) {
	req := &deployconfig.DisableConfigBlockRequest{
		ConfigBlockId: r.PathParameter("id"),
		Namespace:     nsFromToken(r),
		UpdateBy:      userFromToken(r),
	}
	ins, err := h.svc.DisableConfigBlock(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, ins)
}

func (h *DeployConfigRestfulApiHandler) DeleteConfigBlock(r *restful.Request, w *restful.Response) {
	req := &deployconfig.DeleteConfigBlockRequest{
		ConfigBlockId: r.PathParameter("id"),
		Namespace:     nsFromToken(r),
		Operator:      userFromToken(r),
	}
	ins, err := h.svc.DeleteConfigBlock(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, ins)
}

func (h *DeployConfigRestfulApiHandler) QueryAvailableBlocks(r *restful.Request, w *restful.Response) {
	req := deployconfig.NewQueryAvailableBlocksRequest()
	if err := binding.Query.Bind(r.Request, req); err != nil {
		response.Failed(w, err)
		return
	}
	if req.Namespace == "" {
		req.Namespace = nsFromToken(r)
	}
	set, err := h.svc.QueryAvailableBlocks(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, &ConfigBlockSet{Total: set.Total, Items: set.Items})
}

func (h *DeployConfigRestfulApiHandler) QueryBlockRevisions(r *restful.Request, w *restful.Response) {
	req := deployconfig.NewQueryBlockRevisionsRequest()
	req.ConfigBlockId = r.PathParameter("id")
	req.Namespace = nsFromToken(r)
	set, err := h.svc.QueryBlockRevisions(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, &ConfigBlockRevisionSet{Total: set.Total, Items: set.Items})
}

func (h *DeployConfigRestfulApiHandler) DescribeBlockRevision(r *restful.Request, w *restful.Response) {
	rev, _ := strconv.ParseUint(r.PathParameter("rev"), 10, 64)
	req := &deployconfig.DescribeBlockRevisionRequest{
		ConfigBlockId: r.PathParameter("id"),
		Revision:      rev,
		Namespace:     nsFromToken(r),
	}
	ins, err := h.svc.DescribeBlockRevision(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, ins)
}

func (h *DeployConfigRestfulApiHandler) DiffBlockRevisions(r *restful.Request, w *restful.Response) {
	from, _ := strconv.ParseUint(r.QueryParameter("from"), 10, 64)
	to, _ := strconv.ParseUint(r.QueryParameter("to"), 10, 64)
	req := &deployconfig.DiffBlockRevisionsRequest{
		ConfigBlockId: r.PathParameter("id"),
		From:          from,
		To:            to,
		Namespace:     nsFromToken(r),
	}
	out, err := h.svc.DiffBlockRevisions(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, out)
}

func (h *DeployConfigRestfulApiHandler) RollbackConfigBlock(r *restful.Request, w *restful.Response) {
	req := &deployconfig.RollbackConfigBlockRequest{}
	if err := r.ReadEntity(req); err != nil {
		response.Failed(w, err)
		return
	}
	req.ConfigBlockId = r.PathParameter("id")
	req.Namespace = nsFromToken(r)
	req.UpdateBy = userFromToken(r)
	ins, err := h.svc.RollbackConfigBlock(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, ins)
}

func (h *DeployConfigRestfulApiHandler) DescribeBlockRevisionRefs(r *restful.Request, w *restful.Response) {
	rev, _ := strconv.ParseUint(r.PathParameter("rev"), 10, 64)
	req := &deployconfig.DescribeBlockRevisionRefsRequest{
		ConfigBlockId: r.PathParameter("id"),
		Revision:      rev,
		Namespace:     nsFromToken(r),
	}
	out, err := h.svc.DescribeBlockRevisionRefs(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, out)
}

func (h *DeployConfigRestfulApiHandler) CreateAttachment(r *restful.Request, w *restful.Response) {
	req := &deployconfig.CreateAttachmentRequest{}
	if err := r.ReadEntity(req); err != nil {
		response.Failed(w, err)
		return
	}
	req.CreateBy = userFromToken(r)
	if req.Namespace == "" {
		req.Namespace = nsFromToken(r)
	}
	// 默认启用
	if !req.Enabled {
		req.Enabled = true
	}
	ins, err := h.svc.CreateAttachment(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, ins)
}

func (h *DeployConfigRestfulApiHandler) UpdateAttachment(r *restful.Request, w *restful.Response) {
	req := &deployconfig.UpdateAttachmentRequest{}
	if err := r.ReadEntity(req); err != nil {
		response.Failed(w, err)
		return
	}
	req.AttachmentId = r.PathParameter("id")
	req.Namespace = nsFromToken(r)
	req.UpdateBy = userFromToken(r)
	ins, err := h.svc.UpdateAttachment(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, ins)
}

func (h *DeployConfigRestfulApiHandler) DeleteAttachment(r *restful.Request, w *restful.Response) {
	req := &deployconfig.DeleteAttachmentRequest{
		AttachmentId: r.PathParameter("id"),
		Namespace:    nsFromToken(r),
		Operator:     userFromToken(r),
	}
	ins, err := h.svc.DeleteAttachment(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, ins)
}

func (h *DeployConfigRestfulApiHandler) QueryAttachments(r *restful.Request, w *restful.Response) {
	req := deployconfig.NewQueryAttachmentsRequest()
	if err := binding.Query.Bind(r.Request, req); err != nil {
		response.Failed(w, err)
		return
	}
	if req.Namespace == "" {
		req.Namespace = nsFromToken(r)
	}
	set, err := h.svc.QueryAttachments(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, &ConfigAttachmentSet{Total: set.Total, Items: set.Items})
}

func (h *DeployConfigRestfulApiHandler) DescribeByDeployUnit(r *restful.Request, w *restful.Response) {
	req := &deployconfig.DescribeByDeployUnitRequest{
		DeployUnitId: r.QueryParameter("deploy_unit_id"),
		Namespace:    nsFromToken(r),
	}
	ins, err := h.svc.DescribeByDeployUnit(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, ins)
}

func (h *DeployConfigRestfulApiHandler) PreviewEffectiveConfig(r *restful.Request, w *restful.Response) {
	req := &deployconfig.PreviewEffectiveConfigRequest{
		DeployUnitId: r.QueryParameter("deploy_unit_id"),
		MaskSecret:   true,
		Namespace:    nsFromToken(r),
	}
	if v := r.QueryParameter("mask_secret"); v != "" {
		if parsed, err := strconv.ParseBool(v); err == nil {
			req.MaskSecret = parsed
		}
	}
	accept := r.HeaderParameter(encryption.HeaderAcceptSealed)
	wantsSealed := encryption.WantsSealed(accept)
	// API Key / Runtime：禁止明文解开；允许 Accept-Sealed: jwe + mask_secret=false 走字段密封。
	if !req.MaskSecret {
		if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil && tk.IsAPIToken() {
			if !wantsSealed {
				response.Failed(w, exception.NewBadRequest(
					"api_key_mask_required: API Key/Runtime 不允许明文 mask_secret=false；请脱敏预览，或带 Accept-Sealed: jwe 取密封生效配置，或经 POST /secret/{id}/resolve 取密",
				))
				return
			}
		}
	}
	if v := strings.TrimSpace(r.QueryParameter("release_no")); v != "" {
		if n, err := strconv.ParseUint(v, 10, 64); err == nil {
			req.ReleaseNo = &n
		}
	}
	out, err := h.svc.PreviewEffectiveConfig(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	if !req.MaskSecret && wantsSealed {
		if err := deployconfig.SealSensitiveEffectiveFields(r.Request.Context(), accept, out); err != nil {
			response.Failed(w, err)
			return
		}
		w.AddHeader(encryption.HeaderContentSealed, encryption.AcceptJWE)
		w.AddHeader("Cache-Control", "no-store")
		kid := ""
		for _, sv := range out.EnvSealed {
			if sv != nil && sv.Kid != "" {
				kid = sv.Kid
				break
			}
		}
		if kid == "" {
			for _, sv := range out.FilesContentSealed {
				if sv != nil && sv.Kid != "" {
					kid = sv.Kid
					break
				}
			}
		}
		if kid != "" {
			w.AddHeader(encryption.HeaderEncKid, kid)
		}
	}
	response.Success(w, out)
}

func (h *DeployConfigRestfulApiHandler) PublishConfig(r *restful.Request, w *restful.Response) {
	req := &deployconfig.PublishConfigRequest{}
	if err := r.ReadEntity(req); err != nil {
		response.Failed(w, err)
		return
	}
	req.Namespace = nsFromToken(r)
	req.UpdateBy = userFromToken(r)
	ins, err := h.svc.PublishConfig(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, ins)
}

func (h *DeployConfigRestfulApiHandler) QueryConfigReleases(r *restful.Request, w *restful.Response) {
	req := deployconfig.NewQueryConfigReleasesRequest()
	if err := binding.Query.Bind(r.Request, req); err != nil {
		response.Failed(w, err)
		return
	}
	if req.Namespace == "" {
		req.Namespace = nsFromToken(r)
	}
	set, err := h.svc.QueryConfigReleases(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, &ConfigReleaseSet{Total: set.Total, Items: set.Items})
}

func (h *DeployConfigRestfulApiHandler) DescribeConfigRelease(r *restful.Request, w *restful.Response) {
	req := &deployconfig.DescribeConfigReleaseRequest{
		ReleaseId: r.PathParameter("id"),
		Namespace: nsFromToken(r),
	}
	ins, err := h.svc.DescribeConfigRelease(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, ins)
}

func (h *DeployConfigRestfulApiHandler) RollbackUnitConfig(r *restful.Request, w *restful.Response) {
	req := &deployconfig.RollbackUnitConfigRequest{}
	if err := r.ReadEntity(req); err != nil {
		response.Failed(w, err)
		return
	}
	req.Namespace = nsFromToken(r)
	req.UpdateBy = userFromToken(r)
	ins, err := h.svc.RollbackUnitConfig(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, ins)
}

func (h *DeployConfigRestfulApiHandler) CopyPreview(r *restful.Request, w *restful.Response) {
	req := &deployconfig.CopyPreviewRequest{}
	if err := binding.Query.Bind(r.Request, req); err != nil {
		response.Failed(w, err)
		return
	}
	if req.Namespace == "" {
		req.Namespace = nsFromToken(r)
	}
	out, err := h.svc.CopyPreview(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, out)
}

func (h *DeployConfigRestfulApiHandler) CopyApply(r *restful.Request, w *restful.Response) {
	req := &deployconfig.CopyApplyRequest{}
	if err := r.ReadEntity(req); err != nil {
		response.Failed(w, err)
		return
	}
	if req.Namespace == "" {
		req.Namespace = nsFromToken(r)
	}
	req.CreateBy = userFromToken(r)
	out, err := h.svc.CopyApply(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, out)
}

func (h *DeployConfigRestfulApiHandler) DescribeEffectiveConfigPolicy(r *restful.Request, w *restful.Response) {
	req := &deployconfig.DescribeEffectiveConfigPolicyRequest{
		EnvironmentId: r.QueryParameter("environment_id"),
		Namespace:     nsFromToken(r),
	}
	ins, err := h.svc.DescribeEffectiveConfigPolicy(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, ins)
}

func (h *DeployConfigRestfulApiHandler) QueryConfigPolicy(r *restful.Request, w *restful.Response) {
	req := deployconfig.NewQueryConfigPolicyRequest()
	if err := binding.Query.Bind(r.Request, req); err != nil {
		response.Failed(w, err)
		return
	}
	if req.Namespace == "" {
		req.Namespace = nsFromToken(r)
	}
	set, err := h.svc.QueryConfigPolicy(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, &ConfigPolicySet{Total: set.Total, Items: set.Items})
}

func (h *DeployConfigRestfulApiHandler) EnsureConfigPolicy(r *restful.Request, w *restful.Response) {
	req := &deployconfig.EnsureConfigPolicyRequest{}
	if err := r.ReadEntity(req); err != nil {
		response.Failed(w, err)
		return
	}
	req.CreateBy = userFromToken(r)
	if req.Namespace == "" {
		req.Namespace = nsFromToken(r)
	}
	ins, err := h.svc.EnsureConfigPolicy(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, ins)
}

func (h *DeployConfigRestfulApiHandler) UpdateConfigPolicy(r *restful.Request, w *restful.Response) {
	req := &deployconfig.UpdateConfigPolicyRequest{}
	if err := r.ReadEntity(req); err != nil {
		response.Failed(w, err)
		return
	}
	req.PolicyId = r.PathParameter("id")
	req.UpdateBy = userFromToken(r)
	ins, err := h.svc.UpdateConfigPolicy(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, ins)
}

func (h *DeployConfigRestfulApiHandler) DeleteConfigPolicy(r *restful.Request, w *restful.Response) {
	req := &deployconfig.DeleteConfigPolicyRequest{
		PolicyId: r.PathParameter("id"),
		Operator: userFromToken(r),
	}
	ins, err := h.svc.DeleteConfigPolicy(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, ins)
}
