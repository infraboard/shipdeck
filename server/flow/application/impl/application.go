package impl

import (
	"context"
	"github.com/infraboard/shipdeck/server/flow/application"
	"github.com/infraboard/shipdeck/server/flow/event"
	"github.com/infraboard/shipdeck/server/flow/secret"
	"github.com/infraboard/shipdeck/server/mcenter/namespace"
	"strings"
	"time"

	"github.com/infraboard/mcube/v2/exception"
	"github.com/infraboard/mcube/v2/ioc/config/datasource"
	"github.com/infraboard/mcube/v2/tools/diff"
	"github.com/infraboard/mcube/v2/types"
	"gorm.io/gorm"
)

func (i *ApplicationServiceImpl) CreateApplication(ctx context.Context, in *application.CreateApplicationRequest) (*application.Application, error) {
	if in == nil {
		return nil, exception.NewBadRequest("request is required")
	}
	if err := in.Validate(); err != nil {
		return nil, exception.NewBadRequest("参数校验错误: %s", err)
	}
	in.Normalize()

	if err := i.validateRepoSecret(ctx, in.RepoSecretId, in.Namespace); err != nil {
		return nil, err
	}

	db := datasource.DBFromCtx(ctx)
	var count int64
	if err := db.Model(&application.Application{}).
		Where("namespace = ? AND name = ?", in.Namespace, in.Name).
		Count(&count).Error; err != nil {
		return nil, err
	}
	if count > 0 {
		return nil, exception.NewConflict("application %s already exists in namespace %s", in.Name, in.Namespace)
	}

	ins := application.NewApplication(in.CreateApplicationSpec)
	createdServices := []*application.AppService{}

	err := db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(ins).Error; err != nil {
			return err
		}

		if in.HasServices() {
			for idx, item := range in.Services {
				spec := item.ToSpec(ins.Namespace, ins.CreateBy, ins.Id)
				if err := i.ensureServiceUnique(tx, ins.Id, spec.Name, spec.Path, ""); err != nil {
					return err
				}
				svc := application.NewAppService(spec)
				if err := tx.Create(svc).Error; err != nil {
					return exception.NewBadRequest("create services[%d] failed: %s", idx, err)
				}
				createdServices = append(createdServices, svc)
			}
			return nil
		}

		if !in.ShouldCreateDefaultService() {
			return nil
		}

		defaultName := in.DefaultServiceNameOrAppName()
		svcItem := &application.CreateApplicationServiceItem{
			Name:        defaultName,
			DisplayName: ins.DisplayName,
			Description: ins.Description,
			Path:        "/",
		}
		if err := svcItem.Validate(); err != nil {
			return exception.NewBadRequest("default service: %s", err)
		}
		spec := svcItem.ToSpec(ins.Namespace, ins.CreateBy, ins.Id)
		if err := i.ensureServiceUnique(tx, ins.Id, spec.Name, spec.Path, ""); err != nil {
			return err
		}
		svc := application.NewAppService(spec)
		if err := tx.Create(svc).Error; err != nil {
			return err
		}
		createdServices = append(createdServices, svc)
		return nil
	})
	if err != nil {
		return nil, err
	}
	ins.Services = createdServices

	operator := ins.CreateBy
	event.Record(ctx, event.NewEventSpec().
		SetNamespace(ins.Namespace).
		SetType(event.TypeApplicationCreated).
		SetResourceKind(event.ResourceKindApplication).
		SetResourceName(ins.Name).
		SetMessage("创建应用").
		SetOperator(operator).
		SetLabel(event.LabelApplicationID, ins.Id))
	for _, svc := range createdServices {
		recordAppServiceEvent(ctx, svc, event.TypeAppServiceCreated, "创建服务", operator)
	}

	return ins, nil
}

