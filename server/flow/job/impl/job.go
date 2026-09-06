package impl

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/infraboard/shipdeck/server/flow/event"
	"github.com/infraboard/shipdeck/server/flow/job"
	"github.com/infraboard/shipdeck/server/flow/task"
	"github.com/infraboard/shipdeck/server/mcenter/namespace"

	"github.com/infraboard/mcube/v2/exception"
	"github.com/infraboard/mcube/v2/ioc/config/datasource"
	"github.com/infraboard/mcube/v2/tools/diff"
	"github.com/infraboard/mcube/v2/types"
	"gorm.io/gorm"
)

func (i *JobServiceImpl) CreateJob(ctx context.Context, in *job.CreateJobRequest) (*job.Job, error) {
	if in == nil {
		return nil, exception.NewBadRequest("request is required")
	}
	if err := in.Validate(); err != nil {
		return nil, exception.NewBadRequest("参数校验错误: %s", err)
	}
	in.Normalize()
	if err := validateRunnerSpec(in.RunnerType, in.RunnerSpec); err != nil {
		return nil, err
	}

	db := datasource.DBFromCtx(ctx)
	var count int64
	if err := db.Model(&job.Job{}).
		Where("namespace = ? AND name = ?", in.Namespace, in.Name).
		Count(&count).Error; err != nil {
		return nil, err
	}
	if count > 0 {
		return nil, exception.NewConflict("job %s already exists in namespace %s", in.Name, in.Namespace)
	}

	ins := job.NewJob(*in)
	if err := db.Create(ins).Error; err != nil {
		return nil, err
	}

	event.Record(ctx, event.NewEventSpec().
		SetNamespace(ins.Namespace).
		SetType(event.TypeJobCreated).
		SetResourceKind(event.ResourceKindJob).
		SetResourceName(ins.Name).
		SetMessage("创建 Job").
		SetOperator(ins.CreateBy).
		SetLabel(event.LabelJobID, ins.Id))

	return ins, nil
}

func (i *JobServiceImpl) UpdateJob(ctx context.Context, in *job.UpdateJobRequest) (*job.Job, error) {
	if in == nil {
		return nil, exception.NewBadRequest("request is required")
	}
	if err := in.Validate(); err != nil {
		return nil, exception.NewBadRequest("参数校验错误: %s", err)
	}
	in.Normalize()
	if err := validateRunnerSpec(in.RunnerType, in.RunnerSpec); err != nil {
		return nil, err
	}

	ins, err := i.DescribeJob(ctx, job.NewDescribeJobRequest(in.JobId).SetNamespace(in.Namespace))
	if err != nil {
		return nil, err
	}
	if err := requireOwnedJob(ins, in.Namespace); err != nil {
		return nil, err
	}
	if !job.CanEditDefinition(ins.Status) {
		return nil, exception.NewBadRequest(
			"当前状态为「%s」，不可编辑定义；请先撤回为草案后再修改",
			job.StatusLabel(ins.Status),
		)
	}

	db := datasource.DBFromCtx(ctx)
	newName := strings.TrimSpace(in.Name)
	if newName != "" && newName != ins.Name {
		var count int64
		if err := db.Model(&job.Job{}).
			Where("namespace = ? AND name = ? AND id <> ?", ins.Namespace, newName, ins.Id).
			Count(&count).Error; err != nil {
			return nil, err
		}
		if count > 0 {
			return nil, exception.NewConflict("job %s already exists in namespace %s", newName, ins.Namespace)
		}
	}

	before := snapshotJob(ins)

	ins.CreateJobSpec = in.CreateJobSpec
	now := time.Now()
	ins.UpdateAt = &now
	ins.UpdateBy = in.UpdateBy
	ins.NormalizeParamsOrder()

	if err := db.Where("id = ?", ins.Id).Save(ins).Error; err != nil {
		return nil, err
	}

	base := event.NewEventSpec().
		SetNamespace(ins.Namespace).
		SetType(event.TypeJobUpdated).
		SetResourceKind(event.ResourceKindJob).
		SetResourceName(ins.Name).
		SetMessage("更新 Job").
		SetOperator(in.UpdateBy).
		SetLabel(event.LabelJobID, ins.Id)
	// 嵌入结构上 OnlyTaggedFields 无效，需对比 CreateJobSpec 本身
	event.RecordResourceChange(ctx, base, before.CreateJobSpec, ins.CreateJobSpec, &diff.Options{OnlyTaggedFields: true})

	return ins, nil
}

