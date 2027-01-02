package impl

import (
	"context"
	"strings"
	"time"

	"github.com/infraboard/shipdeck/server/artifact/artifact"
	"github.com/infraboard/shipdeck/server/cmdb/environment"
	"github.com/infraboard/shipdeck/server/flow/application"
	"github.com/infraboard/shipdeck/server/flow/event"
	"github.com/infraboard/shipdeck/server/mcenter/namespace"

	"github.com/infraboard/mcube/v2/exception"
	"github.com/infraboard/mcube/v2/ioc/config/datasource"
	"github.com/infraboard/mcube/v2/types"
	"gorm.io/gorm"
)

// CreateArtifact 创建/补录一条制品。
func (i *ArtifactServiceImpl) CreateArtifact(ctx context.Context, in *artifact.CreateArtifactRequest) (*artifact.AppArtifact, error) {
	if in == nil {
		return nil, exception.NewBadRequest("request is required")
	}
	in.Normalize()
	if err := in.Validate(); err != nil {
		return nil, exception.NewBadRequest("%s", err)
	}
	if in.Namespace == "" {
		in.Namespace = namespace.DEFAULT_NS_NAME
	}
	if err := i.fillServiceAndEnv(ctx, &in.CreateAppArtifactSpec); err != nil {
		return nil, err
	}
	if in.PipelineTaskId == "" {
		if in.Labels == nil {
			in.Labels = map[string]string{}
		}
		if in.Labels[artifact.LabelSource] == "" {
			in.Labels[artifact.LabelSource] = artifact.LabelSourceManual
		}
	}

	status := in.Status
	if status == "" {
		status = resolveInitialStatus(in.Type, in.Digest)
	}
	if err := assertStatusAllowed(in.Type, in.Digest, status); err != nil {
		return nil, err
	}

	if in.Digest != "" {
		existing, err := i.findByDigest(ctx, in.Namespace, in.ServiceId, in.EnvironmentId, in.Type, in.Digest)
		if err == nil && existing != nil {
			return i.upsertExisting(ctx, existing, &in.CreateAppArtifactSpec, status)
		}
		if err != nil && err != gorm.ErrRecordNotFound {
			return nil, err
		}
	}

	ins := artifact.NewAppArtifact(in.CreateAppArtifactSpec)
	ins.Status = status
	ins.StoragePriority = artifact.PRIORITY_MEDIUM
	if err := datasource.DBFromCtx(ctx).Create(ins).Error; err != nil {
		return nil, err
	}
	i.trimKeepLastAsync(ctx, ins)
	return ins, nil
}

// RegisterArtifact 幂等登记构建/推送产生的制品。
func (i *ArtifactServiceImpl) RegisterArtifact(ctx context.Context, in *artifact.RegisterArtifactRequest) (*artifact.AppArtifact, error) {
	if in == nil {
		return nil, exception.NewBadRequest("request is required")
	}
	in.Normalize()
	if err := in.Validate(); err != nil {
		return nil, exception.NewBadRequest("%s", err)
	}
	if in.Namespace == "" {
		in.Namespace = namespace.DEFAULT_NS_NAME
	}
	if err := i.fillServiceAndEnv(ctx, &in.CreateAppArtifactSpec); err != nil {
		return nil, err
	}

	status := resolveInitialStatus(in.Type, in.Digest)
	if in.Digest != "" {
		existing, err := i.findByDigest(ctx, in.Namespace, in.ServiceId, in.EnvironmentId, in.Type, in.Digest)
		if err == nil && existing != nil {
			return i.upsertExisting(ctx, existing, &in.CreateAppArtifactSpec, status)
		}
		if err != nil && err != gorm.ErrRecordNotFound {
			return nil, err
		}
	}

	ins := artifact.NewAppArtifact(in.CreateAppArtifactSpec)
	ins.Status = status
	ins.StoragePriority = artifact.PRIORITY_MEDIUM
	if err := datasource.DBFromCtx(ctx).Create(ins).Error; err != nil {
		return nil, err
	}
	i.trimKeepLastAsync(ctx, ins)
	return ins, nil
}

