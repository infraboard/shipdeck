package impl

import (
	"context"
	"fmt"
	"strings"

	"github.com/infraboard/shipdeck/server/cmdb/environment"
	"github.com/infraboard/shipdeck/server/cmdb/facility"
	"github.com/infraboard/shipdeck/server/flow/event"
	"github.com/infraboard/shipdeck/server/flow/job"
	"github.com/infraboard/shipdeck/server/flow/secret"
	"github.com/infraboard/shipdeck/server/flow/task"
	"github.com/infraboard/shipdeck/server/mcenter/namespace"

	"github.com/infraboard/mcube/v2/exception"
	"github.com/infraboard/mcube/v2/types"
)

func (i *EnvironmentServiceImpl) ListAssetSyncJobs(ctx context.Context, in *environment.ListAssetSyncJobsRequest) (*environment.AssetSyncJobSet, error) {
	if err := in.Validate(); err != nil {
		return nil, err
	}
	env, err := i.requireVisibleEnvironment(ctx, in.EnvironmentId, in.Namespace)
	if err != nil {
		return nil, err
	}

	channelProvider := ""
	switch in.ChannelKind {
	case environment.AssetSyncChannelSecret:
		if in.ChannelId != "" {
			if sec, err := i.loadSystemCloudAccount(ctx, in.ChannelId); err == nil && sec != nil {
				channelProvider = metaFirst(sec.MetaData, "provider")
				if channelProvider == "" && sec.SecretLabel != nil {
					channelProvider = firstNonEmpty(sec.SecretLabel["provider"], sec.SecretLabel["vendor"])
				}
			}
		}
	case environment.AssetSyncChannelFacility:
		// kubernetes 通道：仅匹配 category=kubernetes 类 Job
	}

	jobs, err := listSystemResourceSyncJobs(ctx)
	if err != nil {
		return nil, err
	}
	items := make([]*environment.AssetSyncJobView, 0, len(jobs))
	for _, j := range jobs {
		if in.ChannelKind != "" {
			if !jobMatchesAssetSyncChannel(j, in.ChannelKind, channelProvider, env) {
				continue
			}
		}
		items = append(items, toAssetSyncJobView(j))
	}
	return &environment.AssetSyncJobSet{Total: int64(len(items)), Items: items}, nil
}