func (i *JobServiceImpl) QueryJob(ctx context.Context, in *job.QueryJobRequest) (*types.Set[*job.Job], error) {
	if in == nil {
		in = job.NewQueryJobRequest()
	}

	set := types.New[*job.Job]()
	query := datasource.DBFromCtx(ctx).Model(&job.Job{})

	if ns := strings.TrimSpace(in.Namespace); ns != "" {
		// 本空间 Job + 已公开 Job
		if ns == namespace.DEFAULT_NS_NAME {
			query = query.Where(
				"((namespace = ? OR namespace = '' OR namespace IS NULL) OR is_public = ?)",
				ns, true,
			)
		} else {
			query = query.Where(
				"(namespace = ? OR is_public = ?)",
				ns, true,
			)
		}
	}
	if name := strings.TrimSpace(in.Name); name != "" {
		query = query.Where("name = ?", name)
	}
	if status := strings.TrimSpace(in.Status); status != "" {
		query = query.Where("status = ?", status)
	}
	if runnerType := strings.TrimSpace(in.RunnerType); runnerType != "" {
		query = query.Where("runner_type = ?", runnerType)
	}
	if purpose := strings.TrimSpace(in.Purpose); purpose != "" {
		p := string(job.NormalizePurpose(job.PURPOSE(purpose)))
		if p == string(job.PURPOSE_GENERAL) {
			query = query.Where("purpose = ? OR purpose = '' OR purpose IS NULL", p)
		} else {
			query = query.Where("purpose = ?", p)
		}
	}
	if category := strings.TrimSpace(in.Category); category != "" {
		c := string(job.NormalizeCategory(job.CATEGORY(category)))
		if c == string(job.CATEGORY_UTILITY) {
			query = query.Where("category = ? OR category = '' OR category IS NULL", c)
		} else {
			query = query.Where("category = ?", c)
		}
	}
	if subcategory := job.NormalizeSubcategory(in.Subcategory); subcategory != "" {
		query = query.Where("subcategory = ?", subcategory)
	}
	if kw := strings.TrimSpace(in.Keywords); kw != "" {
		like := "%" + kw + "%"
		query = query.Where(
			"name LIKE ? OR display_name LIKE ? OR description LIKE ?",
			like, like, like,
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
	for _, item := range set.Items {
		item.NormalizeParamsOrder()
	}
	return set, nil
}

func (i *JobServiceImpl) ListJobSubcategories(ctx context.Context, in *job.ListJobSubcategoriesRequest) (*job.SubcategorySet, error) {
	if in == nil {
		in = job.NewListJobSubcategoriesRequest()
	}
	in.Normalize()
	if err := in.Validate(); err != nil {
		return nil, exception.NewBadRequest("参数校验错误: %s", err)
	}

	query := datasource.DBFromCtx(ctx).Model(&job.Job{}).
		Select("DISTINCT subcategory").
		Where("category = ?", in.Category).
		Where("subcategory IS NOT NULL AND subcategory <> ''")
	query = applyJobNamespaceScope(query, in.Namespace)

	var values []string
	if err := query.Order("subcategory asc").Pluck("subcategory", &values).Error; err != nil {
		return nil, err
	}

	set := &job.SubcategorySet{Items: make([]*job.CatalogOption, 0, len(values))}
	for _, v := range values {
		v = job.NormalizeSubcategory(v)
		if v == "" {
			continue
		}
		label := job.SubcategoryLabelOf(in.Category, v)
		set.Items = append(set.Items, &job.CatalogOption{Value: v, Label: label})
	}
	return set, nil
}

func applyJobNamespaceScope(query *gorm.DB, ns string) *gorm.DB {
	ns = strings.TrimSpace(ns)
	if ns == "" {
		return query
	}
	if ns == namespace.DEFAULT_NS_NAME {
		return query.Where(
			"((namespace = ? OR namespace = '' OR namespace IS NULL) OR is_public = ?)",
			ns, true,
		)
	}
	return query.Where("(namespace = ? OR is_public = ?)", ns, true)
}

func (i *JobServiceImpl) ChangeJobStatus(ctx context.Context, in *job.ChangeJobStatusRequest) (*job.Job, error) {
	if in == nil {
		return nil, exception.NewBadRequest("request is required")
	}
	in.Normalize()
	if err := in.Validate(); err != nil {
		return nil, exception.NewBadRequest("参数校验错误: %s", err)
	}

	ins, err := i.DescribeJob(ctx, job.NewDescribeJobRequest(in.JobId).SetNamespace(in.Namespace))
	if err != nil {
		return nil, err
	}
	if err := requireOwnedJob(ins, in.Namespace); err != nil {
		return nil, err
	}
	if err := job.ValidateStatusTransition(ins.Status, in.Status, in.Version, in.ChangeDescribe); err != nil {
		return nil, err
	}

	before := snapshotJob(ins)
	fromStatus := ins.Status

	job.ApplyStatusChange(ins, in.Status, in.Version, in.ChangeDescribe, in.Operator)
	now := time.Now()
	ins.UpdateAt = &now
	ins.UpdateBy = in.Operator

	if err := datasource.DBFromCtx(ctx).Where("id = ?", ins.Id).Save(ins).Error; err != nil {
		return nil, err
	}

	base := event.NewEventSpec().
		SetNamespace(ins.Namespace).
		SetType(job.StatusChangeEventType(fromStatus, ins.Status)).
		SetResourceKind(event.ResourceKindJob).
		SetResourceName(ins.Name).
		SetMessage(job.StatusChangeEventMessage(fromStatus, ins.Status, ins.ChangeDescribe)).
		SetOperator(in.Operator).
		SetLabel(event.LabelJobID, ins.Id)
	// 嵌入结构上 OnlyTaggedFields 无效；对比 JobStatus 并用人读状态文案
	records := diff.CompareNormalized(before.JobStatus, ins.JobStatus, &diff.Options{OnlyTaggedFields: true})
	for i := range records {
		if records[i].FieldPath == "Status" || records[i].FieldDesc == "状态" {
			records[i].OldValue = job.StatusLabel(job.STATUS(fmt.Sprint(records[i].OldValue)))
			records[i].NewValue = job.StatusLabel(job.STATUS(fmt.Sprint(records[i].NewValue)))
		}
	}
	event.RecordResourceDiffs(ctx, base, records)

	return ins, nil
}

func (i *JobServiceImpl) DescribeJob(ctx context.Context, in *job.DescribeJobRequest) (*job.Job, error) {
	if in == nil || strings.TrimSpace(in.JobIdOrName) == "" {
		return nil, exception.NewBadRequest("id_or_name is required")
	}

	idOrName := strings.TrimSpace(in.JobIdOrName)
	db := datasource.DBFromCtx(ctx)
	ins := &job.Job{}

	// 优先按 ID 查
	err := db.Where("id = ?", idOrName).First(ins).Error
	if err == nil {
		if err := ensureJobReadable(ins, in.Namespace); err != nil {
			return nil, err
		}
		ins.NormalizeParamsOrder()
		return ins, nil
	}
	if err != gorm.ErrRecordNotFound {
		return nil, err
	}

	// 再按名称查（可限定空间；公开 Job 可跨空间按名读取）
	query := db.Where("name = ?", idOrName)
	if ns := strings.TrimSpace(in.Namespace); ns != "" {
		if ns == namespace.DEFAULT_NS_NAME {
			query = query.Where(
				"((namespace = ? OR namespace = '' OR namespace IS NULL) OR is_public = ?)",
				ns, true,
			)
		} else {
			query = query.Where("(namespace = ? OR is_public = ?)", ns, true)
		}
	}
	if err := query.First(ins).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, exception.NewNotFound("job %s not found", idOrName)
		}
		return nil, err
	}
	ins.NormalizeParamsOrder()
	return ins, nil
}