// UpdateArtifact 更新制品元数据。
func (i *ArtifactServiceImpl) UpdateArtifact(ctx context.Context, in *artifact.UpdateArtifactRequest) (*artifact.AppArtifact, error) {
	if in == nil {
		return nil, exception.NewBadRequest("request is required")
	}
	in.Normalize()
	if err := in.Validate(); err != nil {
		return nil, exception.NewBadRequest("%s", err)
	}
	ins, err := i.DescribeArtifact(ctx, artifact.NewDescribeArtifactRequest(in.ArtifactId))
	if err != nil {
		return nil, err
	}
	if ns := strings.TrimSpace(in.Namespace); ns != "" && ins.Namespace != ns {
		return nil, exception.NewNotFound("artifact %s not found", in.ArtifactId)
	}

	if in.Name != "" {
		ins.Name = in.Name
	}
	if in.Tag != "" {
		ins.Tag = in.Tag
	}
	if in.Digest != "" {
		ins.Digest = in.Digest
	}
	if in.URI != "" {
		ins.URI = in.URI
	} else if ins.URI == "" || in.Digest != "" || in.Tag != "" {
		ins.URI = artifactBuildURI(ins.Repository, ins.Tag, ins.Digest)
	}
	if in.RegistryFacilityId != "" {
		ins.RegistryFacilityId = in.RegistryFacilityId
	}
	if in.Slot != "" {
		ins.Slot = in.Slot
	}
	if in.Variant != "" {
		ins.Variant = in.Variant
	}
	if in.Platform != "" {
		ins.Platform = in.Platform
	}
	if in.Deployable != nil {
		ins.Deployable = in.Deployable
	}
	if in.Labels != nil {
		ins.Labels = in.Labels
	}
	if in.Remark != "" {
		ins.Remark = in.Remark
	}
	if in.StoragePriority != "" {
		ins.StoragePriority = in.StoragePriority
	}
	if in.Status != "" {
		if err := assertStatusAllowed(ins.Type, ins.Digest, in.Status); err != nil {
			return nil, err
		}
		ins.Status = in.Status
	} else if ins.Status == artifact.STATUS_PENDING && strings.TrimSpace(ins.Digest) != "" {
		ins.Status = artifact.STATUS_AVAILABLE
	}

	now := time.Now()
	ins.UpdateAt = &now
	if err := datasource.DBFromCtx(ctx).Where("id = ?", ins.Id).Save(ins).Error; err != nil {
		return nil, err
	}
	return ins, nil
}

// QueryArtifact 分页查询制品。
func (i *ArtifactServiceImpl) QueryArtifact(ctx context.Context, in *artifact.QueryArtifactRequest) (*types.Set[*artifact.AppArtifact], error) {
	if in == nil {
		in = artifact.NewQueryArtifactRequest()
	}
	if in.PageRequest == nil {
		in.PageRequest = artifact.NewQueryArtifactRequest().PageRequest
	}

	query := datasource.DBFromCtx(ctx).Model(&artifact.AppArtifact{})
	if ns := strings.TrimSpace(in.Namespace); ns != "" {
		query = query.Where("namespace = ?", ns)
	}
	if len(in.ArtifactIds) > 0 {
		ids := make([]string, 0, len(in.ArtifactIds))
		seen := map[string]struct{}{}
		for _, id := range in.ArtifactIds {
			id = strings.TrimSpace(id)
			if id == "" {
				continue
			}
			if _, ok := seen[id]; ok {
				continue
			}
			seen[id] = struct{}{}
			ids = append(ids, id)
		}
		if len(ids) > 0 {
			query = query.Where("id IN ?", ids)
		}
	}
	if v := strings.TrimSpace(in.EnvironmentId); v != "" {
		query = query.Where("environment_id = ?", v)
	}
	if v := strings.TrimSpace(in.ServiceId); v != "" {
		query = query.Where("service_id = ?", v)
	}
	if v := strings.TrimSpace(in.ApplicationId); v != "" {
		query = query.Where("application_id = ?", v)
	}
	if in.Type != "" {
		query = query.Where("type = ?", in.Type)
	}
	if in.Status != "" {
		query = query.Where("status = ?", in.Status)
	}
	if v := strings.TrimSpace(in.Slot); v != "" {
		query = query.Where("slot = ?", v)
	}
	if v := strings.TrimSpace(in.Variant); v != "" {
		query = query.Where("variant = ?", v)
	}
	if v := strings.TrimSpace(in.Platform); v != "" {
		query = query.Where("platform = ?", v)
	}
	if v := strings.TrimSpace(in.BuildId); v != "" {
		query = query.Where("build_id = ?", v)
	}
	if in.Deployable != nil {
		query = query.Where("deployable = ?", *in.Deployable)
	}
	if in.Pinned != nil {
		query = query.Where("pinned = ?", *in.Pinned)
	}
	if kw := strings.TrimSpace(in.Keywords); kw != "" {
		like := "%" + kw + "%"
		query = query.Where("name LIKE ? OR tag LIKE ? OR digest LIKE ? OR repository LIKE ? OR uri LIKE ?", like, like, like, like, like)
	}
	query = artifact.ApplyArtifactListSQL(query, in)

	eval := strings.ToLower(strings.TrimSpace(in.Eval))
	if eval != "" && artifact.ValidEvalResult(eval) {
		return i.queryArtifactByEval(ctx, query, in, artifact.QUALITY_EVAL_RESULT(eval))
	}

	set := types.New[*artifact.AppArtifact]()
	if err := query.Count(&set.Total).Error; err != nil {
		return nil, err
	}
	if err := query.Order("create_at DESC").Offset(int(in.ComputeOffset())).Limit(int(in.PageSize)).Find(&set.Items).Error; err != nil {
		return nil, err
	}
	return set, nil
}

