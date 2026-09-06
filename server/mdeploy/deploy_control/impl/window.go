package impl

import (
	"context"
	"strings"
	"time"

	deploycontrol "github.com/infraboard/shipdeck/server/mdeploy/deploy_control"

	"github.com/infraboard/mcube/v2/exception"
	"github.com/infraboard/mcube/v2/ioc/config/datasource"
	"github.com/infraboard/mcube/v2/types"
	"gorm.io/gorm"
)

func (i *DeployControlServiceImpl) CreateDeployWindow(ctx context.Context, in *deploycontrol.CreateDeployWindowRequest) (*deploycontrol.DeployWindow, error) {
	if in == nil {
		return nil, exception.NewBadRequest("request is required")
	}
	in.Normalize()
	if err := in.Validate(); err != nil {
		return nil, exception.NewBadRequest("%s", err)
	}
	ins := deploycontrol.NewDeployWindow(in.CreateDeployWindowSpec)
	ins.CreateBy = in.CreateBy
	if err := datasource.DBFromCtx(ctx).Create(ins).Error; err != nil {
		return nil, err
	}
	return ins, nil
}

func (i *DeployControlServiceImpl) UpdateDeployWindow(ctx context.Context, in *deploycontrol.UpdateDeployWindowRequest) (*deploycontrol.DeployWindow, error) {
	if in == nil {
		return nil, exception.NewBadRequest("request is required")
	}
	in.Normalize()
	if err := in.Validate(); err != nil {
		return nil, exception.NewBadRequest("%s", err)
	}
	ins, err := i.DescribeDeployWindow(ctx, &deploycontrol.DescribeDeployWindowRequest{WindowId: in.WindowId})
	if err != nil {
		return nil, err
	}
	ins.CreateDeployWindowSpec = in.CreateDeployWindowSpec
	now := time.Now()
	ins.UpdateAt = &now
	if err := datasource.DBFromCtx(ctx).Save(ins).Error; err != nil {
		return nil, err
	}
	return ins, nil
}

func (i *DeployControlServiceImpl) QueryDeployWindow(ctx context.Context, in *deploycontrol.QueryDeployWindowRequest) (*types.Set[*deploycontrol.DeployWindow], error) {
	if in == nil {
		in = deploycontrol.NewQueryDeployWindowRequest()
	}
	if in.PageRequest == nil {
		in.PageRequest = deploycontrol.NewQueryDeployWindowRequest().PageRequest
	}
	set := types.New[*deploycontrol.DeployWindow]()
	query := datasource.DBFromCtx(ctx).Model(&deploycontrol.DeployWindow{})
	if in.Kind != "" {
		query = query.Where("kind = ?", in.Kind)
	}
	if in.ScopeType != "" {
		query = query.Where("scope_type = ?", in.ScopeType)
	}
	if ref := strings.TrimSpace(in.ScopeRef); ref != "" {
		query = query.Where("scope_ref = ?", ref)
	}
	if in.Enabled != nil {
		query = query.Where("enabled = ?", *in.Enabled)
	}
	if kw := strings.TrimSpace(in.Keywords); kw != "" {
		like := "%" + kw + "%"
		query = query.Where("reason LIKE ? OR remark LIKE ? OR scope_ref LIKE ?", like, like, like)
	}
	if in.ActiveOnly {
		now := time.Now()
		query = query.Where("enabled = ? AND start_at <= ? AND end_at > ?", true, now, now)
	}
	if err := query.Count(&set.Total).Error; err != nil {
		return nil, err
	}
	err := query.Order("start_at DESC").
		Offset(int(in.ComputeOffset())).
		Limit(int(in.PageSize)).
		Find(&set.Items).Error
	return set, err
}

func (i *DeployControlServiceImpl) DescribeDeployWindow(ctx context.Context, in *deploycontrol.DescribeDeployWindowRequest) (*deploycontrol.DeployWindow, error) {
	if in == nil || strings.TrimSpace(in.WindowId) == "" {
		return nil, exception.NewBadRequest("window_id is required")
	}
	ins := &deploycontrol.DeployWindow{}
	if err := datasource.DBFromCtx(ctx).Where("id = ?", strings.TrimSpace(in.WindowId)).First(ins).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, exception.NewNotFound("deploy window %s not found", in.WindowId)
		}
		return nil, err
	}
	return ins, nil
}

func (i *DeployControlServiceImpl) DeleteDeployWindow(ctx context.Context, in *deploycontrol.DeleteDeployWindowRequest) (*deploycontrol.DeployWindow, error) {
	if in == nil || strings.TrimSpace(in.WindowId) == "" {
		return nil, exception.NewBadRequest("window_id is required")
	}
	ins, err := i.DescribeDeployWindow(ctx, &deploycontrol.DescribeDeployWindowRequest{WindowId: in.WindowId})
	if err != nil {
		return nil, err
	}
	if err := datasource.DBFromCtx(ctx).Where("id = ?", ins.Id).Delete(&deploycontrol.DeployWindow{}).Error; err != nil {
		return nil, err
	}
	return ins, nil
}

// listScopedWindows 按作用域优先级收集 enabled 窗口（environment > env_type > namespace > global）
func (i *DeployControlServiceImpl) listScopedWindows(ctx context.Context, envID, envType, namespace string) ([]*deploycontrol.DeployWindow, error) {
	scopes := []struct {
		t deploycontrol.SCOPE_TYPE
		r string
	}{
		{deploycontrol.SCOPE_ENVIRONMENT, envID},
		{deploycontrol.SCOPE_ENV_TYPE, envType},
		{deploycontrol.SCOPE_NAMESPACE, namespace},
		{deploycontrol.SCOPE_GLOBAL, ""},
	}
	var out []*deploycontrol.DeployWindow
	for _, s := range scopes {
		if s.t != deploycontrol.SCOPE_GLOBAL && strings.TrimSpace(s.r) == "" {
			continue
		}
		var items []*deploycontrol.DeployWindow
		q := datasource.DBFromCtx(ctx).Where("enabled = ? AND scope_type = ?", true, s.t)
		if s.t == deploycontrol.SCOPE_GLOBAL {
			q = q.Where("(scope_ref = ? OR scope_ref IS NULL OR scope_ref = '')", "")
		} else {
			q = q.Where("scope_ref = ?", s.r)
		}
		if err := q.Find(&items).Error; err != nil {
			return nil, err
		}
		out = append(out, items...)
	}
	return out, nil
}

func windowContains(w *deploycontrol.DeployWindow, now time.Time) bool {
	if w == nil {
		return false
	}
	tzName := strings.TrimSpace(w.Timezone)
	if tzName == "" {
		tzName = deploycontrol.DefaultTimezone
	}
	loc, err := time.LoadLocation(tzName)
	if err != nil {
		loc = time.Local
	}
	n := now.In(loc)
	start := w.StartAt.In(loc)
	end := w.EndAt.In(loc)
	return !n.Before(start) && n.Before(end)
}
