package impl

import (
	"context"
	"fmt"
	"strings"

	"github.com/infraboard/shipdeck/server/cmdb/environment"
	"github.com/infraboard/shipdeck/server/flow/application"
	"github.com/infraboard/shipdeck/server/flow/event"
	"github.com/infraboard/shipdeck/server/flow/secret"
	"github.com/infraboard/shipdeck/server/mcenter/namespace"
	deploytemplate "github.com/infraboard/shipdeck/server/mdeploy/deploy_template"

	"github.com/infraboard/mcube/v2/exception"
	"github.com/infraboard/mcube/v2/ioc/config/datasource"
	"github.com/infraboard/mcube/v2/types"
	"gorm.io/gorm"
)

func (i *DeployTemplateServiceImpl) CreateDeployTemplate(ctx context.Context, in *deploytemplate.CreateDeployTemplateRequest) (*deploytemplate.DeployTemplate, error) {
	if in == nil {
		return nil, exception.NewBadRequest("request required")
	}
	in.Normalize()
	if err := in.Validate(); err != nil {
		return nil, exception.NewBadRequest("%s", err.Error())
	}

	env, err := environment.GetService().DescribeEnvironment(ctx, environment.NewDescribeEnvironmentRequest(in.EnvironmentId))
	if err != nil {
		return nil, err
	}
	// 环境关联模版不跟当前工作空间走：固定系统空间（与资产同步 Job 同类约定）
	in.Namespace = namespace.SYSTEM_NS_CODE
	in.EnvironmentId = env.Id

	if in.FromStarterID != "" && strings.TrimSpace(in.Content) == "" {
		st, err := deploytemplate.FindStarter(in.Platform, in.Kind, in.FromStarterID)
		if err != nil {
			return nil, exception.NewBadRequest("%s", err.Error())
		}
		content, err := deploytemplate.ReadStarterContent(st)
		if err != nil {
			return nil, exception.NewBadRequest("read starter: %s", err.Error())
		}
		in.Content = content
		in.FromStarter = fmt.Sprintf("%s/%s/%s", st.Platform, st.Kind, st.ID)
	}

	if err := i.assertUnique(ctx, in.EnvironmentId, in.Platform, in.Kind, in.Language, in.TechStack, ""); err != nil {
		return nil, err
	}

	ins := deploytemplate.NewDeployTemplate(in.CreateDeployTemplateSpec)
	if err := datasource.DBFromCtx(ctx).Create(ins).Error; err != nil {
		return nil, err
	}
	event.Record(ctx, event.NewEventSpec().
		SetNamespace(event.GlobalAuditNamespace()).
		SetType(event.TypeDeployTemplateCreated).
		SetResourceKind(event.ResourceKindDeployTemplate).
		SetResourceName(templateResourceName(ins)).
		SetMessage("创建部署模版").
		SetOperator(ins.CreateBy).
		SetLabel(event.LabelEnvironmentID, ins.EnvironmentId).
		SetLabel(event.LabelDeployTemplateID, ins.Id))
	return ins, nil
}

func (i *DeployTemplateServiceImpl) UpdateDeployTemplate(ctx context.Context, in *deploytemplate.UpdateDeployTemplateRequest) (*deploytemplate.DeployTemplate, error) {
	if in == nil {
		return nil, exception.NewBadRequest("request required")
	}
	in.Normalize()
	if err := in.Validate(); err != nil {
		return nil, exception.NewBadRequest("%s", err.Error())
	}
	ins, err := i.DescribeDeployTemplate(ctx, deploytemplate.NewDescribeDeployTemplateRequest(in.TemplateId))
	if err != nil {
		return nil, err
	}
	nextLang := ins.Language
	nextStack := ins.TechStack
	if in.Language != nil {
		nextLang = *in.Language
	}
	if in.TechStack != nil {
		nextStack = *in.TechStack
	}
	if nextStack != "" && nextLang == "" {
		return nil, exception.NewBadRequest("指定技术栈时必须选择语言")
	}
	if err := i.assertUnique(ctx, ins.EnvironmentId, ins.Platform, ins.Kind, nextLang, nextStack, ins.Id); err != nil {
		return nil, err
	}
	ins.ApplyUpdate(&in.UpdateDeployTemplateSpec)
	if err := datasource.DBFromCtx(ctx).Save(ins).Error; err != nil {
		return nil, err
	}
	event.Record(ctx, event.NewEventSpec().
		SetNamespace(event.GlobalAuditNamespace()).
		SetType(event.TypeDeployTemplateUpdated).
		SetResourceKind(event.ResourceKindDeployTemplate).
		SetResourceName(templateResourceName(ins)).
		SetMessage("更新部署模版").
		SetOperator(in.UpdateBy).
		SetLabel(event.LabelEnvironmentID, ins.EnvironmentId).
		SetLabel(event.LabelDeployTemplateID, ins.Id))
	return ins, nil
}