func (i *EnvironmentServiceImpl) RunAssetSync(ctx context.Context, in *environment.RunAssetSyncRequest) (*environment.RunAssetSyncResult, error) {
	if err := in.Validate(); err != nil {
		return nil, err
	}
	env, err := i.requireOwnedEnvironment(ctx, in.EnvironmentId, in.Namespace)
	if err != nil {
		return nil, err
	}
	allowedRegions := env.EffectiveResourceRegions()
	if len(allowedRegions) == 0 {
		return nil, exception.NewBadRequest(
			"环境未配置资源地域列表（resource_regions），请先在环境编辑页录入后再同步",
		)
	}
	regionOK := false
	for _, r := range allowedRegions {
		if r == in.Region {
			regionOK = true
			break
		}
	}
	if !regionOK {
		return nil, exception.NewBadRequest(
			"region=%s 不在环境资源地域列表中：%v", in.Region, allowedRegions,
		)
	}

	var (
		channelKey  string
		secretName  string
		secretMeta  map[string]string
		channelProv string
	)

	switch in.ChannelKind {
	case environment.AssetSyncChannelSecret:
		sec, err := i.loadSystemCloudAccount(ctx, in.ChannelId)
		if err != nil {
			return nil, err
		}
		secretName = strings.TrimSpace(sec.SecretName)
		secretMeta = sec.MetaData
		channelProv = metaFirst(secretMeta, "provider")
		if channelProv == "" && sec.SecretLabel != nil {
			channelProv = firstNonEmpty(sec.SecretLabel["provider"], sec.SecretLabel["vendor"])
		}
		if metaFirst(secretMeta, "ak", "secret_id") == "" {
			return nil, exception.NewBadRequest(
				"云账号 Secret「%s」缺少元数据 ak（或 secret_id），请在系统空间补全",
				secretName,
			)
		}
		channelKey = "secret:" + sec.Id
	case environment.AssetSyncChannelFacility:
		fac, err := facility.GetService().DescribeFacility(ctx, facility.NewDescribeFacilityRequest(in.ChannelId))
		if err != nil {
			return nil, err
		}
		if fac.EnvironmentId != env.Id {
			return nil, exception.NewBadRequest("设施不属于当前环境")
		}
		if fac.Kind != facility.KIND_KUBERNETES {
			return nil, exception.NewBadRequest("仅支持 kubernetes 公共设施作为同步通道")
		}
		if strings.TrimSpace(fac.CredentialSecretId) == "" {
			return nil, exception.NewBadRequest("Kubernetes 设施未关联凭证 Secret")
		}
		channelKey = "facility:" + fac.Id
	default:
		return nil, exception.NewBadRequest("channel_kind 无效")
	}

	jobs, err := listSystemResourceSyncJobs(ctx)
	if err != nil {
		return nil, err
	}
	matched := make([]*job.Job, 0)
	want := map[string]struct{}{}
	for _, n := range in.JobNames {
		want[n] = struct{}{}
	}
	for _, j := range jobs {
		if !jobMatchesAssetSyncChannel(j, in.ChannelKind, channelProv, env) {
			continue
		}
		if len(want) > 0 {
			if _, ok := want[j.Name]; !ok {
				continue
			}
		}
		matched = append(matched, j)
	}
	if len(matched) == 0 {
		return nil, exception.NewBadRequest("系统空间未找到可对接的资源同步 Job（labels.purpose=resource_sync）")
	}

	created := make([]*task.Task, 0, len(matched))
	for _, j := range matched {
		input := buildAssetSyncInputParams(j, env, in.Region, secretName, secretMeta, in.DryRun, in.InstanceIDs, in.ExtraInputParams)
		labels := map[string]string{
			environment.AssetSyncLabelSource:        environment.AssetSyncLabelSourceValue,
			environment.AssetSyncLabelEnvironmentID: env.Id,
			environment.AssetSyncLabelEnvironment:   env.Name,
			environment.AssetSyncLabelEnvironmentNS: env.Namespace,
			environment.AssetSyncLabelChannel:       channelKey,
			environment.AssetSyncLabelChannelKind:   string(in.ChannelKind),
			environment.AssetSyncLabelJob:           j.Name,
			environment.AssetSyncLabelDryRun:        boolText(in.DryRun),
			environment.AssetSyncLabelRegion:        in.Region,
			environment.AssetSyncLabelSyncMode:      environment.AssetSyncLabelSyncModeFull,
		}
		if len(in.InstanceIDs) > 0 {
			labels[environment.AssetSyncLabelSyncMode] = environment.AssetSyncLabelSyncModeIDs
			labels[environment.AssetSyncLabelExternalID] = strings.Join(in.InstanceIDs, ",")
		}
		if in.ResourceId != "" {
			labels[environment.AssetSyncLabelResourceID] = in.ResourceId
		}
		if v := strings.TrimSpace(j.Labels[environment.JobLabelVendor]); v != "" {
			labels[environment.AssetSyncLabelVendor] = v
		}
		if v := strings.TrimSpace(j.Labels[environment.JobLabelCategory]); v != "" {
			labels[environment.AssetSyncLabelCategory] = v
		}
		if v := strings.TrimSpace(j.Labels[environment.JobLabelPlugin]); v != "" {
			labels[environment.AssetSyncLabelPlugin] = v
		}

		taskIns, err := job.BuildTaskFromJob(j, &job.BuildTaskOptions{
			Namespace:   environment.SystemJobNamespace(),
			Description: fmt.Sprintf("asset-sync: %s / %s / %s", env.Name, channelKey, j.Name),
			InputParams: input,
			AgentLabel: map[string]string{
				"env_name": in.AgentEnvName,
			},
			Label:      labels,
			AllowDraft: true, // 系统对接允许草案，便于联调；正式环境建议发布 Job
		})
		if err != nil {
			return nil, exception.NewBadRequest("物化 Job %s 失败: %s", j.Name, err.Error())
		}
		// 回写本次 Task/Job，便于插件 Upsert 时落到资源 labels / sync_by
		if taskIns.InputParams == nil {
			taskIns.InputParams = map[string]string{}
		}
		if taskIns.InputParamsTemplate == nil {
			taskIns.InputParamsTemplate = map[string]string{}
		}
		taskIns.InputParams["sync_job"] = j.Name
		taskIns.InputParams["sync_task_id"] = taskIns.Id
		taskIns.InputParamsTemplate["sync_job"] = j.Name
		taskIns.InputParamsTemplate["sync_task_id"] = taskIns.Id
		taskIns.InputParams["sync_by"] = j.Name
		taskIns.InputParamsTemplate["sync_by"] = j.Name

		out, err := task.GetService().RunTask(ctx, taskIns)
		if err != nil {
			return nil, err
		}
		created = append(created, out)
	}

	msg := fmt.Sprintf("已提交 %d 个同步任务", len(created))
	if in.DryRun {
		msg += "（dry_run）"
	}
	jobNames := make([]string, 0, len(created))
	for _, t := range created {
		if t != nil && strings.TrimSpace(t.RefJobName) != "" {
			jobNames = append(jobNames, t.RefJobName)
		}
	}
	auditMsg := fmt.Sprintf("触发资产同步：%s / %s，%s", channelKey, in.Region, msg)
	if len(jobNames) > 0 {
		auditMsg = fmt.Sprintf("触发资产同步：%s / %s，Jobs=%s，%s", channelKey, in.Region, strings.Join(jobNames, ","), msg)
	}
	event.Record(ctx, event.NewEventSpec().
		SetNamespace(event.GlobalAuditNamespace()).
		SetType(event.TypeEnvironmentAssetSync).
		SetResourceKind(event.ResourceKindEnvironment).
		SetResourceName(env.Name).
		SetMessage(auditMsg).
		SetOperator(in.Operator).
		SetLabel(event.LabelEnvironmentID, env.Id))
	return &environment.RunAssetSyncResult{Tasks: created, Message: msg}, nil
}