func (i *JobServiceImpl) DeleteJob(ctx context.Context, in *job.DeleteJobRequest) (*job.Job, error) {
	if in == nil {
		return nil, exception.NewBadRequest("request is required")
	}

	ins, err := i.DescribeJob(ctx, &in.DescribeJobRequest)
	if err != nil {
		return nil, err
	}
	if err := requireOwnedJob(ins, in.Namespace); err != nil {
		return nil, err
	}
	if !job.CanDeleteJob(ins.Status) {
		return nil, exception.NewBadRequest(
			"已发布的 Job 不可直接删除，请先撤回为草案或废弃后再删除",
		)
	}

	if err := datasource.DBFromCtx(ctx).
		Where("id = ?", ins.Id).
		Delete(&job.Job{}).Error; err != nil {
		return nil, err
	}

	event.Record(ctx, event.NewEventSpec().
		SetNamespace(ins.Namespace).
		SetType(event.TypeJobDeleted).
		SetResourceKind(event.ResourceKindJob).
		SetResourceName(ins.Name).
		SetMessage("删除 Job").
		SetOperator(in.Operator).
		SetLabel(event.LabelJobID, ins.Id))

	return ins, nil
}

func (i *JobServiceImpl) QueryRunnerCatalog(
	_ context.Context,
	in *job.QueryRunnerCatalogRequest,
) (*job.RunnerCatalogSet, error) {
	if in == nil {
		in = job.NewQueryRunnerCatalogRequest()
	}
	items := job.GetRunnerCatalog(in.RunnerType)
	return &job.RunnerCatalogSet{
		Total: int64(len(items)),
		Items: items,
	}, nil
}

