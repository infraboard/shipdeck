package impl

import (
	"context"
	"fmt"
	"strings"

	"github.com/infraboard/shipdeck/server/cmdb/environment"
	"github.com/infraboard/shipdeck/server/flow/event"
	deployspec "github.com/infraboard/shipdeck/server/mdeploy/deploy_spec"

	"github.com/infraboard/mcube/v2/exception"
	"github.com/infraboard/mcube/v2/ioc/config/datasource"
	"github.com/infraboard/mcube/v2/types"
	"gorm.io/gorm"
)

func (i *DeploySpecServiceImpl) Catalog(ctx context.Context) (*deployspec.CatalogResponse, error) {
	return deployspec.DefaultCatalog(), nil
}

func (i *DeploySpecServiceImpl) GetPreset(ctx context.Context, in *deployspec.GetPresetRequest) (*deployspec.PresetDetail, error) {
	if in == nil {
		return nil, exception.NewBadRequest("request required")
	}
	mode := deployspec.DEPLOY_MODE(strings.ToLower(strings.TrimSpace(string(in.DeployMode))))
	profile := deployspec.PROFILE(strings.ToLower(strings.TrimSpace(string(in.Profile))))
	size := deployspec.SIZE(strings.ToLower(strings.TrimSpace(string(in.Size))))
	if size == "" {
		size = deployspec.SIZE_MEDIUM
	}
	p, err := deployspec.FindPreset(mode, profile, size)
	if err != nil {
		return nil, exception.NewNotFound("%s", err.Error())
	}
	return &deployspec.PresetDetail{PresetMeta: *p}, nil
}

func (i *DeploySpecServiceImpl) PreviewScale(ctx context.Context, in *deployspec.PreviewScaleRequest) (*deployspec.PreviewScaleResult, error) {
	if in == nil {
		return nil, exception.NewBadRequest("request required")
	}
	mode := deployspec.DEPLOY_MODE(strings.ToLower(strings.TrimSpace(string(in.DeployMode))))
	cpu := in.CPUScale
	mem := in.MemoryScale
	if cpu == 0 {
		cpu = 1
	}
	if mem == 0 {
		mem = 1
	}
	out, err := deployspec.ApplyScale(mode, in.Spec, cpu, mem)
	if err != nil {
		return nil, exception.NewBadRequest("%s", err.Error())
	}
	return &deployspec.PreviewScaleResult{Spec: out}, nil
}

func (i *DeploySpecServiceImpl) CreateDeploySpec(ctx context.Context, in *deployspec.CreateDeploySpecRequest) (*deployspec.DeploySpec, error) {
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
	in.Namespace = env.Namespace
	in.EnvironmentId = env.Id
	if err := i.assertUnique(ctx, in.EnvironmentId, in.DeployMode, in.Profile, in.Size, in.Name, ""); err != nil {
		return nil, err
	}
	ins := deployspec.NewDeploySpec(in.CreateDeploySpecSpec)
	if err := datasource.DBFromCtx(ctx).Transaction(func(tx *gorm.DB) error {
		if ins.IsDefault {
			if err := clearDefault(tx, ins.EnvironmentId, ins.DeployMode, ins.Profile, ""); err != nil {
				return err
			}
		}
		return tx.Create(ins).Error
	}); err != nil {
		return nil, err
	}
	msg := "创建部署规格"
	typ := event.TypeDeploySpecCreated
	if strings.TrimSpace(ins.FromPreset) != "" {
		msg = "导入部署规格"
		typ = event.TypeDeploySpecImported
	}
	event.Record(ctx, event.NewEventSpec().
		SetNamespace(event.GlobalAuditNamespace()).
		SetType(typ).
		SetResourceKind(event.ResourceKindDeploySpec).
		SetResourceName(specResourceName(ins)).
		SetMessage(msg).
		SetOperator(ins.CreateBy).
		SetLabel(event.LabelEnvironmentID, ins.EnvironmentId).
		SetLabel(event.LabelDeploySpecID, ins.Id))
	return ins, nil
}