func (i *EnvironmentServiceImpl) QueryAssetSyncTasks(ctx context.Context, in *environment.QueryAssetSyncTasksRequest) (*types.Set[*task.Task], error) {
	if err := in.Validate(); err != nil {
		return nil, err
	}
	if _, err := i.requireVisibleEnvironment(ctx, in.EnvironmentId, in.Namespace); err != nil {
		return nil, err
	}

	q := task.NewQueryTaskRequest()
	// PageRequest 内含 proto Mutex，禁止整体值拷贝
	if in.PageRequest != nil {
		q.PageNumber = in.PageNumber
		q.PageSize = in.PageSize
	}
	q.Namespace = environment.SystemJobNamespace()
	q.SetLabel(environment.AssetSyncLabelSource, environment.AssetSyncLabelSourceValue)
	q.SetLabel(environment.AssetSyncLabelEnvironmentID, in.EnvironmentId)
	if in.Channel != "" {
		q.SetLabel(environment.AssetSyncLabelChannel, in.Channel)
	}
	if in.Status != "" {
		q.SetStatus(task.STATUS(in.Status))
	}
	if in.RefJobName != "" {
		q.RefJobName = in.RefJobName
	}
	return task.GetService().QueryTask(ctx, q)
}

func (i *EnvironmentServiceImpl) DescribeAssetSyncTask(ctx context.Context, in *environment.DescribeAssetSyncTaskRequest) (*task.Task, error) {
	if err := in.Validate(); err != nil {
		return nil, err
	}
	if _, err := i.requireVisibleEnvironment(ctx, in.EnvironmentId, in.Namespace); err != nil {
		return nil, err
	}
	descReq := task.NewDescribeTaskRequest(in.TaskId)
	descReq.Namespace = environment.SystemJobNamespace()
	ins, err := task.GetService().DescribeTask(ctx, descReq)
	if err != nil {
		return nil, err
	}
	if ins.Label == nil ||
		ins.Label[environment.AssetSyncLabelSource] != environment.AssetSyncLabelSourceValue ||
		ins.Label[environment.AssetSyncLabelEnvironmentID] != in.EnvironmentId {
		return nil, exception.NewNotFound("task %s 不是本环境的资产同步任务", in.TaskId)
	}
	return ins, nil
}

