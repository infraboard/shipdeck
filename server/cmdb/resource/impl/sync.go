package impl

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/infraboard/shipdeck/server/cmdb/environment"
	"github.com/infraboard/shipdeck/server/cmdb/resource"
	"github.com/infraboard/shipdeck/server/flow/job"
	"github.com/infraboard/shipdeck/server/flow/task"

	"github.com/infraboard/mcube/v2/exception"
	"github.com/infraboard/mcube/v2/ioc/config/datasource"
	"github.com/infraboard/mcube/v2/types"
)

const (
	labelSyncJob    = "sync.job"
	labelSyncTaskID = "sync.task_id"
	labelSyncMode   = "sync.mode"
)

func (i *ResourceServiceImpl) SyncResource(ctx context.Context, in *resource.SyncResourceRequest) (*resource.SyncResourceResult, error) {
	if in == nil || strings.TrimSpace(in.Id) == "" {
		return nil, exception.NewBadRequest("id is required")
	}
	in.Normalize()
	if err := in.Validate(); err != nil {
		return nil, err
	}

	descReq := resource.NewDescribeResourceRequest(in.Id)
	descReq.IncludeAttrs = true
	ins, err := i.DescribeResource(ctx, descReq)
	if err != nil {
		return nil, err
	}
	if _, err := i.requireVisibleEnvironment(ctx, ins.EnvironmentId, in.Namespace); err != nil {
		return nil, err
	}
	if strings.TrimSpace(ins.ExternalId) == "" {
		return nil, exception.NewBadRequest("资源缺少 external_id，无法同步")
	}

	vendor := resource.VENDOR(strings.ToLower(string(ins.Vendor)))
	category := strings.ToLower(strings.TrimSpace(ins.Category))
	if vendor != resource.VENDOR_TENCENT || category != resource.CATEGORY_LIGHTHOUSE {
		return nil, exception.NewBadRequest(
			"暂不支持该资源同步: vendor=%s category=%s（当前支持 tencent/lighthouse 插件 Job）",
			ins.Vendor, ins.Category,
		)
	}

	env, err := environment.GetService().DescribeEnvironment(ctx, environment.NewDescribeEnvironmentRequest(ins.EnvironmentId))
	if err != nil {
		return nil, err
	}

	region := strings.TrimSpace(ins.Region)
	if region == "" {
		region = strings.TrimSpace(env.Region)
	}
	if region == "" {
		return nil, exception.NewBadRequest("资源与环境均未配置 region，无法同步")
	}
	allowed := env.EffectiveResourceRegions()
	if len(allowed) > 0 {
		ok := false
		for _, r := range allowed {
			if r == region {
				ok = true
				break
			}
		}
		if !ok {
			return nil, exception.NewBadRequest(
				"资源 region=%s 不在环境资源地域列表中：%v；请先改环境或资源地域",
				region, allowed,
			)
		}
	}

	secretID := strings.TrimSpace(ins.CredentialId)
	if secretID == "" {
		secretID = strings.TrimSpace(env.CloudAccountSecretId)
	}
	if secretID == "" {
		return nil, exception.NewBadRequest("环境未绑定云账号凭证（cloud_account_secret_id），无法同步")
	}

	jobNames, err := matchResourceSyncJobNames(ctx, env, secretID, string(vendor), category)
	if err != nil {
		return nil, err
	}
	if len(jobNames) == 0 {
		return nil, exception.NewBadRequest(
			"系统空间未找到匹配的资源同步 Job（purpose=resource_sync, vendor=%s, category=%s）",
			vendor, category,
		)
	}

	runOut, err := environment.GetService().RunAssetSync(ctx, &environment.RunAssetSyncRequest{
		EnvironmentId: env.Id,
		Namespace:     firstNonEmpty(env.Namespace, in.Namespace),
		Operator:      in.SyncBy,
		ChannelKind:   environment.AssetSyncChannelSecret,
		ChannelId:     secretID,
		JobNames:      jobNames,
		Region:        region,
		InstanceIDs:   []string{ins.ExternalId},
		ResourceId:    ins.Id,
		AgentEnvName:  in.AgentEnvName,
		DryRun:        in.DryRun,
	})
	if err != nil {
		return nil, err
	}

	var (
		taskIns *task.Task
		jobName string
	)
	if runOut != nil && len(runOut.Tasks) > 0 {
		taskIns = runOut.Tasks[0]
		jobName = strings.TrimSpace(taskIns.RefJobName)
	}
	if jobName == "" && len(jobNames) > 0 {
		jobName = jobNames[0]
	}

	updated, err := i.stampResourceSyncMeta(ctx, ins, jobName, taskIns)
	if err != nil {
		// 任务已提交，元数据回写失败不阻断
		updated = ins
	}

	msg := "已提交单实例精准同步任务"
	if runOut != nil && strings.TrimSpace(runOut.Message) != "" {
		msg = runOut.Message
	}
	if jobName != "" {
		msg = fmt.Sprintf("%s（Job=%s）", msg, jobName)
	}
	if in.DryRun {
		msg += "；dry_run 开启时不会写库"
	} else {
		msg += "；云侧不存在时 Job 会将资源标记为已删除"
	}

	return &resource.SyncResourceResult{
		Resource: updated,
		Action:   resource.SyncActionSubmitted,
		Message:  msg,
		JobName:  jobName,
		Task:     taskIns,
	}, nil
}