func (i *ApplicationServiceImpl) UpdateApplication(ctx context.Context, in *application.UpdateApplicationRequest) (*application.Application, error) {
	if in == nil {
		return nil, exception.NewBadRequest("request is required")
	}
	if err := in.Validate(); err != nil {
		return nil, exception.NewBadRequest("参数校验错误: %s", err)
	}
	in.Normalize()

	ins, err := i.getApplication(ctx, in.ApplicationId, in.Namespace)
	if err != nil {
		return nil, err
	}

	if err := i.validateRepoSecret(ctx, in.RepoSecretId, ins.Namespace); err != nil {
		return nil, err
	}

	before := *ins
	before.Services = nil
	before.Labels = cloneStringMap(ins.Labels)

	ins.DisplayName = in.DisplayName
	ins.Description = in.Description
	ins.RepoURL = in.RepoURL
	ins.RepoBranch = in.RepoBranch
	ins.RepoSecretId = in.RepoSecretId
	if in.SuiteLocations != nil {
		ins.SuiteLocations = in.SuiteLocations
	}
	ins.Labels = in.Labels
	if in.Status != "" {
		ins.Status = in.Status
	}
	now := time.Now()
	ins.UpdateAt = &now
	ins.UpdateBy = in.UpdateBy

	if err := datasource.DBFromCtx(ctx).Where("id = ?", ins.Id).Save(ins).Error; err != nil {
		return nil, err
	}

	base := event.NewEventSpec().
		SetNamespace(ins.Namespace).
		SetType(event.TypeApplicationUpdated).
		SetResourceKind(event.ResourceKindApplication).
		SetResourceName(ins.Name).
		SetMessage("更新应用").
		SetOperator(in.UpdateBy).
		SetLabel(event.LabelApplicationID, ins.Id)
	event.RecordResourceChange(ctx, base, before, *ins, &diff.Options{OnlyTaggedFields: true})

	return ins, nil
}

func (i *ApplicationServiceImpl) QueryApplication(ctx context.Context, in *application.QueryApplicationRequest) (*types.Set[*application.Application], error) {
	if in == nil {
		in = application.NewQueryApplicationRequest()
	}

	set := types.New[*application.Application]()
	query := datasource.DBFromCtx(ctx).Model(&application.Application{})
	query = applyNamespaceFilter(query, in.Namespace)

	if name := strings.TrimSpace(in.Name); name != "" {
		query = query.Where("name = ?", name)
	}
	if status := strings.TrimSpace(in.Status); status != "" {
		query = query.Where("status = ?", status)
	}
	if kw := strings.TrimSpace(in.Keywords); kw != "" {
		like := "%" + kw + "%"
		query = query.Where(
			"name LIKE ? OR display_name LIKE ? OR description LIKE ? OR repo_url LIKE ?",
			like, like, like, like,
		)
	}

	if err := query.Count(&set.Total).Error; err != nil {
		return nil, err
	}

	err := query.
		Order("create_at desc").
		Offset(int(in.ComputeOffset())).
		Limit(int(in.PageSize)).
		Find(&set.Items).
		Error
	if err != nil {
		return nil, err
	}
	return set, nil
}

func (i *ApplicationServiceImpl) DescribeApplication(ctx context.Context, in *application.DescribeApplicationRequest) (*application.Application, error) {
	if err := in.Validate(); err != nil {
		return nil, exception.NewBadRequest("%s", err)
	}

	ins, err := i.describeApplicationByIdOrName(ctx, in.ApplicationIdOrName, in.Namespace)
	if err != nil {
		return nil, err
	}

	if in.WithServices {
		services, err := i.listServicesByApplication(ctx, ins.Id, ins.Namespace)
		if err != nil {
			return nil, err
		}
		ins.Services = services
	}
	return ins, nil
}

func (i *ApplicationServiceImpl) DeleteApplication(ctx context.Context, in *application.DeleteApplicationRequest) (*application.Application, error) {
	if in == nil {
		return nil, exception.NewBadRequest("request is required")
	}

	ins, err := i.describeApplicationByIdOrName(ctx, in.ApplicationIdOrName, in.Namespace)
	if err != nil {
		return nil, err
	}

	services, err := i.listServicesByApplication(ctx, ins.Id, ins.Namespace)
	if err != nil {
		return nil, err
	}

	db := datasource.DBFromCtx(ctx)
	err = db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("application_id = ? AND namespace = ?", ins.Id, ins.Namespace).
			Delete(&application.AppService{}).Error; err != nil {
			return err
		}
		return tx.Where("id = ?", ins.Id).Delete(&application.Application{}).Error
	})
	if err != nil {
		return nil, err
	}

	for _, svc := range services {
		recordAppServiceEvent(ctx, svc, event.TypeAppServiceDeleted, "删除服务（随应用删除）", in.Operator)
	}
	event.Record(ctx, event.NewEventSpec().
		SetNamespace(ins.Namespace).
		SetType(event.TypeApplicationDeleted).
		SetResourceKind(event.ResourceKindApplication).
		SetResourceName(ins.Name).
		SetMessage("删除应用").
		SetOperator(in.Operator).
		SetLabel(event.LabelApplicationID, ins.Id))

	return ins, nil
}