func (i *DeployTemplateServiceImpl) QueryDeployTemplate(ctx context.Context, in *deploytemplate.QueryDeployTemplateRequest) (*types.Set[*deploytemplate.DeployTemplate], error) {
	if in == nil {
		in = deploytemplate.NewQueryDeployTemplateRequest()
	}
	query := datasource.DBFromCtx(ctx).Model(&deploytemplate.DeployTemplate{})
	envID := strings.TrimSpace(in.EnvironmentId)
	if envID != "" {
		// 指定环境时以环境为准，不按 token 工作空间过滤（模版随环境跨空间可见）
		env, err := environment.GetService().DescribeEnvironment(ctx, environment.NewDescribeEnvironmentRequest(envID))
		if err != nil {
			return nil, err
		}
		query = query.Where("environment_id = ?", env.Id)
	} else if ns := strings.TrimSpace(in.Namespace); ns != "" {
		query = query.Where("namespace = ?", ns)
	}
	if kw := strings.TrimSpace(in.Keywords); kw != "" {
		like := "%" + kw + "%"
		query = query.Where("name LIKE ? OR display_name LIKE ? OR description LIKE ?", like, like, like)
	}
	if p := strings.TrimSpace(string(in.Platform)); p != "" {
		query = query.Where("platform = ?", p)
	}
	if k := strings.TrimSpace(string(in.Kind)); k != "" {
		query = query.Where("kind = ?", k)
	}
	if lang := strings.TrimSpace(in.Language); lang != "" {
		query = query.Where("language = ?", lang)
	}
	if stack := strings.TrimSpace(in.TechStack); stack != "" {
		query = query.Where("tech_stack = ?", stack)
	}
	if s := strings.TrimSpace(string(in.Scope)); s != "" {
		query = query.Where("scope = ?", s)
	}
	if in.Enabled != nil {
		query = query.Where("enabled = ?", *in.Enabled)
	}

	set := types.New[*deploytemplate.DeployTemplate]()
	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, err
	}
	set.Total = total
	if err := query.Order("platform ASC, kind ASC, language ASC, tech_stack ASC, update_at DESC").
		Offset(int(in.ComputeOffset())).Limit(int(in.PageSize)).
		Find(&set.Items).Error; err != nil {
		return nil, err
	}
	return set, nil
}

func (i *DeployTemplateServiceImpl) DescribeDeployTemplate(ctx context.Context, in *deploytemplate.DescribeDeployTemplateRequest) (*deploytemplate.DeployTemplate, error) {
	if in == nil || strings.TrimSpace(in.TemplateId) == "" {
		return nil, exception.NewBadRequest("template_id is required")
	}
	ins := &deploytemplate.DeployTemplate{}
	// 按 Id 读取；环境模版不按工作空间隔离
	if err := datasource.DBFromCtx(ctx).Where("id = ?", in.TemplateId).First(ins).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, exception.NewNotFound("deploy template %s not found", in.TemplateId)
		}
		return nil, err
	}
	return ins, nil
}

