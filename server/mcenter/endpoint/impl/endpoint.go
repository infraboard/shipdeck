package impl

import (
	"context"
	"github.com/infraboard/shipdeck/server/mcenter/endpoint"
	"strings"
	"time"

	"github.com/infraboard/mcube/v2/exception"
	"github.com/infraboard/mcube/v2/ioc/config/datasource"
	"github.com/infraboard/mcube/v2/types"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

func (i *EndpointServiceImpl) QueryEndpoint(ctx context.Context, in *endpoint.QueryEndpointRequest) (*types.Set[*endpoint.Endpoint], error) {
	set := types.New[*endpoint.Endpoint]()
	query := datasource.DBFromCtx(ctx).Model(&endpoint.Endpoint{})
	if len(in.Services) > 0 && !in.IsMatchAllService() {
		query = query.Where("service IN ?", in.Services)
	}
	if err := query.Count(&set.Total).Error; err != nil {
		return nil, err
	}
	err := query.Order("service asc, path asc, method asc").Find(&set.Items).Error
	return set, err
}

func (i *EndpointServiceImpl) DescribeEndpoint(ctx context.Context, in *endpoint.DescribeEndpointRequest) (*endpoint.Endpoint, error) {
	ins := &endpoint.Endpoint{}
	err := datasource.DBFromCtx(ctx).Where("id = ?", in.Id).First(ins).Error
	if err == gorm.ErrRecordNotFound {
		return nil, exception.NewNotFound("endpoint %d not found", in.Id)
	}
	return ins, err
}

func (i *EndpointServiceImpl) RegistryEndpoint(ctx context.Context, in *endpoint.RegistryEndpointRequest) (*types.Set[*endpoint.Endpoint], error) {
	if err := in.Validate(); err != nil {
		return nil, err
	}
	set := types.New[*endpoint.Endpoint]()
	db := datasource.DBFromCtx(ctx)
	now := time.Now()

	for _, entry := range in.Items {
		if entry == nil {
			continue
		}
		entry.BuildUUID()
		if strings.TrimSpace(entry.Service) == "" {
			continue
		}
		ins := endpoint.NewEndpoint()
		ins.RouteEntry = *entry
		ins.CreatedAt = now

		err := db.Clauses(clause.OnConflict{
			Columns: []clause.Column{{Name: "uuid"}},
			DoUpdates: clause.AssignmentColumns([]string{
				"service", "version", "resource", "action", "access_mode", "action_label",
				"function_name", "path", "method", "description",
				"required_auth", "required_code", "required_perm", "perm", "open_to_api_key",
				"required_role", "required_audit", "required_approval", "required_namespace", "extras",
				"updated_at",
			}),
		}).Create(ins).Error
		if err != nil {
			return nil, err
		}
		set.Add(ins)
	}
	set.Total = int64(len(set.Items))
	return set, nil
}