// DescribeArtifact 读取制品详情。
func (i *ArtifactServiceImpl) DescribeArtifact(ctx context.Context, in *artifact.DescribeArtifactRequest) (*artifact.AppArtifact, error) {
	if err := in.Validate(); err != nil {
		return nil, exception.NewBadRequest("%s", err)
	}
	id := strings.TrimSpace(in.ArtifactId)
	ns := strings.TrimSpace(in.Namespace)
	// 仅「无 namespace 过滤」的读走请求级缓存 ✓（避免不同 ns 过滤互相污染 ✗）。
	// 就绪核算会在同一制品上重复问（EvaluateQuality 顶部 + ListArtifactEvidence 内部 ✗），
	// 同一读请求内只查一次 ✓。写路径不打开缓存 ⇒ 语义不变 ✓。
	cache := artifact.QualityReadCacheFromCtx(ctx)
	if cache != nil && ns == "" {
		if art, ok := cache.Artifact(id); ok {
			return art, nil
		}
	}
	ins := &artifact.AppArtifact{}
	query := datasource.DBFromCtx(ctx).Where("id = ?", id)
	if ns != "" {
		query = query.Where("namespace = ?", ns)
	}
	if err := query.First(ins).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, exception.NewNotFound("artifact %s not found", in.ArtifactId)
		}
		return nil, err
	}
	if cache != nil && ns == "" {
		cache.PutArtifact(id, ins)
	}
	return ins, nil
}

// DeleteArtifact 删除制品并清理关联证据与派生索引。
func (i *ArtifactServiceImpl) DeleteArtifact(ctx context.Context, in *artifact.DeleteArtifactRequest) (*artifact.AppArtifact, error) {
	if err := in.Validate(); err != nil {
		return nil, exception.NewBadRequest("%s", err)
	}
	ins, err := i.DescribeArtifact(ctx, &artifact.DescribeArtifactRequest{ArtifactId: in.ArtifactId, Namespace: in.Namespace})
	if err != nil {
		return nil, err
	}
	switch ins.Status {
	case artifact.STATUS_PENDING, artifact.STATUS_YANKED:
		// ok
	default:
		if ins.Pinned {
			return nil, exception.NewBadRequest("pinned artifact cannot be deleted; unpin or deprecate first")
		}
		return nil, exception.NewBadRequest("only pending/yanked artifacts can be deleted; deprecate or yank first")
	}
	if err := datasource.DBFromCtx(ctx).Where("id = ?", ins.Id).Delete(&artifact.AppArtifact{}).Error; err != nil {
		return nil, err
	}
	i.deleteEvidenceForArtifact(ctx, ins)
	return ins, nil
}

// DeprecateArtifact 将制品状态标为 deprecated。
func (i *ArtifactServiceImpl) DeprecateArtifact(ctx context.Context, in *artifact.ChangeStatusRequest) (*artifact.AppArtifact, error) {
	return i.setStatus(ctx, in, artifact.STATUS_DEPRECATED)
}

// YankArtifact 将制品状态标为 yanked。
func (i *ArtifactServiceImpl) YankArtifact(ctx context.Context, in *artifact.ChangeStatusRequest) (*artifact.AppArtifact, error) {
	return i.setStatus(ctx, in, artifact.STATUS_YANKED)
}

