package impl

import (
	"context"
	"github.com/infraboard/shipdeck/server/flow/agent_metric"
	"time"

	"github.com/infraboard/mcube/v2/exception"
	"github.com/infraboard/mcube/v2/ioc/config/datasource"
	"github.com/infraboard/mcube/v2/types"
	"gorm.io/gorm"
)

func (i *ServiceImpl) Save(ctx context.Context, in *agent_metric.Metric) error {
	if in.AgentId == "" {
		return exception.NewBadRequest("agent_id is required")
	}
	in.ReportTime = time.Now()
	return i.publishMetricEvent(ctx, in)
}

func (i *ServiceImpl) Query(ctx context.Context, in *agent_metric.QueryRequest) (*types.Set[*agent_metric.Metric], error) {
	set := types.New[*agent_metric.Metric]()
	query := datasource.DBFromCtx(ctx).Model(&agent_metric.Metric{})

	if in.AgentId != "" {
		query = query.Where("agent_id = ?", in.AgentId)
	}
	if in.Hours > 0 {
		since := time.Now().Add(-time.Duration(in.Hours) * time.Hour)
		query = query.Where("report_time >= ?", since)
		// 约 1 点/分钟；给足窗口上限，避免前端漏传大 page_size
		need := uint64(in.Hours*60 + 60)
		if need > 2000 {
			need = 2000
		}
		if in.PageSize == 0 || in.PageSize < need {
			in.PageSize = need
		}
	}

	err := query.Count(&set.Total).Error
	if err != nil {
		return nil, err
	}

	query = query.
		Order("report_time desc").
		Limit(int(in.PageSize)).
		Offset(int(in.ComputeOffset()))

	if err := query.Find(&set.Items).Error; err != nil {
		return nil, err
	}

	return set, nil
}

func (i *ServiceImpl) DescribeLatest(ctx context.Context, agentId string) (*agent_metric.Metric, error) {
	if agentId == "" {
		return nil, exception.NewBadRequest("agent_id is required")
	}

	metric := &agent_metric.Metric{}
	query := datasource.DBFromCtx(ctx).
		Where("agent_id = ?", agentId).
		Order("report_time desc").
		Limit(1)

	if err := query.First(metric).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, exception.NewNotFound("agent %s 的指标未找到", agentId)
		}
		return nil, err
	}

	return metric, nil
}

func (i *ServiceImpl) Clean(ctx context.Context, in *agent_metric.CleanRequest) (*agent_metric.CleanResponse, error) {
	if in.BeforeHours <= 0 {
		return nil, exception.NewBadRequest("before_hours must be greater than 0")
	}

	beforeTime := time.Now().Unix() - (in.BeforeHours * 3600)

	result := datasource.DBFromCtx(ctx).
		Where("report_time < ?", beforeTime).
		Delete(&agent_metric.Metric{})

	if result.Error != nil {
		i.log.Error().Err(result.Error).Int64("before_hours", in.BeforeHours).Msg("清理旧指标数据失败")
		return nil, result.Error
	}

	i.log.Info().Int64("before_hours", in.BeforeHours).Int64("deleted_rows", result.RowsAffected).Msg("清理旧指标数据成功")
	return &agent_metric.CleanResponse{
		Deleted: result.RowsAffected,
	}, nil
}