func (i *ApplicationServiceImpl) CreateService(ctx context.Context, in *application.CreateServiceRequest) (*application.AppService, error) {
	if in == nil {
		return nil, exception.NewBadRequest("request is required")
	}
	if err := in.Validate(); err != nil {
		return nil, exception.NewBadRequest("参数校验错误: %s", err)
	}
	in.Normalize()

	app, err := i.getApplication(ctx, in.ApplicationId, in.Namespace)
	if err != nil {
		return nil, err
	}
	in.Namespace = app.Namespace

	db := datasource.DBFromCtx(ctx)
	if err := i.ensureServiceUnique(db, in.ApplicationId, in.Name, in.Path, ""); err != nil {
		return nil, err
	}

	ins := application.NewAppService(in.CreateAppServiceSpec)
	if err := db.Create(ins).Error; err != nil {
		return nil, err
	}

	recordAppServiceEvent(ctx, ins, event.TypeAppServiceCreated, "创建服务", ins.CreateBy)
	return ins, nil
}

func (i *ApplicationServiceImpl) UpdateService(ctx context.Context, in *application.UpdateServiceRequest) (*application.AppService, error) {
	if in == nil {
		return nil, exception.NewBadRequest("request is required")
	}
	if err := in.Validate(); err != nil {
		return nil, exception.NewBadRequest("参数校验错误: %s", err)
	}
	in.Normalize()

	if _, err := i.getApplication(ctx, in.ApplicationId, in.Namespace); err != nil {
		return nil, err
	}

	ins, err := i.getService(ctx, in.ApplicationId, in.ServiceId, in.Namespace)
	if err != nil {
		return nil, err
	}

	db := datasource.DBFromCtx(ctx)
	newPath := ins.Path
	if strings.TrimSpace(in.Path) != "" {
		newPath = in.Path
	}
	if err := i.ensureServiceUnique(db, in.ApplicationId, ins.Name, newPath, ins.Id); err != nil {
		return nil, err
	}

	before := *ins
	before.Labels = cloneStringMap(ins.Labels)
	before.Extension = cloneStringMap(ins.Extension)
	if ins.Port != nil {
		port := *ins.Port
		before.Port = &port
	}

	ins.DisplayName = in.DisplayName
	ins.Description = in.Description
	if strings.TrimSpace(in.Path) != "" {
		ins.Path = in.Path
	}
	ins.Language = in.Language
	ins.TechStack = in.TechStack
	ins.Criticality = in.Criticality
	ins.BuildCommand = in.BuildCommand
	ins.DockerfilePath = in.DockerfilePath
	if in.BuildContext != "" {
		ins.BuildContext = in.BuildContext
	}
	ins.ArtifactPath = in.ArtifactPath
	ins.Port = in.Port
	ins.HealthCheck = in.HealthCheck
	if in.SuiteLocations != nil {
		ins.SuiteLocations = in.SuiteLocations
	}
	ins.Labels = in.Labels
	ins.Extension = in.Extension
	if in.Status != "" {
		ins.Status = in.Status
	}
	now := time.Now()
	ins.UpdateAt = &now
	ins.UpdateBy = in.UpdateBy

	if err := db.Where("id = ?", ins.Id).Save(ins).Error; err != nil {
		return nil, err
	}

	base := event.NewEventSpec().
		SetNamespace(ins.Namespace).
		SetType(event.TypeAppServiceUpdated).
		SetResourceKind(event.ResourceKindAppService).
		SetResourceName(ins.Name).
		SetMessage("更新服务").
		SetOperator(in.UpdateBy).
		SetLabel(event.LabelApplicationID, ins.ApplicationId).
		SetLabel(event.LabelServiceID, ins.Id)
	event.RecordResourceChange(ctx, base, before, *ins, &diff.Options{OnlyTaggedFields: true})

	return ins, nil
}