func (i *DeploySpecServiceImpl) Import(ctx context.Context, in *deployspec.ImportRequest) (*deployspec.DeploySpec, error) {
	if in == nil {
		return nil, exception.NewBadRequest("request required")
	}
	if err := in.Validate(); err != nil {
		return nil, exception.NewBadRequest("%s", err.Error())
	}
	env, err := environment.GetService().DescribeEnvironment(ctx, environment.NewDescribeEnvironmentRequest(in.EnvironmentId))
	if err != nil {
		return nil, err
	}

	// 非 custom：同 mode+profile 可覆盖
	if in.Profile != deployspec.PROFILE_CUSTOM {
		var existing deployspec.DeploySpec
		err := datasource.DBFromCtx(ctx).
			Where("environment_id = ? AND deploy_mode = ? AND profile = ? AND size = ? AND enabled = ?",
				env.Id, in.DeployMode, in.Profile, in.Size, true).
			First(&existing).Error
		if err == nil {
			if !in.Overwrite {
				return nil, exception.NewBadRequest("该部署方式已存在「%s/%s」规格，请勾选覆盖或另存为自定义", in.Profile, in.Size)
			}
			existing.Name = in.Name
			existing.DisplayName = in.DisplayName
			existing.Description = in.Description
			existing.Size = in.Size
			existing.Spec = in.Spec
			existing.FromPreset = in.FromPreset
			existing.UpdateBy = in.CreateBy
			if err := datasource.DBFromCtx(ctx).Transaction(func(tx *gorm.DB) error {
				if in.IsDefault {
					if err := clearDefault(tx, env.Id, in.DeployMode, in.Profile, existing.Id); err != nil {
						return err
					}
					existing.IsDefault = true
				}
				return tx.Save(&existing).Error
			}); err != nil {
				return nil, err
			}
			event.Record(ctx, event.NewEventSpec().
				SetNamespace(event.GlobalAuditNamespace()).
				SetType(event.TypeDeploySpecImported).
				SetResourceKind(event.ResourceKindDeploySpec).
				SetResourceName(specResourceName(&existing)).
				SetMessage(fmt.Sprintf("导入覆盖部署规格（%s/%s）", in.Profile, in.Size)).
				SetOperator(in.CreateBy).
				SetLabel(event.LabelEnvironmentID, existing.EnvironmentId).
				SetLabel(event.LabelDeploySpecID, existing.Id))
			return &existing, nil
		}
		if err != gorm.ErrRecordNotFound {
			return nil, err
		}
	}

	req := &deployspec.CreateDeploySpecRequest{
		CreateDeploySpecSpec: deployspec.CreateDeploySpecSpec{
			EnvironmentId: env.Id,
			Namespace:     env.Namespace,
			Name:          in.Name,
			DisplayName:   in.DisplayName,
			Description:   in.Description,
			DeployMode:    in.DeployMode,
			Profile:       in.Profile,
			Size:          in.Size,
			IsDefault:     in.IsDefault,
			Enabled:       true,
			Spec:          in.Spec,
			FromPreset:    in.FromPreset,
			CreateBy:      in.CreateBy,
		},
	}
	return i.CreateDeploySpec(ctx, req)
}

func (i *DeploySpecServiceImpl) UpdateDeploySpec(ctx context.Context, in *deployspec.UpdateDeploySpecRequest) (*deployspec.DeploySpec, error) {
	if in == nil {
		return nil, exception.NewBadRequest("request required")
	}
	in.Normalize()
	if err := in.Validate(); err != nil {
		return nil, exception.NewBadRequest("%s", err.Error())
	}
	ins, err := i.DescribeDeploySpec(ctx, deployspec.NewDescribeDeploySpecRequest(in.SpecId))
	if err != nil {
		return nil, err
	}
	nextName := ins.Name
	if in.Name != "" {
		nextName = in.Name
	}
	if nextName != ins.Name {
		if err := i.assertUnique(ctx, ins.EnvironmentId, ins.DeployMode, ins.Profile, ins.Size, nextName, ins.Id); err != nil {
			return nil, err
		}
	}
	if err := datasource.DBFromCtx(ctx).Transaction(func(tx *gorm.DB) error {
		if in.IsDefault != nil && *in.IsDefault {
			if err := clearDefault(tx, ins.EnvironmentId, ins.DeployMode, ins.Profile, ins.Id); err != nil {
				return err
			}
		}
		ins.ApplyUpdate(&in.UpdateDeploySpecSpec)
		return tx.Save(ins).Error
	}); err != nil {
		return nil, err
	}
	msg := "更新部署规格"
	if in.IsDefault != nil && *in.IsDefault {
		msg = "设为该类型默认部署规格"
	}
	event.Record(ctx, event.NewEventSpec().
		SetNamespace(event.GlobalAuditNamespace()).
		SetType(event.TypeDeploySpecUpdated).
		SetResourceKind(event.ResourceKindDeploySpec).
		SetResourceName(specResourceName(ins)).
		SetMessage(msg).
		SetOperator(in.UpdateBy).
		SetLabel(event.LabelEnvironmentID, ins.EnvironmentId).
		SetLabel(event.LabelDeploySpecID, ins.Id))
	return ins, nil
}

