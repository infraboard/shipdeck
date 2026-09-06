package impl

import (
	"github.com/infraboard/shipdeck/server/cmdb/resource"

	"github.com/infraboard/mcube/v2/ioc"
	"github.com/infraboard/mcube/v2/ioc/config/datasource"
	"github.com/infraboard/mcube/v2/ioc/config/log"
	"github.com/rs/zerolog"
)

func init() {
	ioc.Controller().Registry(&ResourceServiceImpl{})
}

var _ resource.Service = (*ResourceServiceImpl)(nil)

// ResourceServiceImpl 资源池业务实现（CRUD / Upsert / 侧表双写 / 组合查询）。
type ResourceServiceImpl struct {
	ioc.ObjectImpl
	log *zerolog.Logger
}

func (i *ResourceServiceImpl) Name() string {
	return resource.APP_NAME
}

func (i *ResourceServiceImpl) Init() error {
	i.log = log.Sub(i.Name())
	if datasource.DB() != nil && datasource.Get().AutoMigrate {
		if err := datasource.DB().AutoMigrate(
			&resource.Resource{},
			&resource.ResourceLabel{},
			&resource.ResourceAddress{},
			&resource.ResourceAttr{},
			&resource.NamespaceSyncPolicy{},
		); err != nil {
			i.log.Error().Msgf("auto migrate error, %s", err)
			return err
		}
	}
	return nil
}