func (i *EnvironmentServiceImpl) requireVisibleEnvironment(ctx context.Context, envID, ns string) (*environment.Environment, error) {
	req := environment.NewDescribeEnvironmentRequest(envID)
	req.Namespace = ns
	return environment.GetService().DescribeEnvironment(ctx, req)
}

func (i *EnvironmentServiceImpl) requireOwnedEnvironment(ctx context.Context, envID, ns string) (*environment.Environment, error) {
	env, err := i.requireVisibleEnvironment(ctx, envID, ns)
	if err != nil {
		return nil, err
	}
	ns = strings.TrimSpace(ns)
	if ns != "" && env.Namespace != ns {
		return nil, exception.NewPermissionDeny("仅环境归属空间可触发资产同步")
	}
	return env, nil
}

func (i *EnvironmentServiceImpl) loadSystemCloudAccount(ctx context.Context, secretID string) (*secret.Secret, error) {
	sec, err := secret.GetService().GetSecret(ctx, secret.NewGetSecretRequest(secretID))
	if err != nil {
		return nil, exception.NewBadRequest("读取云账号 Secret 失败: %s", err.Error())
	}
	if sec == nil {
		return nil, exception.NewNotFound("secret not found")
	}
	ns := strings.TrimSpace(sec.Namespace)
	if ns == "" {
		ns = namespace.DEFAULT_NS_NAME
	}
	if ns != namespace.SYSTEM_NS_CODE {
		return nil, exception.NewBadRequest("云账号 Secret 须位于系统空间（当前: %s）", ns)
	}
	if secret.NormalizeKind(sec.SecretKind) != secret.KindCloudAccount {
		return nil, exception.NewBadRequest("请选择 cloud_account 类型 Secret")
	}
	return sec, nil
}

func listSystemResourceSyncJobs(ctx context.Context) ([]*job.Job, error) {
	q := job.NewQueryJobRequest()
	q.Namespace = environment.SystemJobNamespace()
	q.PageSize = 200
	set, err := job.GetService().QueryJob(ctx, q)
	if err != nil {
		return nil, err
	}
	out := make([]*job.Job, 0, len(set.Items))
	for _, j := range set.Items {
		if j == nil {
			continue
		}
		ns := strings.TrimSpace(j.Namespace)
		if ns == "" {
			ns = namespace.DEFAULT_NS_NAME
		}
		if ns != namespace.SYSTEM_NS_CODE {
			continue
		}
		if job.NormalizeStatus(j.Status) == job.STATUS_DEPRECATED {
			continue
		}
		purpose := strings.ToLower(strings.TrimSpace(j.Labels[environment.JobLabelPurpose]))
		if purpose != environment.JobLabelPurposeSync {
			continue
		}
		out = append(out, j)
	}
	return out, nil
}

func jobMatchesAssetSyncChannel(j *job.Job, kind environment.AssetSyncChannelKind, channelProvider string, env *environment.Environment) bool {
	if j == nil {
		return false
	}
	vendor := strings.ToLower(strings.TrimSpace(j.Labels[environment.JobLabelVendor]))
	category := strings.ToLower(strings.TrimSpace(j.Labels[environment.JobLabelCategory]))

	switch kind {
	case environment.AssetSyncChannelFacility:
		return category == "kubernetes" || vendor == "k8s" || vendor == "kubernetes"
	case environment.AssetSyncChannelSecret:
		if category == "kubernetes" || vendor == "k8s" || vendor == "kubernetes" {
			return false
		}
		if vendor == "" {
			return true
		}
		cp := strings.ToLower(strings.TrimSpace(channelProvider))
		ep := ""
		if env != nil {
			ep = strings.ToLower(strings.TrimSpace(string(env.Provider)))
		}
		if cp != "" && vendor == cp {
			return true
		}
		if ep != "" && vendor == ep {
			return true
		}
		// 通道未声明厂商：挂非 K8s Job，由调用方勾选
		if cp == "" {
			return true
		}
		return false
	default:
		return false
	}
}

