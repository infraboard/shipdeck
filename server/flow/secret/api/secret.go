package api

import (
	"net/http"
	"strconv"
	"strings"

	"github.com/infraboard/shipdeck/server/flow/secret"
	"github.com/infraboard/shipdeck/server/mcenter/namespace"
	"github.com/infraboard/shipdeck/server/mcenter/token"
	"github.com/infraboard/shipdeck/server/mcenter/token/encryption"

	"github.com/emicklei/go-restful/v3"
	"github.com/gin-gonic/gin/binding"
	"github.com/infraboard/mcube/v2/exception"
	"github.com/infraboard/mcube/v2/http/restful/response"
)

func (h *SecretRestfulApiHandler) GetSecretCatalog(r *restful.Request, w *restful.Response) {
	response.Success(w, h.svc.SecretCatalog())
}

func (h *SecretRestfulApiHandler) GetStorageStatus(r *restful.Request, w *restful.Response) {
	refresh := strings.EqualFold(r.QueryParameter("refresh"), "true") || r.QueryParameter("refresh") == "1"
	response.Success(w, h.svc.StorageStatus(r.Request.Context(), refresh))
}

func (h *SecretRestfulApiHandler) QuerySecret(r *restful.Request, w *restful.Response) {
	req := secret.NewQuerySecretRequest()
	if err := binding.Query.Bind(r.Request, req); err != nil {
		response.Failed(w, err)
		return
	}
	explicitNS := strings.TrimSpace(req.Namespace)
	if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil {
		req.Namespace = tk.CurrentNamespace()
	}
	// 允许显式查询系统空间 Secret（环境凭证等平台共享资源）
	if explicitNS == namespace.SYSTEM_NS_CODE {
		req.Namespace = namespace.SYSTEM_NS_CODE
	}

	set, err := h.svc.QuerySecret(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}

	response.Success(w, &SecretSet{
		Total: set.Total,
		Items: set.Items,
	})
}

func (h *SecretRestfulApiHandler) GetSecret(r *restful.Request, w *restful.Response) {
	req := secret.NewGetSecretRequest(r.PathParameter("id"))
	ins, err := h.svc.GetSecret(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, ins)
}

func (h *SecretRestfulApiHandler) ResolveSecret(r *restful.Request, w *restful.Response) {
	body := &secret.ResolveSecretRequest{}
	_ = r.ReadEntity(body)
	body.SecretId = strings.TrimSpace(r.PathParameter("id"))
	if body.SecretId == "" {
		response.Failed(w, exception.NewBadRequest("secret id is required"))
		return
	}

	tk := token.GetTokenFromCtx(r.Request.Context())
	kind := secret.NormalizeResourceKind(body.ResourceKind)
	resourceID := strings.TrimSpace(body.ResourceId)
	resourceName := strings.TrimSpace(body.ResourceName)
	if kind == "" {
		kind = secret.RESOURCE_SERVICE_ACCOUNT
	}
	if resourceID == "" && tk != nil {
		resourceID = tk.UserIdString()
	}
	if !secret.IsValidResourceKind(kind) {
		response.Failed(w, exception.NewBadRequest("resource_kind 无效"))
		return
	}
	if resourceID == "" && resourceName == "" {
		response.Failed(w, exception.NewBadRequest("resource_id or resource_name is required"))
		return
	}

	fres := &secret.GetSecretForResourceRequest{
		SecretId:         body.SecretId,
		ResourceKind:     kind,
		ResourceId:       resourceID,
		ResourceName:     resourceName,
		WithValue:        true,
		ExpectedDomain:   body.ExpectedDomain,
		AllowCrossDomain: body.AllowCrossDomain,
	}
	ins, err := h.svc.GetSecretForResource(r.Request.Context(), fres)
	if err != nil {
		response.Failed(w, err)
		return
	}

	accept := r.HeaderParameter(encryption.HeaderAcceptSealed)
	// 空间级可选强制密封（仅 API Key / Runtime；默认关）
	if tk != nil && tk.IsAPIToken() && !encryption.WantsSealed(accept) {
		if nsIns, nerr := namespace.GetService().DescribeNamespace(
			r.Request.Context(),
			namespace.NewDescribeNamespaceRequest().SetNamespaceCode(ins.Namespace),
		); nerr == nil && nsIns != nil && nsIns.ForceSealedSensitive() {
			response.Failed(w, encryption.ErrSealedRequired())
			return
		}
	}
	plain, sealed, meta, err := encryption.SealIfRequested(r.Request.Context(), accept, ins.SecretValue, "secret_value")
	if err != nil {
		response.Failed(w, err)
		return
	}

	out := &secret.ResolveSecretResponse{
		Id:         ins.Id,
		SecretName: ins.SecretName,
		Domain:     string(secret.NormalizeDomain(ins.Domain)),
		SecretKind: ins.SecretKind,
		SecretValue: plain,
	}
	if sealed != nil {
		out.ValueSealed = &secret.SealedField{Kid: sealed.Kid, JWE: sealed.JWE}
		if meta != nil {
			out.Seal = &secret.SealInfo{Alg: meta.Alg, Enc: meta.Enc}
		}
		w.AddHeader(encryption.HeaderContentSealed, encryption.AcceptJWE)
		w.AddHeader(encryption.HeaderEncKid, sealed.Kid)
		w.AddHeader("Cache-Control", "no-store")
		// 可选完整性：平台私钥对 JWE 再签 JWS（Accept-Signed: jws）
		if encryption.WantsSigned(r.HeaderParameter(encryption.HeaderAcceptSigned)) {
			jws, jerr := encryption.SignSealedJWE(sealed.JWE)
			if jerr != nil {
				response.Failed(w, jerr)
				return
			}
			out.ValueJWS = jws
			if out.Seal != nil {
				out.Seal.SigAlg = encryption.AlgRS256
			} else {
				out.Seal = &secret.SealInfo{Alg: encryption.AlgRSAOAEP256, Enc: encryption.EncA256GCM, SigAlg: encryption.AlgRS256}
			}
			w.AddHeader(encryption.HeaderContentSigned, encryption.AcceptJWS)
		}
	}
	response.Success(w, out)
}