// PinArtifact 设置或取消钉住制品。
func (i *ArtifactServiceImpl) PinArtifact(ctx context.Context, in *artifact.PinArtifactRequest) (*artifact.AppArtifact, error) {
	if err := in.Validate(); err != nil {
		return nil, exception.NewBadRequest("%s", err)
	}
	ins, err := i.DescribeArtifact(ctx, &artifact.DescribeArtifactRequest{ArtifactId: in.ArtifactId, Namespace: in.Namespace})
	if err != nil {
		return nil, err
	}
	ins.Pinned = in.Pinned
	now := time.Now()
	ins.UpdateAt = &now
	if err := datasource.DBFromCtx(ctx).Where("id = ?", ins.Id).Save(ins).Error; err != nil {
		return nil, err
	}
	return ins, nil
}

func (i *ArtifactServiceImpl) setStatus(ctx context.Context, in *artifact.ChangeStatusRequest, status artifact.ARTIFACT_STATUS) (*artifact.AppArtifact, error) {
	if err := in.Validate(); err != nil {
		return nil, exception.NewBadRequest("%s", err)
	}
	ins, err := i.DescribeArtifact(ctx, &artifact.DescribeArtifactRequest{ArtifactId: in.ArtifactId, Namespace: in.Namespace})
	if err != nil {
		return nil, err
	}
	if err := assertStatusAllowed(ins.Type, ins.Digest, status); err != nil {
		return nil, err
	}
	ins.Status = status
	now := time.Now()
	ins.UpdateAt = &now
	if err := datasource.DBFromCtx(ctx).Where("id = ?", ins.Id).Save(ins).Error; err != nil {
		return nil, err
	}
	return ins, nil
}

func (i *ArtifactServiceImpl) fillServiceAndEnv(ctx context.Context, spec *artifact.CreateAppArtifactSpec) error {
	svc := &application.AppService{}
	q := datasource.DBFromCtx(ctx).Where("id = ?", spec.ServiceId)
	if spec.Namespace != "" {
		q = q.Where("namespace = ?", spec.Namespace)
	}
	if err := q.First(svc).Error; err != nil {
		return exception.NewBadRequest("service %s not found", spec.ServiceId)
	}
	spec.ServiceId = svc.Id
	spec.ApplicationId = svc.ApplicationId
	spec.Namespace = svc.Namespace

	env, err := environment.GetService().DescribeEnvironment(ctx, environment.NewDescribeEnvironmentRequest(spec.EnvironmentId))
	if err != nil {
		return exception.NewBadRequest("environment %s: %s", spec.EnvironmentId, err)
	}
	spec.EnvironmentId = env.Id
	if spec.EnvName == "" {
		spec.EnvName = env.Name
	}
	return nil
}

func (i *ArtifactServiceImpl) findByDigest(ctx context.Context, ns, serviceId, envId string, typ artifact.ARTIFACT_TYPE, digest string) (*artifact.AppArtifact, error) {
	ins := &artifact.AppArtifact{}
	err := datasource.DBFromCtx(ctx).
		Where("namespace = ? AND service_id = ? AND environment_id = ? AND type = ? AND digest = ?",
			ns, serviceId, envId, typ, digest).
		First(ins).Error
	if err != nil {
		return nil, err
	}
	return ins, nil
}

func (i *ArtifactServiceImpl) upsertExisting(ctx context.Context, existing *artifact.AppArtifact, spec *artifact.CreateAppArtifactSpec, status artifact.ARTIFACT_STATUS) (*artifact.AppArtifact, error) {
	if spec.Tag != "" {
		existing.Tag = spec.Tag
	}
	if spec.URI != "" {
		existing.URI = spec.URI
	} else {
		existing.URI = artifactBuildURI(existing.Repository, existing.Tag, existing.Digest)
	}
	if spec.Repository != "" {
		existing.Repository = spec.Repository
	}
	if spec.Platform != "" {
		existing.Platform = spec.Platform
	}
	if spec.Variant != "" {
		existing.Variant = spec.Variant
	}
	if spec.Slot != "" {
		existing.Slot = spec.Slot
	}
	if spec.BuildId != "" {
		existing.BuildId = spec.BuildId
	}
	if spec.PipelineTaskId != "" {
		existing.PipelineTaskId = spec.PipelineTaskId
	}
	if spec.GitSha != "" {
		existing.GitSha = spec.GitSha
	}
	if spec.GitRef != "" {
		existing.GitRef = spec.GitRef
	}
	if spec.RegistryFacilityId != "" {
		existing.RegistryFacilityId = spec.RegistryFacilityId
	}
	if spec.Deployable != nil {
		existing.Deployable = spec.Deployable
	}
	if len(spec.Labels) > 0 {
		if existing.Labels == nil {
			existing.Labels = map[string]string{}
		}
		for k, v := range spec.Labels {
			existing.Labels[k] = v
		}
	}
	if status != "" {
		if err := assertStatusAllowed(existing.Type, existing.Digest, status); err == nil {
			existing.Status = status
		}
	}
	now := time.Now()
	existing.UpdateAt = &now
	if err := datasource.DBFromCtx(ctx).Where("id = ?", existing.Id).Save(existing).Error; err != nil {
		return nil, err
	}
	return existing, nil
}