// validateRunnerSpec 校验 runner_spec 是否覆盖 catalog 中的必填项
func validateRunnerSpec(runnerType task.RUNNER_TYPE, runnerSpec []*job.RunnerParam) error {
	catalogs := job.GetRunnerCatalog(string(runnerType))
	if len(catalogs) == 0 {
		return exception.NewBadRequest("unsupported runner_type: %s", runnerType)
	}
	catalog := catalogs[0]
	provided := map[string]*job.RunnerParam{}
	for _, p := range runnerSpec {
		if p == nil || strings.TrimSpace(p.Name) == "" {
			continue
		}
		provided[p.Name] = p
	}
	for _, def := range catalog.Params {
		if def == nil || !def.Required {
			continue
		}
		got, ok := provided[def.Name]
		if !ok || strings.TrimSpace(got.Value) == "" {
			return exception.NewBadRequest("runner_spec.%s is required", def.Name)
		}
	}
	return nil
}

func ensureJobReadable(ins *job.Job, viewerNS string) error {
	viewerNS = strings.TrimSpace(viewerNS)
	if viewerNS == "" || ins == nil {
		return nil
	}
	if jobOwnedByNamespace(ins, viewerNS) {
		return nil
	}
	if ins.IsPublic {
		return nil
	}
	return exception.NewNotFound("job %s not found", ins.Id)
}

func requireOwnedJob(ins *job.Job, operatorNS string) error {
	operatorNS = strings.TrimSpace(operatorNS)
	if operatorNS == "" {
		return nil
	}
	if jobOwnedByNamespace(ins, operatorNS) {
		return nil
	}
	return exception.NewPermissionDeny("仅 Job 归属空间可编辑或删除")
}

func jobOwnedByNamespace(ins *job.Job, ns string) bool {
	if ins == nil {
		return false
	}
	owner := strings.TrimSpace(ins.Namespace)
	if owner == "" {
		owner = namespace.DEFAULT_NS_NAME
	}
	if ns == namespace.DEFAULT_NS_NAME {
		return owner == namespace.DEFAULT_NS_NAME || owner == ""
	}
	return owner == ns
}

func snapshotJob(ins *job.Job) job.Job {
	before := *ins
	before.Labels = cloneStringMap(ins.Labels)
	before.Extension = cloneStringMap(ins.Extension)
	before.RunnerSpec = append([]*job.RunnerParam(nil), ins.RunnerSpec...)
	before.InputParams = append([]*job.RunParam(nil), ins.InputParams...)
	before.OutputResult = append([]*job.OutputResult(nil), ins.OutputResult...)
	return before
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