func (i *DeployTemplateServiceImpl) DeleteDeployTemplate(ctx context.Context, in *deploytemplate.DeleteDeployTemplateRequest) (*deploytemplate.DeployTemplate, error) {
	ins, err := i.DescribeDeployTemplate(ctx, deploytemplate.NewDescribeDeployTemplateRequest(in.TemplateId))
	if err != nil {
		return nil, err
	}
	if err := datasource.DBFromCtx(ctx).Delete(ins).Error; err != nil {
		return nil, err
	}
	event.Record(ctx, event.NewEventSpec().
		SetNamespace(event.GlobalAuditNamespace()).
		SetType(event.TypeDeployTemplateDeleted).
		SetResourceKind(event.ResourceKindDeployTemplate).
		SetResourceName(templateResourceName(ins)).
		SetMessage("删除部署模版").
		SetOperator(in.Operator).
		SetLabel(event.LabelEnvironmentID, ins.EnvironmentId).
		SetLabel(event.LabelDeployTemplateID, ins.Id))
	return ins, nil
}

func templateResourceName(ins *deploytemplate.DeployTemplate) string {
	if ins == nil {
		return ""
	}
	if n := strings.TrimSpace(ins.DisplayName); n != "" {
		return n
	}
	return ins.Name
}

func (i *DeployTemplateServiceImpl) assertUnique(ctx context.Context, envID string, platform deploytemplate.PLATFORM, kind deploytemplate.UNIT_KIND, language, techStack, excludeID string) error {
	language = strings.TrimSpace(language)
	techStack = strings.TrimSpace(techStack)
	q := datasource.DBFromCtx(ctx).Model(&deploytemplate.DeployTemplate{}).
		Where("environment_id = ? AND platform = ? AND kind = ? AND language = ? AND tech_stack = ? AND enabled = ?",
			envID, platform, kind, language, techStack, true)
	if excludeID != "" {
		q = q.Where("id <> ?", excludeID)
	}
	var n int64
	if err := q.Count(&n).Error; err != nil {
		return err
	}
	if n > 0 {
		switch {
		case techStack != "":
			return exception.NewBadRequest("该环境已存在 %s/%s 语言「%s」技术栈「%s」模版，请编辑已有模版", platform, kind, language, techStack)
		case language != "":
			return exception.NewBadRequest("该环境已存在 %s/%s 语言「%s」的语言级模版，请编辑已有模版", platform, kind, language)
		default:
			return exception.NewBadRequest("该环境已存在 %s/%s 的环境默认模版，请编辑已有模版", platform, kind)
		}
	}
	return nil
}

func (i *DeployTemplateServiceImpl) findEnabled(ctx context.Context, envID string, platform deploytemplate.PLATFORM, kind deploytemplate.UNIT_KIND, language, techStack string) (*deploytemplate.DeployTemplate, error) {
	var ins deploytemplate.DeployTemplate
	err := datasource.DBFromCtx(ctx).
		Where("environment_id = ? AND platform = ? AND kind = ? AND language = ? AND tech_stack = ? AND enabled = ?",
			envID, platform, kind, language, techStack, true).
		First(&ins).Error
	if err != nil {
		return nil, err
	}
	return &ins, nil
}

