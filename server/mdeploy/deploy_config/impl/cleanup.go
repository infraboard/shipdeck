package impl

import (
	"context"
	"strings"

	"github.com/infraboard/shipdeck/server/flow/event"
	deployconfig "github.com/infraboard/shipdeck/server/mdeploy/deploy_config"

	"github.com/infraboard/mcube/v2/exception"
	"github.com/infraboard/mcube/v2/ioc/config/datasource"
	"gorm.io/gorm"
)

// DeleteByDeployUnit 删除部署单元关联的配置：关联、发布记录、DeployConfig 容器及私有配置块。
func (i *DeployConfigServiceImpl) DeleteByDeployUnit(ctx context.Context, in *deployconfig.DeleteByDeployUnitRequest) error {
	if in == nil {
		return exception.NewBadRequest("request is required")
	}
	if err := in.Validate(); err != nil {
		return exception.NewBadRequest("参数校验错误: %s", err)
	}
	unitID := strings.TrimSpace(in.DeployUnitId)
	ns := strings.TrimSpace(in.Namespace)
	operator := strings.TrimSpace(in.Operator)

	return datasource.DBFromCtx(ctx).Transaction(func(tx *gorm.DB) error {
		scopeUnit := func(q *gorm.DB) *gorm.DB {
			q = q.Where("deploy_unit_id = ?", unitID)
			if ns != "" {
				q = q.Where("namespace = ?", ns)
			}
			return q
		}

		if err := scopeUnit(tx).Delete(&deployconfig.ConfigAttachment{}).Error; err != nil {
			return err
		}
		if err := scopeUnit(tx).Delete(&deployconfig.ConfigRelease{}).Error; err != nil {
			return err
		}
		if err := scopeUnit(tx).Delete(&deployconfig.DeployConfig{}).Error; err != nil {
			return err
		}

		blockQ := tx.Model(&deployconfig.ConfigBlock{}).Where("owner_deploy_unit_id = ?", unitID)
		if ns != "" {
			blockQ = blockQ.Where("namespace = ?", ns)
		}
		var blocks []*deployconfig.ConfigBlock
		if err := blockQ.Find(&blocks).Error; err != nil {
			return err
		}
		for _, b := range blocks {
			if err := tx.Where("config_block_id = ?", b.Id).Delete(&deployconfig.ConfigBlockRevision{}).Error; err != nil {
				return err
			}
			if err := tx.Where("id = ?", b.Id).Delete(&deployconfig.ConfigBlock{}).Error; err != nil {
				return err
			}
			recordBlockEvent(ctx, b, event.TypeConfigBlockDeleted, "删除部署单元时清理私有配置块", operator)
		}
		return nil
	})
}