func (i *ApplicationServiceImpl) QueryService(ctx context.Context, in *application.QueryServiceRequest) (*types.Set[*application.AppService], error) {
	if in == nil {
		return nil, exception.NewBadRequest("request is required")
	}
	if strings.TrimSpace(in.ApplicationId) == "" {
		return nil, exception.NewBadRequest("application_id is required")
	}

	if _, err := i.getApplication(ctx, in.ApplicationId, in.Namespace); err != nil {
		return nil, err
	}

	set := types.New[*application.AppService]()
	query := datasource.DBFromCtx(ctx).Model(&application.AppService{}).
		Where("application_id = ?", in.ApplicationId)
	query = applyNamespaceFilter(query, in.Namespace)

	if name := strings.TrimSpace(in.Name); name != "" {
		query = query.Where("name = ?", name)
	}
	if status := strings.TrimSpace(in.Status); status != "" {
		query = query.Where("status = ?", status)
	}
	if kw := strings.TrimSpace(in.Keywords); kw != "" {
		like := "%" + kw + "%"
		query = query.Where(
			"name LIKE ? OR display_name LIKE ? OR description LIKE ? OR path LIKE ?",
			like, like, like, like,
		)
	}

	if err := query.Count(&set.Total).Error; err != nil {
		return nil, err
	}

	err := query.
		Order("create_at asc").
		Offset(int(in.ComputeOffset())).
		Limit(int(in.PageSize)).
		Find(&set.Items).
		Error
	if err != nil {
		return nil, err
	}
	return set, nil
}

func (i *ApplicationServiceImpl) DescribeService(ctx context.Context, in *application.DescribeServiceRequest) (*application.AppService, error) {
	if err := in.Validate(); err != nil {
		return nil, exception.NewBadRequest("%s", err)
	}
	return i.getService(ctx, in.ApplicationId, in.ServiceId, in.Namespace)
}

func (i *ApplicationServiceImpl) DeleteService(ctx context.Context, in *application.DeleteServiceRequest) (*application.AppService, error) {
	if in == nil {
		return nil, exception.NewBadRequest("request is required")
	}

	ins, err := i.getService(ctx, in.ApplicationId, in.ServiceId, in.Namespace)
	if err != nil {
		return nil, err
	}

	if err := datasource.DBFromCtx(ctx).
		Where("id = ?", ins.Id).
		Delete(&application.AppService{}).Error; err != nil {
		return nil, err
	}

	recordAppServiceEvent(ctx, ins, event.TypeAppServiceDeleted, "删除服务", in.Operator)
	return ins, nil
}

func recordAppServiceEvent(ctx context.Context, svc *application.AppService, eventType, message, operator string) {
	if svc == nil {
		return
	}
	event.Record(ctx, event.NewEventSpec().
		SetNamespace(svc.Namespace).
		SetType(eventType).
		SetResourceKind(event.ResourceKindAppService).
		SetResourceName(svc.Name).
		SetMessage(message).
		SetOperator(operator).
		SetLabel(event.LabelApplicationID, svc.ApplicationId).
		SetLabel(event.LabelServiceID, svc.Id))
}

func cloneStringMap(in map[string]string) map[string]string {
	if in == nil {
		return map[string]string{}
	}
	out := make(map[string]string, len(in))
	for k, v := range in {
		out[k] = v
	}
	return out
}

func (i *ApplicationServiceImpl) getApplication(ctx context.Context, id, ns string) (*application.Application, error) {
	id = strings.TrimSpace(id)
	if id == "" {
		return nil, exception.NewBadRequest("id is required")
	}
	return i.describeApplicationByIdOrName(ctx, id, ns)
}

func (i *ApplicationServiceImpl) describeApplicationByIdOrName(ctx context.Context, idOrName, ns string) (*application.Application, error) {
	idOrName = strings.TrimSpace(idOrName)
	db := datasource.DBFromCtx(ctx)
	ins := &application.Application{}

	query := db.Where("id = ?", idOrName)
	query = applyNamespaceFilter(query, ns)
	if err := query.First(ins).Error; err == nil {
		return ins, nil
	} else if err != gorm.ErrRecordNotFound {
		return nil, err
	}

	query = db.Where("name = ?", idOrName)
	query = applyNamespaceFilter(query, ns)
	if err := query.First(ins).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, exception.NewNotFound("application %s not found", idOrName)
		}
		return nil, err
	}
	return ins, nil
}

