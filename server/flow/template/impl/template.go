package impl

import (
	"context"
	"strings"

	"github.com/infraboard/shipdeck/server/flow/task"
	"github.com/infraboard/shipdeck/server/flow/template"
	"github.com/infraboard/shipdeck/server/mcenter/namespace"

	"github.com/google/uuid"
	"github.com/infraboard/mcube/v2/exception"
	"github.com/infraboard/mcube/v2/ioc/config/datasource"
	"github.com/infraboard/mcube/v2/types"
	"gorm.io/gorm"
)

func (i *TemplateServiceImpl) CreateTemplate(ctx context.Context, req *template.CreateTemplateRequest) (*template.Template, error) {
	if err := req.Validate(); err != nil {
		return nil, err
	}
	// 禁止通过普通 Create 伪造 fork_meta；仅 ForkTemplate 写入
	req.ForkMeta = nil
	ins := &template.Template{
		ID:           uuid.NewString(),
		Creator:      strings.TrimSpace(req.Creator),
		TemplateSpec: req.TemplateSpec,
	}
	ins.InitDefaults()
	if err := datasource.DBFromCtx(ctx).Create(ins).Error; err != nil {
		return nil, err
	}
	return ins, nil
}

func (i *TemplateServiceImpl) UpdateTemplate(ctx context.Context, req *template.UpdateTemplateRequest) (*template.Template, error) {
	if req == nil {
		return nil, exception.NewBadRequest("request required")
	}
	old, err := i.DescribeTemplate(ctx, &template.DescribeTemplateRequest{
		Id:        req.Id,
		Namespace: req.Namespace,
	})
	if err != nil {
		return nil, err
	}
	template.MergeTemplateSpecBoolsFromStored(&req.TemplateSpec, &old.TemplateSpec)
	// fork_meta 仅服务端持有；拒绝客户端伪造/清空
	template.PreserveForkMetaFromStored(&req.TemplateSpec, &old.TemplateSpec)
	if err := req.Validate(); err != nil {
		return nil, err
	}
	runParams := template.RunParamNameSet(req.Params)
	if err := template.ValidateFrozenStepsUnchanged(req.ForkMeta, req.Tasks, runParams); err != nil {
		return nil, err
	}
	old.TemplateSpec = req.TemplateSpec
	old.InitDefaults()
	if err := datasource.DBFromCtx(ctx).Save(old).Error; err != nil {
		return nil, err
	}
	return old, nil
}

func (i *TemplateServiceImpl) ForkTemplate(ctx context.Context, req *template.ForkTemplateRequest) (*template.Template, error) {
	if err := req.Validate(); err != nil {
		return nil, err
	}
	sourceNS := strings.TrimSpace(req.SourceNamespace)
	targetNS := strings.TrimSpace(req.Namespace)
	if sourceNS != namespace.SYSTEM_NS_CODE {
		return nil, exception.NewBadRequest("only fork from system platform templates (source_namespace=%s)", namespace.SYSTEM_NS_CODE)
	}
	if targetNS == namespace.SYSTEM_NS_CODE {
		return nil, exception.NewBadRequest("cannot fork into system namespace")
	}
	source, err := i.DescribeTemplate(ctx, &template.DescribeTemplateRequest{
		Id:        req.SourceTemplateId,
		Namespace: sourceNS,
	})
	if err != nil {
		return nil, err
	}
	if strings.TrimSpace(source.Namespace) != namespace.SYSTEM_NS_CODE {
		return nil, exception.NewBadRequest("source template is not in system namespace")
	}

	tasks, err := template.CloneTasksForFork(source.Tasks, targetNS, template.GetPlatformScopeConfig().PlatformRunnerEnv)
	if err != nil {
		return nil, err
	}
	if err := template.PinJobVersionsFromJobs(ctx, tasks, sourceNS); err != nil {
		return nil, exception.NewBadRequest("%s", err.Error())
	}
	runParams := template.RunParamNameSet(source.Params)
	forkMeta := template.BuildForkMetaFromTasks(source, req.Creator, tasks, runParams)
	cfg := template.GetPlatformScopeConfig()
	forkMeta.PlatformRunnerNS = cfg.PlatformRunnerNS
	forkMeta.PlatformRunnerEnv = cfg.PlatformRunnerEnv
	template.EnsureForkMetaDefaults(forkMeta)

	spec, err := template.CloneTemplateSpec(&source.TemplateSpec)
	if err != nil {
		return nil, err
	}
	spec.Namespace = targetNS
	spec.Name = template.FormatForkName(source.Name, req.Name)
	spec.Tasks = tasks
	spec.ForkMeta = forkMeta
	pub := false
	spec.IsPublic = &pub
	template.ApplyTemplateSpecBoolDefaultsForCreate(spec)
	if err := spec.Validate(); err != nil {
		return nil, exception.NewBadRequest("%s", err.Error())
	}

	ins := &template.Template{
		ID:           uuid.NewString(),
		Creator:      strings.TrimSpace(req.Creator),
		TemplateSpec: *spec,
	}
	ins.InitDefaults()
	if err := datasource.DBFromCtx(ctx).Create(ins).Error; err != nil {
		return nil, err
	}
	return ins, nil
}

