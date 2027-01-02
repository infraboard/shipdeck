package api

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/emicklei/go-restful/v3"
	"github.com/infraboard/mcube/v2/exception"
	"github.com/infraboard/mcube/v2/http/restful/response"

	"github.com/infraboard/shipdeck/server/artifact/artifact"
	"github.com/infraboard/shipdeck/server/flow/event"
	"github.com/infraboard/shipdeck/server/mcenter/token"
	artifactexposure "github.com/infraboard/shipdeck/server/mdeploy/artifact_exposure"
)

func runtimeExposureQueryBool(r *restful.Request, key string) bool {
	v, err := strconv.ParseBool(strings.TrimSpace(r.QueryParameter(key)))
	return err == nil && v
}

func runtimeExposureQueryInt(r *restful.Request, key string) int {
	v, _ := strconv.Atoi(strings.TrimSpace(r.QueryParameter(key)))
	return v
}

func runtimeExposureQueryList(r *restful.Request, key string) []string {
	raw := r.Request.URL.Query()[key]
	out := make([]string, 0, len(raw))
	for _, item := range raw {
		for _, part := range strings.Split(item, ",") {
			if part = strings.TrimSpace(part); part != "" {
				out = append(out, part)
			}
		}
	}
	return out
}

// RuntimeExposures 查询单个制品的运行时暴露面。
func (h *ArtifactRestfulApiHandler) RuntimeExposures(r *restful.Request, w *restful.Response) {
	ctx := r.Request.Context()
	tk := token.GetTokenFromCtx(ctx)
	if tk == nil {
		response.Failed(w, exception.NewUnauthorized("authentication required"))
		return
	}
	ns := tk.CurrentNamespace()
	id := strings.TrimSpace(r.PathParameter("id"))
	art, err := h.svc.DescribeArtifact(ctx, &artifact.DescribeArtifactRequest{ArtifactId: id, Namespace: ns})
	if err != nil {
		response.Failed(w, err)
		return
	}
	if art.Type != artifact.TYPE_IMAGE {
		response.Failed(w, exception.NewBadRequest("artifact %s type %s is unsupported for runtime exposure", art.Id, art.Type))
		return
	}
	if strings.TrimSpace(art.Digest) == "" {
		response.Failed(w, exception.NewBadRequest("artifact %s has no digest", art.Id))
		return
	}
	q := &artifactexposure.QueryRequest{
		Namespace:        ns,
		Digests:          []string{art.Digest},
		EnvironmentIds:   runtimeExposureQueryList(r, "environment_ids"),
		IncludeInstances: runtimeExposureQueryBool(r, "include_instances"),
		IncludeInactive:  runtimeExposureQueryBool(r, "include_inactive"),
		PageNumber:       runtimeExposureQueryInt(r, "page_number"),
		PageSize:         runtimeExposureQueryInt(r, "page_size"),
	}
	out, err := h.exposure.Query(ctx, q)
	if err != nil {
		response.Failed(w, err)
		return
	}
	h.recordRuntimeExposureAudit(ctx, q, out, []string{art.Id})
	response.Success(w, out)
}

// RuntimeExposuresBatch 批量查询制品运行时暴露面。
func (h *ArtifactRestfulApiHandler) RuntimeExposuresBatch(r *restful.Request, w *restful.Response) {
	ctx := r.Request.Context()
	tk := token.GetTokenFromCtx(ctx)
	if tk == nil {
		response.Failed(w, exception.NewUnauthorized("authentication required"))
		return
	}
	req := &artifactexposure.BatchQueryRequest{}
	if err := r.ReadEntity(req); err != nil {
		response.Failed(w, exception.NewBadRequest("invalid request: %s", err))
		return
	}
	ns := tk.CurrentNamespace()
	q := &artifactexposure.QueryRequest{
		Namespace:        ns,
		Digests:          append([]string(nil), req.Digests...),
		EnvironmentIds:   req.EnvironmentIds,
		IncludeInstances: req.IncludeInstances,
		IncludeInactive:  req.IncludeInactive,
		PageNumber:       req.PageNumber,
		PageSize:         req.PageSize,
	}
	artifactIDs := make([]string, 0, len(req.ArtifactIds))
	seenArtifactIDs := map[string]struct{}{}
	for _, id := range req.ArtifactIds {
		id = strings.TrimSpace(id)
		if id == "" {
			continue
		}
		if _, ok := seenArtifactIDs[id]; ok {
			continue
		}
		seenArtifactIDs[id] = struct{}{}
		artifactIDs = append(artifactIDs, id)
	}
	if len(artifactIDs) > artifactexposure.MaxDigests {
		response.Failed(w, exception.NewBadRequest("too many artifact_ids: max %d", artifactexposure.MaxDigests))
		return
	}
	if len(artifactIDs) > 0 {
		aq := artifact.NewQueryArtifactRequest()
		aq.Namespace = ns
		aq.ArtifactIds = artifactIDs
		aq.PageSize = uint64(len(artifactIDs))
		set, err := h.svc.QueryArtifact(ctx, aq)
		if err != nil {
			response.Failed(w, err)
			return
		}
		found := map[string]struct{}{}
		for _, a := range set.Items {
			if a == nil {
				continue
			}
			found[a.Id] = struct{}{}
			if a.Type != artifact.TYPE_IMAGE {
				response.Failed(w, exception.NewBadRequest("artifact %s type %s is unsupported for runtime exposure", a.Id, a.Type))
				return
			}
			if strings.TrimSpace(a.Digest) != "" {
				q.Digests = append(q.Digests, a.Digest)
			}
		}
		for _, id := range artifactIDs {
			if _, ok := found[id]; !ok {
				response.Failed(w, exception.NewNotFound("artifact %s not found", id))
				return
			}
		}
	}
	out, err := h.exposure.Query(ctx, q)
	if err != nil {
		response.Failed(w, err)
		return
	}
	h.recordRuntimeExposureAudit(ctx, q, out, artifactIDs)
	response.Success(w, out)
}

// recordRuntimeExposureAudit 是 HTTP handler。
func (h *ArtifactRestfulApiHandler) recordRuntimeExposureAudit(
	ctx context.Context,
	q *artifactexposure.QueryRequest,
	out *artifactexposure.QueryResponse,
	artifactIDs []string,
) {
	if q == nil || out == nil {
		return
	}
	operator := ""
	if tk := token.GetTokenFromCtx(ctx); tk != nil {
		operator = tk.UserName
	}
	exact, unresolved := 0, 0
	for _, item := range out.Items {
		if item == nil {
			continue
		}
		exact += item.Summary.ExactDeployments
		unresolved += item.Summary.UnresolvedInstances
	}
	name := "runtime-exposure"
	if len(artifactIDs) == 1 {
		name = artifactIDs[0]
	} else if len(q.Digests) == 1 {
		name = q.Digests[0]
	}
	msg := fmt.Sprintf("查询制品运行时暴露面：%d digest，exact部署=%d，unresolved实例=%d", len(out.Items), exact, unresolved)
	spec := event.NewEventSpec().
		SetNamespace(q.Namespace).
		SetType(event.TypeArtifactExposureQueried).
		SetResourceKind(event.ResourceKindArtifact).
		SetResourceName(name).
		SetMessage(msg).
		SetOperator(operator)
	if len(artifactIDs) == 1 {
		spec.SetLabel(event.LabelArtifactID, artifactIDs[0])
	}
	if len(q.Digests) == 1 {
		spec.SetLabel(event.LabelDigest, q.Digests[0])
	}
	event.Record(ctx, spec)
}