func (i *DeploySpecServiceImpl) QueryDeploySpec(ctx context.Context, in *deployspec.QueryDeploySpecRequest) (*types.Set[*deployspec.DeploySpec], error) {
	if in == nil {
		in = deployspec.NewQueryDeploySpecRequest()
	}
	query := datasource.DBFromCtx(ctx).Model(&deployspec.DeploySpec{})
	envID := strings.TrimSpace(in.EnvironmentId)
	if envID != "" {
		// 指定环境时以环境为准（避免 token 工作空间与环境 namespace 不一致导致空列表）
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
	if m := strings.TrimSpace(string(in.DeployMode)); m != "" {
		query = query.Where("deploy_mode = ?", m)
	}
	if p := strings.TrimSpace(string(in.Profile)); p != "" {
		query = query.Where("profile = ?", p)
	}
	if in.Enabled != nil {
		query = query.Where("enabled = ?", *in.Enabled)
	}
	set := types.New[*deployspec.DeploySpec]()
	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, err
	}
	set.Total = total
	if err := query.Order("deploy_mode ASC, is_default DESC, profile ASC, update_at DESC").
		Offset(int(in.ComputeOffset())).Limit(int(in.PageSize)).
		Find(&set.Items).Error; err != nil {
		return nil, err
	}
	return set, nil
}

func (i *DeploySpecServiceImpl) DescribeDeploySpec(ctx context.Context, in *deployspec.DescribeDeploySpecRequest) (*deployspec.DeploySpec, error) {
	if in == nil || strings.TrimSpace(in.SpecId) == "" {
		return nil, exception.NewBadRequest("spec_id is required")
	}
	ins := &deployspec.DeploySpec{}
	if err := datasource.DBFromCtx(ctx).Where("id = ?", in.SpecId).First(ins).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, exception.NewNotFound("deploy spec %s not found", in.SpecId)
		}
		return nil, err
	}
	return ins, nil
}

func (i *DeploySpecServiceImpl) DeleteDeploySpec(ctx context.Context, in *deployspec.DeleteDeploySpecRequest) (*deployspec.DeploySpec, error) {
	ins, err := i.DescribeDeploySpec(ctx, deployspec.NewDescribeDeploySpecRequest(in.SpecId))
	if err != nil {
		return nil, err
	}
	if err := datasource.DBFromCtx(ctx).Delete(ins).Error; err != nil {
		return nil, err
	}
	event.Record(ctx, event.NewEventSpec().
		SetNamespace(event.GlobalAuditNamespace()).
		SetType(event.TypeDeploySpecDeleted).
		SetResourceKind(event.ResourceKindDeploySpec).
		SetResourceName(specResourceName(ins)).
		SetMessage("删除部署规格").
		SetOperator(in.Operator).
		SetLabel(event.LabelEnvironmentID, ins.EnvironmentId).
		SetLabel(event.LabelDeploySpecID, ins.Id))
	return ins, nil
}

func specResourceName(ins *deployspec.DeploySpec) string {
	if ins == nil {
		return ""
	}
	if n := strings.TrimSpace(ins.DisplayName); n != "" {
		return n
	}
	return ins.Name
}