func (h *SecretRestfulApiHandler) DescribeSecretUsage(r *restful.Request, w *restful.Response) {
	req := secret.NewGetSecretRequest(r.PathParameter("id"))
	ins, err := h.svc.GetSecret(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, secret.BuildSecretUsageView(ins))
}

func (h *SecretRestfulApiHandler) MigrateSecretDomain(r *restful.Request, w *restful.Response) {
	req := &secret.MigrateSecretDomainRequest{}
	if err := r.ReadEntity(req); err != nil {
		response.Failed(w, err)
		return
	}
	req.SecretId = r.PathParameter("id")
	if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil {
		req.Operator = tk.UserName
	}
	ins, err := h.svc.MigrateSecretDomain(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, ins)
}

func (h *SecretRestfulApiHandler) MigrateStorage(r *restful.Request, w *restful.Response) {
	req := &secret.MigrateStorageRequest{}
	if err := r.ReadEntity(req); err != nil {
		response.Failed(w, err)
		return
	}
	req.SecretId = r.PathParameter("id")
	if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil {
		req.Operator = tk.UserName
	}
	ins, err := h.svc.MigrateStorage(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, ins)
}

func (h *SecretRestfulApiHandler) GetPlatformEncryption(r *restful.Request, w *restful.Response) {
	view, err := encryption.PlatformPublicView()
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, view)
}

func (h *SecretRestfulApiHandler) CreateSecret(r *restful.Request, w *restful.Response) {
	req := secret.NewCreateSecretSpec()
	if err := r.ReadEntity(req); err != nil {
		response.Failed(w, err)
		return
	}
	if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil {
		req.CreateBy = tk.UserName
		req.Namespace = tk.CurrentNamespace()
	}

	ins, err := h.svc.CreateSecret(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, ins)
}

func (h *SecretRestfulApiHandler) ProvisionPlatformCI(r *restful.Request, w *restful.Response) {
	req := &secret.ProvisionPlatformCIRequest{}
	_ = r.ReadEntity(req)
	if req == nil {
		req = &secret.ProvisionPlatformCIRequest{}
	}
	if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil {
		req.Operator = tk.UserName
		req.Namespace = tk.CurrentNamespace()
	}
	ins, err := h.svc.ProvisionPlatformCI(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, ins)
}

func (h *SecretRestfulApiHandler) DescribePlatformCIStatus(r *restful.Request, w *restful.Response) {
	req := &secret.DescribePlatformCIStatusRequest{}
	_ = binding.Query.Bind(r.Request, req)
	if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil {
		req.Namespace = tk.CurrentNamespace()
	}
	ins, err := h.svc.DescribePlatformCIStatus(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, ins)
}