func (i *TemplateServiceImpl) SyncForkFromSource(ctx context.Context, req *template.SyncForkFromSourceRequest) (*template.SyncForkDiff, error) {
	if err := req.Validate(); err != nil {
		return nil, err
	}
	ns := strings.TrimSpace(req.Namespace)
	local, err := i.DescribeTemplate(ctx, &template.DescribeTemplateRequest{Id: req.Id, Namespace: ns})
	if err != nil {
		return nil, err
	}
	if local.ForkMeta == nil || strings.TrimSpace(local.ForkMeta.SourceTemplateID) == "" {
		return nil, exception.NewBadRequest("template is not a fork")
	}
	source, err := i.DescribeTemplate(ctx, &template.DescribeTemplateRequest{
		Id:        local.ForkMeta.SourceTemplateID,
		Namespace: namespace.SYSTEM_NS_CODE,
	})
	if err != nil {
		return nil, err
	}
	diff, err := template.BuildSyncForkDiff(local, source)
	if err != nil {
		return nil, err
	}
	if req.DryRun {
		diff.Applied = false
		diff.Message = template.FormatSyncMessage(diff)
		return diff, nil
	}
	runParams := template.RunParamNameSet(source.Params)
	env := local.ForkMeta.PlatformRunnerEnv
	if env == "" {
		env = template.DefaultPlatformRunnerEnv
	}
	localByKey := map[string]*task.Task{}
	for _, t := range local.Tasks {
		if t == nil {
			continue
		}
		localByKey[t.DAGNodeName()] = t
	}
	frozenGone := map[string]struct{}{}
	if !req.RestoreDeletedSteps {
		for _, k := range diff.RemovedFrozenStillGone {
			frozenGone[k] = struct{}{}
		}
	}
	skipAdded := map[string]struct{}{}
	if req.SkipAddedSteps {
		for _, k := range diff.AddedSteps {
			skipAdded[k] = struct{}{}
		}
	}
	var fromSource []*task.Task
	seen := map[string]struct{}{}
	for _, st := range source.Tasks {
		if st == nil {
			continue
		}
		key := st.DAGNodeName()
		if _, gone := frozenGone[key]; gone {
			continue
		}
		if _, skip := skipAdded[key]; skip {
			continue
		}
		cloned, err := template.CloneTasksForFork([]*task.Task{st}, ns, env)
		if err != nil || len(cloned) == 0 {
			return nil, err
		}
		nt := cloned[0]
		if old := localByKey[key]; old != nil {
			nt.DependsTasks = append([]string{}, old.DependsTasks...)
			nt.Description = old.Description
			if old.Extras != nil {
				nt.Extras = map[string]string{}
				for k, v := range old.Extras {
					if k == "ui_x" || k == "ui_y" {
						nt.Extras[k] = v
					}
				}
			}
		}
		fromSource = append(fromSource, nt)
		seen[key] = struct{}{}
	}
	var localOnly []*task.Task
	for _, t := range local.Tasks {
		if t == nil {
			continue
		}
		key := t.DAGNodeName()
		if _, ok := seen[key]; ok {
			continue
		}
		localOnly = append(localOnly, t)
	}
	nextTasks := append(fromSource, localOnly...)
	if err := template.PinJobVersionsFromJobs(ctx, fromSource, namespace.SYSTEM_NS_CODE); err != nil {
		return nil, exception.NewBadRequest("%s", err.Error())
	}
	local.Tasks = nextTasks
	local.Params = source.Params
	meta := template.BuildForkMetaFromTasks(source, req.Creator, fromSource, runParams)
	meta.SourceTemplateVersion = template.TemplateSourceVersion(source)
	local.ForkMeta = meta
	local.InitDefaults()
	if err := datasource.DBFromCtx(ctx).Save(local).Error; err != nil {
		return nil, err
	}
	diff.Applied = true
	if req.RestoreDeletedSteps && len(diff.RemovedFrozenStillGone) > 0 {
		diff.Message = template.FormatSyncMessage(diff) + "；已恢复删除的冻结步"
	} else if req.SkipAddedSteps && len(diff.AddedSteps) > 0 {
		diff.Message = template.FormatSyncMessage(diff) + "；已跳过平台新增步"
	} else {
		diff.Message = template.FormatSyncMessage(diff)
	}
	return diff, nil
}