func (i *DeployTemplateServiceImpl) Resolve(ctx context.Context, in *deploytemplate.ResolveRequest) (*deploytemplate.ResolveResult, error) {
	if in == nil {
		return nil, exception.NewBadRequest("request required")
	}
	if err := in.Validate(); err != nil {
		return nil, exception.NewBadRequest("%s", err.Error())
	}
	out := &deploytemplate.ResolveResult{AllowManual: true}

	if in.TemplateId != "" {
		ins, err := i.DescribeDeployTemplate(ctx, deploytemplate.NewDescribeDeployTemplateRequest(in.TemplateId))
		if err != nil {
			return nil, err
		}
		if ins.EnvironmentId != in.EnvironmentId || ins.Platform != in.Platform || ins.Kind != in.Kind {
			return nil, exception.NewBadRequest("显式模版与当前环境/类型/形态不匹配")
		}
		if !ins.Enabled {
			return nil, exception.NewBadRequest("模版已禁用")
		}
		out.Source = deploytemplate.ResolveSourceExplicit
		out.Template = ins
		return out, nil
	}

	// 匹配链：language+tech_stack →（兼容）空 language+tech_stack → language 级 → 环境默认 → 内置
	if in.TechStack != "" {
		if in.Language != "" {
			if ins, err := i.findEnabled(ctx, in.EnvironmentId, in.Platform, in.Kind, in.Language, in.TechStack); err == nil {
				out.Source = deploytemplate.ResolveSourceTechStack
				out.Template = ins
				return out, nil
			} else if err != gorm.ErrRecordNotFound {
				return nil, err
			}
		}
		if ins, err := i.findEnabled(ctx, in.EnvironmentId, in.Platform, in.Kind, "", in.TechStack); err == nil {
			out.Source = deploytemplate.ResolveSourceTechStack
			out.Template = ins
			out.Message = "命中未标注语言的技术栈模版（兼容）"
			return out, nil
		} else if err != gorm.ErrRecordNotFound {
			return nil, err
		}
	}

	if in.Language != "" {
		if ins, err := i.findEnabled(ctx, in.EnvironmentId, in.Platform, in.Kind, in.Language, ""); err == nil {
			out.Source = deploytemplate.ResolveSourceLanguage
			out.Template = ins
			if in.TechStack != "" {
				out.Message = "未命中精确技术栈，已使用该语言级模版"
			}
			return out, nil
		} else if err != gorm.ErrRecordNotFound {
			return nil, err
		}
	}

	if ins, err := i.findEnabled(ctx, in.EnvironmentId, in.Platform, in.Kind, "", ""); err == nil {
		out.Source = deploytemplate.ResolveSourceDefault
		out.Template = ins
		out.Message = "未命中语言/技术栈模版，已使用环境默认模版"
		return out, nil
	} else if err != gorm.ErrRecordNotFound {
		return nil, err
	}

	st, err := deploytemplate.DefaultStarter(in.Platform, in.Kind)
	if err != nil {
		out.Source = deploytemplate.ResolveSourceNone
		out.Message = "无环境模版与内置起步模版，请手写 YAML"
		return out, nil
	}
	content, _ := deploytemplate.ReadStarterContent(st)
	out.Source = deploytemplate.ResolveSourceStarter
	out.Starter = st
	out.Message = "环境尚未配置模版，已使用内置起步模版"
	out.Template = &deploytemplate.DeployTemplate{
		CreateDeployTemplateSpec: deploytemplate.CreateDeployTemplateSpec{
			EnvironmentId: in.EnvironmentId,
			Platform:      in.Platform,
			Kind:          in.Kind,
			Name:          fmt.Sprintf("builtin-%s-%s", in.Platform, in.Kind),
			DisplayName:   st.Title,
			Content:       content,
			ContentFormat: deploytemplate.CONTENT_YAML_GOTMPL,
			Enabled:       true,
			FromStarter:   fmt.Sprintf("%s/%s/%s", st.Platform, st.Kind, st.ID),
		},
	}
	return out, nil
}