func matchResourceSyncJobNames(ctx context.Context, env *environment.Environment, secretID, vendor, category string) ([]string, error) {
	set, err := environment.GetService().ListAssetSyncJobs(ctx, &environment.ListAssetSyncJobsRequest{
		EnvironmentId: env.Id,
		Namespace:     env.Namespace,
		ChannelKind:   environment.AssetSyncChannelSecret,
		ChannelId:     secretID,
	})
	if err != nil {
		return nil, err
	}
	vendor = strings.ToLower(strings.TrimSpace(vendor))
	category = strings.ToLower(strings.TrimSpace(category))
	names := make([]string, 0)
	for _, j := range set.Items {
		if j == nil {
			continue
		}
		jv := strings.ToLower(strings.TrimSpace(j.Vendor))
		jc := strings.ToLower(strings.TrimSpace(j.Category))
		if jv == "" && j.Labels != nil {
			jv = strings.ToLower(strings.TrimSpace(j.Labels[environment.JobLabelVendor]))
		}
		if jc == "" && j.Labels != nil {
			jc = strings.ToLower(strings.TrimSpace(j.Labels[environment.JobLabelCategory]))
		}
		if vendor != "" && jv != "" && jv != vendor {
			continue
		}
		if category != "" && jc != "" && jc != category {
			continue
		}
		if strings.TrimSpace(j.Name) == "" {
			continue
		}
		names = append(names, j.Name)
	}
	// 优先已发布
	published := make([]string, 0, len(names))
	for _, n := range names {
		for _, j := range set.Items {
			if j != nil && j.Name == n && strings.EqualFold(j.Status, string(job.STATUS_PUBLISHED)) {
				published = append(published, n)
				break
			}
		}
	}
	if len(published) > 0 {
		return published, nil
	}
	return names, nil
}

func (i *ResourceServiceImpl) stampResourceSyncMeta(ctx context.Context, ins *resource.Resource, jobName string, taskIns *task.Task) (*resource.Resource, error) {
	if ins == nil {
		return nil, exception.NewBadRequest("resource is required")
	}
	now := time.Now()
	labels := map[string]string{}
	for k, v := range ins.Labels {
		labels[k] = v
	}
	if jobName != "" {
		labels[labelSyncJob] = jobName
		ins.SyncBy = jobName
		ins.LastSyncJob = jobName
	}
	taskID := ""
	if taskIns != nil {
		taskID = strings.TrimSpace(taskIns.Id)
	}
	if taskID != "" {
		labels[labelSyncTaskID] = taskID
		ins.LastSyncTaskId = taskID
	}
	labels[labelSyncMode] = "instance_ids"
	ins.Labels = labels
	ins.SyncAt = &now
	ins.UpdateAt = now

	db := datasource.DBFromCtx(ctx)
	// 标量字段用列名 map；labels 走结构体 serializer，避免 map Updates 丢 JSON
	if err := db.Model(&resource.Resource{}).Where("id = ?", ins.Id).Updates(map[string]any{
		"sync_by":           ins.SyncBy,
		"sync_at":           ins.SyncAt,
		"update_at":         ins.UpdateAt,
		"last_sync_job":     ins.LastSyncJob,
		"last_sync_task_id": ins.LastSyncTaskId,
	}).Error; err != nil {
		return nil, err
	}
	type labelsOnly struct {
		Labels map[string]string `gorm:"column:labels;serializer:json;type:json"`
	}
	if err := db.Model(&resource.Resource{}).Where("id = ?", ins.Id).Updates(labelsOnly{Labels: labels}).Error; err != nil {
		return nil, err
	}
	if err := replaceLabels(db, ins.Id, labels); err != nil {
		return nil, err
	}
	return ins, nil
}

func (i *ResourceServiceImpl) ListResourceSyncTasks(ctx context.Context, in *resource.ListResourceSyncTasksRequest) (*types.Set[*task.Task], error) {
	if err := in.Validate(); err != nil {
		return nil, err
	}
	ins, err := i.DescribeResource(ctx, resource.NewDescribeResourceRequest(in.Id))
	if err != nil {
		return nil, err
	}
	if _, err := i.requireVisibleEnvironment(ctx, ins.EnvironmentId, in.Namespace); err != nil {
		return nil, err
	}

	q := task.NewQueryTaskRequest()
	// Do not copy PageRequest by value: it embeds proto message state (sync.Mutex).
	q.PageSize = in.PageSize
	q.PageNumber = in.PageNumber
	q.Offset = in.Offset
	q.Namespace = environment.SystemJobNamespace()
	q.SetLabel(environment.AssetSyncLabelResourceID, ins.Id)
	return task.GetService().QueryTask(ctx, q)
}

func metaFirst(meta map[string]string, keys ...string) string {
	if meta == nil {
		return ""
	}
	for _, k := range keys {
		if v := strings.TrimSpace(meta[k]); v != "" {
			return v
		}
	}
	return ""
}