func (i *DeploySpecServiceImpl) Resolve(ctx context.Context, in *deployspec.ResolveRequest) (*deployspec.ResolveResult, error) {
	if in == nil {
		return nil, exception.NewBadRequest("request required")
	}
	if err := in.Validate(); err != nil {
		return nil, exception.NewBadRequest("%s", err.Error())
	}
	out := &deployspec.ResolveResult{}
	if in.DeploySpecId != "" {
		ins, err := i.DescribeDeploySpec(ctx, deployspec.NewDescribeDeploySpecRequest(in.DeploySpecId))
		if err != nil {
			return nil, err
		}
		if ins.EnvironmentId != in.EnvironmentId || ins.DeployMode != in.DeployMode {
			return nil, exception.NewBadRequest("规格与当前环境/部署方式不匹配")
		}
		if in.Profile != "" && ins.Profile != in.Profile {
			return nil, exception.NewBadRequest("规格类型与当前选择不匹配（期望 %s，实际 %s）", in.Profile, ins.Profile)
		}
		if !ins.Enabled {
			return nil, exception.NewBadRequest("规格已禁用")
		}
		out.Source = deployspec.ResolveSourceExplicit
		out.Spec = ins
		return out, nil
	}

	profile := in.Profile
	if profile == "" {
		profile = deployspec.PROFILE_GENERAL
	}

	db := datasource.DBFromCtx(ctx)
	var def deployspec.DeploySpec
	err := db.
		Where("environment_id = ? AND deploy_mode = ? AND profile = ? AND is_default = ? AND enabled = ?",
			in.EnvironmentId, in.DeployMode, profile, true, true).
		First(&def).Error
	if err == nil {
		out.Source = deployspec.ResolveSourceDefault
		out.Spec = &def
		return out, nil
	}
	if err != gorm.ErrRecordNotFound {
		return nil, err
	}

	// 该类型尚未设默认：回落同类型 medium
	err = db.
		Where("environment_id = ? AND deploy_mode = ? AND profile = ? AND size = ? AND enabled = ?",
			in.EnvironmentId, in.DeployMode, profile, deployspec.SIZE_MEDIUM, true).
		First(&def).Error
	if err == nil {
		out.Source = deployspec.ResolveSourceDefault
		out.Spec = &def
		out.Message = "未设置该类型默认规格，已使用中档"
		return out, nil
	}
	if err != gorm.ErrRecordNotFound {
		return nil, err
	}

	out.Source = deployspec.ResolveSourceNone
	out.Message = "该规格类型尚未导入默认档，可手填资源或先导入规格"
	return out, nil
}

func (i *DeploySpecServiceImpl) assertUnique(ctx context.Context, envID string, mode deployspec.DEPLOY_MODE, profile deployspec.PROFILE, size deployspec.SIZE, name, excludeID string) error {
	if profile != deployspec.PROFILE_CUSTOM {
		q := datasource.DBFromCtx(ctx).Model(&deployspec.DeploySpec{}).
			Where("environment_id = ? AND deploy_mode = ? AND profile = ? AND size = ? AND enabled = ?",
				envID, mode, profile, size, true)
		if excludeID != "" {
			q = q.Where("id <> ?", excludeID)
		}
		var n int64
		if err := q.Count(&n).Error; err != nil {
			return err
		}
		if n > 0 {
			return exception.NewBadRequest("该环境已存在 %s/%s/%s 规格，请覆盖导入或编辑已有项", mode, profile, size)
		}
	}
	q := datasource.DBFromCtx(ctx).Model(&deployspec.DeploySpec{}).
		Where("environment_id = ? AND deploy_mode = ? AND name = ? AND enabled = ?",
			envID, mode, name, true)
	if excludeID != "" {
		q = q.Where("id <> ?", excludeID)
	}
	var n int64
	if err := q.Count(&n).Error; err != nil {
		return err
	}
	if n > 0 {
		return exception.NewBadRequest("该环境已存在同名规格「%s」", name)
	}
	return nil
}

// clearDefault 清除同环境、同部署方式、同类型下的其它默认标记（每类型至多一条默认）。
func clearDefault(tx *gorm.DB, envID string, mode deployspec.DEPLOY_MODE, profile deployspec.PROFILE, excludeID string) error {
	q := tx.Model(&deployspec.DeploySpec{}).
		Where("environment_id = ? AND deploy_mode = ? AND profile = ? AND is_default = ?",
			envID, mode, profile, true)
	if excludeID != "" {
		q = q.Where("id <> ?", excludeID)
	}
	return q.Update("is_default", false).Error
}