// ResolveActiveByRepoPath 按 path_with_namespace 匹配启用应用的 repo_url（HTTPS/SSH）。
func (i *ApplicationServiceImpl) ResolveActiveByRepoPath(ctx context.Context, req *application.ResolveByRepoPathRequest) (*application.Application, error) {
	if req == nil {
		return nil, nil
	}
	req.Normalize()
	if req.RepoPath == "" {
		return nil, nil
	}
	ns := req.Namespace
	if ns == "" {
		ns = namespace.DEFAULT_NS_NAME
	}

	var items []*application.Application
	err := datasource.DBFromCtx(ctx).
		Where("namespace = ? AND status = ? AND LOWER(repo_url) LIKE ?", ns, application.STATUS_ACTIVE, "%"+strings.ToLower(req.RepoPath)+"%").
		Find(&items).Error
	if err != nil {
		return nil, err
	}

	var matched []*application.Application
	for _, app := range items {
		if app == nil {
			continue
		}
		if application.MatchRepoURLPath(app.RepoURL, req.RepoPath) {
			matched = append(matched, app)
		}
	}
	switch len(matched) {
	case 0:
		return nil, nil
	case 1:
		return matched[0], nil
	default:
		return nil, exception.NewConflict("multiple applications match repo path %s in namespace %s", req.RepoPath, ns)
	}
}

func (i *ApplicationServiceImpl) getService(ctx context.Context, applicationId, serviceId, ns string) (*application.AppService, error) {
	if _, err := i.getApplication(ctx, applicationId, ns); err != nil {
		return nil, err
	}

	ins := &application.AppService{}
	query := datasource.DBFromCtx(ctx).
		Where("id = ? AND application_id = ?", serviceId, applicationId)
	query = applyNamespaceFilter(query, ns)
	if err := query.First(ins).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, exception.NewNotFound("service %s not found", serviceId)
		}
		return nil, err
	}
	return ins, nil
}

func (i *ApplicationServiceImpl) listServicesByApplication(ctx context.Context, applicationId, ns string) ([]*application.AppService, error) {
	items := []*application.AppService{}
	query := datasource.DBFromCtx(ctx).
		Where("application_id = ?", applicationId)
	query = applyNamespaceFilter(query, ns)
	if err := query.Order("create_at asc").Find(&items).Error; err != nil {
		return nil, err
	}
	return items, nil
}

func (i *ApplicationServiceImpl) ensureServiceUnique(db *gorm.DB, applicationId, name, path, excludeId string) error {
	name = strings.TrimSpace(name)
	path = application.NormalizePath(path)

	var nameCount int64
	nameQuery := db.Model(&application.AppService{}).
		Where("application_id = ? AND name = ?", applicationId, name)
	if excludeId != "" {
		nameQuery = nameQuery.Where("id <> ?", excludeId)
	}
	if err := nameQuery.Count(&nameCount).Error; err != nil {
		return err
	}
	if nameCount > 0 {
		return exception.NewConflict("service %s already exists in application %s", name, applicationId)
	}

	var pathCount int64
	pathQuery := db.Model(&application.AppService{}).
		Where("application_id = ? AND path = ?", applicationId, path)
	if excludeId != "" {
		pathQuery = pathQuery.Where("id <> ?", excludeId)
	}
	if err := pathQuery.Count(&pathCount).Error; err != nil {
		return err
	}
	if pathCount > 0 {
		return exception.NewConflict("service path %s already exists in application %s", path, applicationId)
	}
	return nil
}

func applyNamespaceFilter(query *gorm.DB, ns string) *gorm.DB {
	ns = strings.TrimSpace(ns)
	if ns == "" {
		return query
	}
	if ns == namespace.DEFAULT_NS_NAME {
		return query.Where("namespace = ? OR namespace = '' OR namespace IS NULL", ns)
	}
	return query.Where("namespace = ?", ns)
}

func (i *ApplicationServiceImpl) validateRepoSecret(ctx context.Context, secretId, ns string) error {
	secretId = strings.TrimSpace(secretId)
	if secretId == "" {
		return nil
	}
	ins, err := secret.GetService().GetSecret(ctx, secret.NewGetSecretRequest(secretId))
	if err != nil {
		return exception.NewBadRequest("repo_secret_id 无效: %s", err)
	}
	ns = strings.TrimSpace(ns)
	secNs := strings.TrimSpace(ins.Namespace)
	if ns == "" || secNs == "" {
		return nil
	}
	if ns == namespace.DEFAULT_NS_NAME {
		if secNs == namespace.DEFAULT_NS_NAME || secNs == "" {
			return nil
		}
		return exception.NewBadRequest("repo_secret_id 不属于当前空间")
	}
	if secNs != ns {
		return exception.NewBadRequest("repo_secret_id 不属于当前空间")
	}
	return nil
}