func resolveInitialStatus(typ artifact.ARTIFACT_TYPE, digest string) artifact.ARTIFACT_STATUS {
	if strings.TrimSpace(digest) == "" {
		return artifact.STATUS_PENDING
	}
	switch typ {
	case artifact.TYPE_IMAGE, artifact.TYPE_PACKAGE, artifact.TYPE_BINARY, artifact.TYPE_CHART:
		return artifact.STATUS_AVAILABLE
	default:
		return artifact.STATUS_AVAILABLE
	}
}

func assertStatusAllowed(typ artifact.ARTIFACT_TYPE, digest string, status artifact.ARTIFACT_STATUS) error {
	if status == artifact.STATUS_AVAILABLE || status == artifact.STATUS_DEPRECATED {
		needDigest := typ == artifact.TYPE_IMAGE || typ == artifact.TYPE_PACKAGE || typ == artifact.TYPE_BINARY || typ == artifact.TYPE_CHART
		if needDigest && strings.TrimSpace(digest) == "" {
			return exception.NewBadRequest("%s artifact requires digest to be %s", typ, status)
		}
	}
	if !artifact.ValidStatus(status) {
		return exception.NewBadRequest("invalid status: %s", status)
	}
	return nil
}

func artifactBuildURI(repo, tag, digest string) string {
	repo = strings.TrimSpace(repo)
	if repo == "" {
		return ""
	}
	if digest != "" {
		if strings.Contains(digest, ":") {
			return repo + "@" + digest
		}
		return repo + "@sha256:" + digest
	}
	if tag != "" {
		return repo + ":" + tag
	}
	return repo
}

func (i *ArtifactServiceImpl) trimKeepLastAsync(ctx context.Context, ins *artifact.AppArtifact) {
	if ins == nil {
		return
	}
	// 同步裁剪，保证 Register 后立刻控量；错误只打日志
	if _, _, _, err := i.trimKeepLast(ctx, ins.EnvironmentId, ins.Namespace, ins.ServiceId, ins.Type, ins.Slot, ins.Variant, ins.Platform, false, false); err != nil {
		i.log.Warn().Err(err).Str("artifact_id", ins.Id).Msg("trim keep_last failed")
	}
}

func (i *ArtifactServiceImpl) recordEnvEvent(ctx context.Context, env *environment.Environment, eventType, message, operator string) {
	if env == nil {
		return
	}
	event.Record(ctx, event.NewEventSpec().
		SetNamespace(event.GlobalAuditNamespace()).
		SetType(eventType).
		SetResourceKind(event.ResourceKindEnvironment).
		SetResourceName(env.Name).
		SetMessage(message).
		SetOperator(operator).
		SetLabel(event.LabelEnvironmentID, env.Id))
}

func (i *ArtifactServiceImpl) queryArtifactByEval(
	ctx context.Context,
	query *gorm.DB,
	in *artifact.QueryArtifactRequest,
	want artifact.QUALITY_EVAL_RESULT,
) (*types.Set[*artifact.AppArtifact], error) {
	var rows []*artifact.AppArtifact
	if err := query.Order("create_at DESC").Limit(artifact.EvalFilterScanCap).Find(&rows).Error; err != nil {
		return nil, err
	}
	matched := make([]*artifact.AppArtifact, 0, len(rows))
	for _, row := range rows {
		if row == nil {
			continue
		}
		eval, err := i.EvaluateQuality(ctx, &artifact.EvaluateQualityRequest{
			ArtifactId: row.Id,
			Namespace:  in.Namespace,
		})
		if err != nil || eval == nil {
			continue
		}
		if eval.Result == want {
			matched = append(matched, row)
		}
	}
	set := types.New[*artifact.AppArtifact]()
	set.Total = int64(len(matched))
	start := int(in.ComputeOffset())
	if start > len(matched) {
		start = len(matched)
	}
	end := start + int(in.PageSize)
	if end > len(matched) {
		end = len(matched)
	}
	set.Items = matched[start:end]
	return set, nil
}