func (h *SecretRestfulApiHandler) UpdateSecret(r *restful.Request, w *restful.Response) {
	req := secret.NewUpdateSecretRequest()
	if err := r.ReadEntity(req); err != nil {
		response.Failed(w, err)
		return
	}
	if req.SecretId == "" {
		response.Failed(w, exception.NewBadRequest("secret_id is required"))
		return
	}
	if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil {
		req.UpdateBy = tk.UserName
	}

	ins, err := h.svc.UpdateSecret(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, ins)
}

func (h *SecretRestfulApiHandler) DeleteSecret(r *restful.Request, w *restful.Response) {
	req := secret.NewDeleteSecretRequest("")
	if err := r.ReadEntity(req); err != nil {
		response.Failed(w, exception.NewBadRequest("parse secret_id error, %s", err))
		return
	}
	if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil {
		req.Operator = tk.UserName
	}

	ins, err := h.svc.DeleteSecret(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, ins)
}

func (h *SecretRestfulApiHandler) ListVersions(r *restful.Request, w *restful.Response) {
	req := secret.NewListVersionsRequest(r.PathParameter("id"))
	if err := binding.Query.Bind(r.Request, req); err != nil {
		response.Failed(w, err)
		return
	}
	if req.SecretId == "" {
		req.SecretId = r.PathParameter("id")
	}
	set, err := h.svc.ListVersions(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, &SecretVersionSet{
		Total: set.Total,
		Items: set.Items,
	})
}

func (h *SecretRestfulApiHandler) GetVersion(r *restful.Request, w *restful.Response) {
	ver, err := strconv.Atoi(strings.TrimSpace(r.PathParameter("version")))
	if err != nil || ver <= 0 {
		response.Failed(w, exception.NewBadRequest("invalid version"))
		return
	}
	req := secret.NewGetVersionRequest(r.PathParameter("id"), ver)
	ins, err := h.svc.GetVersion(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, ins)
}

func (h *SecretRestfulApiHandler) RollbackVersion(r *restful.Request, w *restful.Response) {
	req := secret.NewRollbackVersionRequest(r.PathParameter("id"), 0)
	if err := r.ReadEntity(req); err != nil {
		response.Failed(w, err)
		return
	}
	if req.SecretId == "" {
		req.SecretId = r.PathParameter("id")
	}
	if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil {
		req.Operator = tk.UserName
	}
	ins, err := h.svc.RollbackVersion(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, ins)
}

func (h *SecretRestfulApiHandler) GetRotationContext(r *restful.Request, w *restful.Response) {
	tok := strings.TrimSpace(r.HeaderParameter(secret.HeaderRotationToken))
	if tok == "" {
		tok = strings.TrimSpace(r.Request.Header.Get(secret.HeaderRotationToken))
	}
	ctx, err := h.svc.GetRotationContext(r.Request.Context(), tok)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, ctx)
}

func (h *SecretRestfulApiHandler) RotateWithToken(r *restful.Request, w *restful.Response) {
	req := &secret.RotateWithTokenRequest{}
	if err := r.ReadEntity(req); err != nil {
		response.Failed(w, err)
		return
	}
	req.Token = strings.TrimSpace(r.HeaderParameter(secret.HeaderRotationToken))
	if req.Token == "" {
		req.Token = strings.TrimSpace(r.Request.Header.Get(secret.HeaderRotationToken))
	}
	out, err := h.svc.RotateWithToken(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, out)
}

func (h *SecretRestfulApiHandler) TriggerRotationNow(r *restful.Request, w *restful.Response) {
	req := &secret.TriggerRotationNowRequest{SecretId: r.PathParameter("id")}
	if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil {
		req.Operator = tk.UserName
	}
	out, err := h.svc.TriggerRotationNow(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, out)
}

func (h *SecretRestfulApiHandler) UpdateRotationPolicy(r *restful.Request, w *restful.Response) {
	req := &secret.UpdateRotationPolicyRequest{}
	if err := r.ReadEntity(req); err != nil {
		response.Failed(w, err)
		return
	}
	req.SecretId = r.PathParameter("id")
	if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil {
		req.Operator = tk.UserName
	}
	ins, err := h.svc.UpdateRotationPolicy(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, ins)
}

func (h *SecretRestfulApiHandler) UpdateAccessPolicy(r *restful.Request, w *restful.Response) {
	req := &secret.UpdateAccessPolicyRequest{}
	if err := r.ReadEntity(req); err != nil {
		response.Failed(w, err)
		return
	}
	req.SecretId = r.PathParameter("id")
	if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil {
		req.Operator = tk.UserName
	}
	ins, err := h.svc.UpdateAccessPolicy(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, ins)
}