func buildAssetSyncInputParams(j *job.Job, env *environment.Environment, region, secretName string, secretMeta map[string]string, dryRun bool, instanceIDs []string, extra map[string]string) map[string]string {
	out := map[string]string{}
	if j == nil {
		return out
	}
	has := map[string]bool{}
	for _, p := range j.InputParams {
		if p == nil || strings.TrimSpace(p.Name) == "" {
			continue
		}
		has[p.Name] = true
		out[p.Name] = p.Value
	}
	if env != nil {
		if has["environment"] {
			out["environment"] = env.Name
		}
	}
	region = strings.TrimSpace(region)
	if has["region"] && region != "" {
		out["region"] = region
	}
	sn := strings.TrimSpace(secretName)
	if sn != "" {
		if has["secret_id"] {
			out["secret_id"] = fmt.Sprintf("${%s.metadata.%s}", sn, pickCloudAccountAkKey(secretMeta))
		}
		if has["secret_key"] {
			out["secret_key"] = fmt.Sprintf("${%s.value}", sn)
		}
	}
	if has["dry_run"] {
		out["dry_run"] = boolText(dryRun)
	}
	// server_url：历史模板用 metadata.endpoint，现约定为 metadata.server_url
	if has["server_url"] {
		out["server_url"] = normalizeAPITokenServerURLRef(out["server_url"])
	}
	if has["instance_ids"] {
		ids := make([]string, 0, len(instanceIDs))
		for _, id := range instanceIDs {
			id = strings.TrimSpace(id)
			if id != "" {
				ids = append(ids, id)
			}
		}
		out["instance_ids"] = strings.Join(ids, ",")
	}
	for k, v := range extra {
		k = strings.TrimSpace(k)
		v = strings.TrimSpace(v)
		if k == "" || v == "" {
			continue
		}
		if has[k] {
			out[k] = v
		}
	}
	return out
}

// normalizeAPITokenServerURLRef 将 ${name.metadata.endpoint} 统一为 ${name.metadata.server_url}。
func normalizeAPITokenServerURLRef(raw string) string {
	raw = strings.TrimSpace(raw)
	name, key := parseSecretMetadataRef(raw)
	if name == "" {
		return raw
	}
	if key == "endpoint" {
		return fmt.Sprintf("${%s.metadata.server_url}", name)
	}
	return raw
}

func parseSecretMetadataRef(raw string) (secretName, metaKey string) {
	raw = strings.TrimSpace(raw)
	if !strings.HasPrefix(raw, "${") || !strings.HasSuffix(raw, "}") {
		return "", ""
	}
	body := strings.TrimSuffix(strings.TrimPrefix(raw, "${"), "}")
	parts := strings.SplitN(body, ".", 3)
	if len(parts) != 3 || parts[1] != "metadata" {
		return "", ""
	}
	return strings.TrimSpace(parts[0]), strings.TrimSpace(parts[2])
}

func pickCloudAccountAkKey(meta map[string]string) string {
	if metaFirst(meta, "ak") != "" {
		return "ak"
	}
	if metaFirst(meta, "secret_id") != "" {
		return "secret_id"
	}
	return "ak"
}

func toAssetSyncJobView(j *job.Job) *environment.AssetSyncJobView {
	if j == nil {
		return nil
	}
	labels := map[string]string{}
	for k, v := range j.Labels {
		labels[k] = v
	}
	cat := strings.TrimSpace(labels[environment.JobLabelCategory])
	yield := j.DisplayName
	if yield == "" {
		yield = j.Name
	}
	switch strings.ToLower(cat) {
	case "lighthouse":
		yield = "轻量应用服务器"
	case "cvm":
		yield = "CVM"
	case "kubernetes":
		yield = "K8s 工作负载"
	}
	return &environment.AssetSyncJobView{
		Id:          j.Id,
		Name:        j.Name,
		DisplayName: j.DisplayName,
		Status:      string(j.Status),
		Namespace:   j.Namespace,
		Vendor:      labels[environment.JobLabelVendor],
		Category:    cat,
		Plugin:      labels[environment.JobLabelPlugin],
		YieldLabel:  yield,
		Labels:      labels,
	}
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

func firstNonEmpty(vals ...string) string {
	for _, v := range vals {
		if s := strings.TrimSpace(v); s != "" {
			return s
		}
	}
	return ""
}

func boolText(v bool) string {
	if v {
		return "true"
	}
	return "false"
}