func (i *DeployTemplateServiceImpl) Render(ctx context.Context, in *deploytemplate.RenderRequest) (*deploytemplate.RenderResult, error) {
	if in == nil {
		return nil, exception.NewBadRequest("request required")
	}
	in.Normalize()
	content := in.Content
	format := in.ContentFormat
	var tplID string
	var tplVer int
	if in.TemplateId != "" {
		ins, err := i.DescribeDeployTemplate(ctx, deploytemplate.NewDescribeDeployTemplateRequest(in.TemplateId))
		if err != nil {
			return nil, err
		}
		if content == "" {
			content = ins.Content
		}
		if format == "" {
			format = ins.ContentFormat
		}
		tplID = ins.Id
		tplVer = ins.Version
	}
	if strings.TrimSpace(content) == "" {
		return nil, exception.NewBadRequest("content is empty")
	}
	if format == "" {
		format = deploytemplate.CONTENT_YAML_GOTMPL
	}

	rc := &deploytemplate.RenderContext{
		App:      map[string]any{},
		Service:  map[string]any{},
		Env:      map[string]any{},
		Unit:     map[string]any{"Name": in.UnitName, "Platform": string(in.Platform), "Kind": string(in.Kind)},
		Target:   in.Target,
		Facility: map[string]any{},
		Workload: in.Workload,
		Exposure: in.Exposure,
		Params:   in.Params,
		Secrets:  map[string]deploytemplate.SecretView{},
		Builtin:  map[string]any{"ClusterDomain": "cluster.local", "PlatformName": "研发交付平台"},
	}

	if in.EnvironmentId != "" {
		if env, err := environment.GetService().DescribeEnvironment(ctx, environment.NewDescribeEnvironmentRequest(in.EnvironmentId)); err == nil {
			rc.Env = map[string]any{
				"Id": env.Id, "Name": env.Name, "DisplayName": env.DisplayName,
				"Type": string(env.Type), "Region": env.Region, "Provider": string(env.Provider),
				"Namespace": env.Namespace, "Purpose": string(env.Purpose),
			}
		}
	}
	if in.ServiceId != "" {
		svc := &application.AppService{}
		q := datasource.DBFromCtx(ctx).Where("id = ?", in.ServiceId)
		if err := q.First(svc).Error; err == nil {
			rc.Service = map[string]any{
				"Id": svc.Id, "Name": svc.Name, "DisplayName": svc.DisplayName,
				"Language": svc.Language, "TechStack": svc.TechStack, "Labels": svc.Labels,
			}
			if in.UnitName == "" {
				rc.Unit["Name"] = svc.Name
			}
			if in.AppId == "" {
				in.AppId = svc.ApplicationId
			}
		}
	}
	// 创建页未选服务时，用示例值兜底，避免骨架渲染出空字段
	if in.ServiceId == "" {
		if rc.Service == nil {
			rc.Service = map[string]any{}
		}
		if name, _ := rc.Service["Name"].(string); strings.TrimSpace(name) == "" {
			if in.UnitName != "" {
				rc.Service["Name"] = in.UnitName
			} else {
				rc.Service["Name"] = "demo-service"
			}
		}
		if _, ok := rc.Service["Id"]; !ok || strings.TrimSpace(fmt.Sprint(rc.Service["Id"])) == "" {
			rc.Service["Id"] = "demo-service-id"
		}
		if _, ok := rc.Service["DisplayName"]; !ok || strings.TrimSpace(fmt.Sprint(rc.Service["DisplayName"])) == "" {
			rc.Service["DisplayName"] = "示例服务"
		}
		if _, ok := rc.Service["Language"]; !ok || strings.TrimSpace(fmt.Sprint(rc.Service["Language"])) == "" {
			rc.Service["Language"] = "go"
		}
		if _, ok := rc.Service["TechStack"]; !ok || strings.TrimSpace(fmt.Sprint(rc.Service["TechStack"])) == "" {
			rc.Service["TechStack"] = "mcube"
		}
	}
	if in.AppId != "" {
		if app, err := application.GetService().DescribeApplication(ctx, application.NewDescribeApplicationRequest(in.AppId)); err == nil && app != nil {
			rc.App = map[string]any{
				"Id": app.Id, "Name": app.Name, "DisplayName": app.DisplayName,
			}
		}
	}
	if rc.App == nil {
		rc.App = map[string]any{}
	}
	if name, _ := rc.App["Name"].(string); strings.TrimSpace(name) == "" {
		rc.App["Id"] = "demo-app-id"
		rc.App["Name"] = "demo-app"
		rc.App["DisplayName"] = "示例应用"
	}

	// Workload.Image 合成
	ref, _ := rc.Workload["ArtifactRef"].(string)
	tag, _ := rc.Workload["ArtifactTag"].(string)
	if ref == "" {
		if v, ok := rc.Workload["artifact_ref"].(string); ok {
			ref = v
		}
	}
	if tag == "" {
		if v, ok := rc.Workload["artifact_tag"].(string); ok {
			tag = v
		}
	}
	image := strings.TrimSpace(ref)
	if image != "" && tag != "" && !strings.Contains(image, ":") {
		image = image + ":" + tag
	}
	if image == "" {
		image = "nginx:latest"
	}
	rc.Workload["Image"] = image
	if _, ok := rc.Workload["Replicas"]; !ok {
		if v, ok2 := rc.Workload["replicas"]; ok2 {
			rc.Workload["Replicas"] = v
		} else {
			rc.Workload["Replicas"] = 1
		}
	}
	normalizeMapKeys(rc.Target, map[string]string{
		"k8s_namespace": "K8sNamespace", "facility_pool": "FacilityPool",
		"facility_ref": "FacilityRef", "host_group_id": "HostGroupId",
		"region": "Region", "account_ref": "AccountRef",
	})
	normalizeMapKeys(rc.Exposure, map[string]string{
		"port": "Port", "target_port": "TargetPort", "type": "Type",
	})
	if _, ok := rc.Exposure["TargetPort"]; !ok {
		rc.Exposure["TargetPort"] = 8080
	}
	if _, ok := rc.Target["K8sNamespace"]; !ok || strings.TrimSpace(fmt.Sprint(rc.Target["K8sNamespace"])) == "" {
		rc.Target["K8sNamespace"] = "default"
	}

	redact := true
	if in.Redact != nil {
		redact = *in.Redact
	}

	for key, sid := range in.SecretBindings {
		sid = strings.TrimSpace(sid)
		view := deploytemplate.SecretView{Id: sid, Name: sid, Value: "******"}
		if sid == "" {
			rc.Secrets[key] = view
			continue
		}
		secReq := secret.NewGetSecretForResourceRequest(sid, secret.RESOURCE_APPLICATION, in.AppId, in.UnitName)
		secReq.ExpectedDomain = secret.DOMAIN_OPS
		secReq.WithValue = !redact
		sec, err := secret.GetService().GetSecretForResource(ctx, secReq)
		if err != nil {
			return nil, exception.NewBadRequest("解析 Secret 槽位 %s 失败: %s", key, err)
		}
		if sec != nil {
			view.Id = sec.Id
			if strings.TrimSpace(sec.SecretName) != "" {
				view.Name = sec.SecretName
			}
			if !redact {
				view.Value = sec.SecretValue
			}
		}
		rc.Secrets[key] = view
	}

	rendered, err := deploytemplate.RenderContent(content, format, rc)
	if err != nil {
		return nil, exception.NewBadRequest("%s", err.Error())
	}

	if redact {
		rendered = deploytemplate.RedactSecrets(rendered, rc.Secrets)
	}

	refs := map[string]string{}
	for k, v := range in.SecretBindings {
		refs[k] = v
	}
	return &deploytemplate.RenderResult{
		Content:         rendered,
		Redacted:        redact,
		SecretRefs:      refs,
		TemplateId:      tplID,
		TemplateVersion: tplVer,
	}, nil
}

func normalizeMapKeys(m map[string]any, mapping map[string]string) {
	if m == nil {
		return
	}
	for from, to := range mapping {
		if v, ok := m[from]; ok {
			if _, exists := m[to]; !exists {
				m[to] = v
			}
		}
	}
}

func (i *DeployTemplateServiceImpl) GetStarter(_ context.Context, in *deploytemplate.GetStarterRequest) (*deploytemplate.StarterDetail, error) {
	if in == nil {
		return nil, exception.NewBadRequest("request required")
	}
	st, err := deploytemplate.FindStarter(in.Platform, in.Kind, in.StarterID)
	if err != nil {
		return nil, exception.NewNotFound("%s", err.Error())
	}
	content, err := deploytemplate.ReadStarterContent(st)
	if err != nil {
		return nil, err
	}
	return &deploytemplate.StarterDetail{StarterMeta: *st, Content: content}, nil
}

func (i *DeployTemplateServiceImpl) Catalog(_ context.Context) (*deploytemplate.CatalogResponse, error) {
	return deploytemplate.BuildCatalog()
}