func (i *TemplateServiceImpl) DeleteTemplate(ctx context.Context, req *template.DeleteTemplateRequest) error {
	if err := req.Validate(); err != nil {
		return err
	}
	query := datasource.DBFromCtx(ctx).Where("id = ?", strings.TrimSpace(req.Id))
	if ns := strings.TrimSpace(req.Namespace); ns != "" {
		query = query.Where("namespace = ?", ns)
	}
	res := query.Delete(&template.Template{})
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return exception.NewNotFound("template %s not found", req.Id)
	}
	return nil
}

func (i *TemplateServiceImpl) DescribeTemplate(ctx context.Context, req *template.DescribeTemplateRequest) (*template.Template, error) {
	if err := req.Validate(); err != nil {
		return nil, err
	}
	ins := &template.Template{}
	query := datasource.DBFromCtx(ctx).Where("id = ?", strings.TrimSpace(req.Id))
	if ns := strings.TrimSpace(req.Namespace); ns != "" {
		query = query.Where("namespace = ?", ns)
	}
	if err := query.First(ins).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, exception.NewNotFound("template %s not found", req.Id)
		}
		return nil, err
	}
	ins.InitDefaults()
	return ins, nil
}

func (i *TemplateServiceImpl) QueryTemplate(ctx context.Context, req *template.QueryTemplateRequest) (*types.Set[*template.Template], error) {
	if req == nil {
		req = template.NewQueryTemplateRequest()
	}
	set := types.New[*template.Template]()
	query := datasource.DBFromCtx(ctx).Model(&template.Template{})

	ns := strings.TrimSpace(req.Namespace)
	if ns == "" {
		ns = namespace.DEFAULT_NS_NAME
	}
	if req.IncludeSystem {
		query = query.Where("(namespace = ?) OR (namespace = ? AND is_public = ?)", ns, namespace.SYSTEM_NS_CODE, true)
	} else {
		query = query.Where("namespace = ?", ns)
	}

	if kw := strings.TrimSpace(req.Keywords); kw != "" {
		like := "%" + kw + "%"
		query = query.Where("name LIKE ? OR description LIKE ? OR id LIKE ?", like, like, like)
	}
	if cat := strings.TrimSpace(req.Catalog); cat != "" {
		query = query.Where("catalog = ? OR catalog = ?", cat, template.CatalogWildcard)
	}
	if req.Enabled != nil {
		query = query.Where("enabled = ?", *req.Enabled)
	}
	if req.IsPublic != nil {
		query = query.Where("is_public = ?", *req.IsPublic)
	}

	query = query.Order("create_at DESC")
	if err := query.Count(&set.Total).Error; err != nil {
		return nil, err
	}
	if req.PageRequest != nil {
		query = query.Offset(int(req.ComputeOffset())).Limit(int(req.PageSize))
	}
	if err := query.Find(&set.Items).Error; err != nil {
		return nil, err
	}
	for _, item := range set.Items {
		if item != nil {
			item.InitDefaults()
		}
	}
	return set, nil
}

func (i *TemplateServiceImpl) QueryTemplateCatalogOptions(ctx context.Context) (*template.CatalogOptionsResponse, error) {
	return template.DefaultCatalogOptions(), nil
}