func (h *SecretRestfulApiHandler) UpdateSharePolicy(r *restful.Request, w *restful.Response) {
	req := &secret.UpdateSharePolicyRequest{}
	if err := r.ReadEntity(req); err != nil {
		response.Failed(w, err)
		return
	}
	req.SecretId = r.PathParameter("id")
	if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil {
		req.Operator = tk.UserName
	}
	ins, err := h.svc.UpdateSharePolicy(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, ins)
}

func (h *SecretRestfulApiHandler) UpdateOwners(r *restful.Request, w *restful.Response) {
	req := &secret.UpdateOwnersRequest{}
	if err := r.ReadEntity(req); err != nil {
		response.Failed(w, err)
		return
	}
	req.SecretId = r.PathParameter("id")
	if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil {
		req.Operator = tk.UserName
	}
	ins, err := h.svc.UpdateOwners(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, ins)
}

func (h *SecretRestfulApiHandler) UpdateLifecyclePolicy(r *restful.Request, w *restful.Response) {
	req := &secret.UpdateLifecyclePolicyRequest{}
	if err := r.ReadEntity(req); err != nil {
		response.Failed(w, err)
		return
	}
	req.SecretId = r.PathParameter("id")
	if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil {
		req.Operator = tk.UserName
	}
	ins, err := h.svc.UpdateLifecyclePolicy(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, ins)
}

func (h *SecretRestfulApiHandler) PreviewNotify(r *restful.Request, w *restful.Response) {
	req := &secret.PreviewNotifyRequest{SecretId: r.PathParameter("id")}
	if r.Request.Method == http.MethodPost {
		if err := r.ReadEntity(req); err != nil {
			response.Failed(w, exception.NewBadRequest("%s", err.Error()))
			return
		}
		req.SecretId = r.PathParameter("id")
	}
	out, err := h.svc.PreviewNotify(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, out)
}

func (h *SecretRestfulApiHandler) TestNotify(r *restful.Request, w *restful.Response) {
	req := &secret.TestNotifyRequest{SecretId: r.PathParameter("id")}
	out, err := h.svc.TestNotify(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, out)
}

func (h *SecretRestfulApiHandler) ScanLifecycleNotifications(r *restful.Request, w *restful.Response) {
	out, err := h.svc.ScanLifecycleNotifications(r.Request.Context())
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, out)
}

func (h *SecretRestfulApiHandler) GetLifecycleStats(r *restful.Request, w *restful.Response) {
	req := secret.NewLifecycleStatsRequest()
	if err := binding.Query.Bind(r.Request, req); err != nil {
		response.Failed(w, err)
		return
	}
	out, err := h.svc.LifecycleStats(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, out)
}

func (h *SecretRestfulApiHandler) ListNotifyInbox(r *restful.Request, w *restful.Response) {
	req := secret.NewListNotifyInboxRequest()
	if err := binding.Query.Bind(r.Request, req); err != nil {
		response.Failed(w, err)
		return
	}
	if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil {
		req.UserName = tk.UserName
	}
	set, err := h.svc.ListNotifyInbox(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, set)
}

func (h *SecretRestfulApiHandler) MarkNotifyInboxRead(r *restful.Request, w *restful.Response) {
	req := secret.NewMarkNotifyInboxReadRequest()
	if err := r.ReadEntity(req); err != nil {
		response.Failed(w, exception.NewBadRequest("%s", err.Error()))
		return
	}
	if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil {
		req.UserName = tk.UserName
	}
	if err := h.svc.MarkNotifyInboxRead(r.Request.Context(), req); err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, map[string]any{"ok": true})
}

func (h *SecretRestfulApiHandler) QueryShareableSecrets(r *restful.Request, w *restful.Response) {
	req := secret.NewQueryShareableSecretsRequest()
	if err := binding.Query.Bind(r.Request, req); err != nil {
		response.Failed(w, err)
		return
	}
	if tk := token.GetTokenFromCtx(r.Request.Context()); tk != nil {
		req.ForNamespace = tk.CurrentNamespace()
	}
	if strings.TrimSpace(req.ForNamespace) == "" {
		req.ForNamespace = namespace.DEFAULT_NS_NAME
	}
	set, err := h.svc.QueryShareableSecrets(r.Request.Context(), req)
	if err != nil {
		response.Failed(w, err)
		return
	}
	response.Success(w, &SecretSet{
		Total: set.Total,
		Items: set.Items,
	})
}
