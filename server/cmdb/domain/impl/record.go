package impl

import (
	"context"
	"strings"

	"github.com/infraboard/shipdeck/server/cmdb/domain"

	"github.com/infraboard/mcube/v2/exception"
	"github.com/infraboard/mcube/v2/ioc/config/datasource"
	"github.com/infraboard/mcube/v2/types"
	"gorm.io/gorm"
)

func (i *DomainServiceImpl) QueryRecords(ctx context.Context, in *domain.QueryRecordRequest) (*types.Set[*domain.DnsRecord], error) {
	if in == nil {
		in = domain.NewQueryRecordRequest()
	}
	if in.PageRequest == nil {
		in.PageRequest = domain.NewQueryRecordRequest().PageRequest
	}
	if err := in.Validate(); err != nil {
		return nil, err
	}
	db := datasource.DBFromCtx(ctx).Model(&domain.DnsRecord{}).Where("zone_id = ?", strings.TrimSpace(in.ZoneId))
	if kw := strings.TrimSpace(in.Keywords); kw != "" {
		like := "%" + kw + "%"
		db = db.Where("name LIKE ? OR value LIKE ? OR fqdn LIKE ?", like, like, like)
	}
	if t := strings.TrimSpace(in.Type); t != "" {
		db = db.Where("type = ?", strings.ToUpper(t))
	}
	if p := strings.TrimSpace(in.Phase); p != "" {
		db = db.Where("phase = ?", p)
	}
	if n := strings.TrimSpace(in.Name); n != "" {
		db = db.Where("name = ?", n)
	}
	out := domain.NewRecordSet()
	if err := db.Count(&out.Total).Error; err != nil {
		return nil, err
	}
	var rows []*domain.DnsRecord
	if err := db.Order("name asc, type asc").
		Offset(int(in.ComputeOffset())).
		Limit(int(in.PageSize)).
		Find(&rows).Error; err != nil {
		return nil, err
	}
	out.Items = rows
	return out, nil
}

func (i *DomainServiceImpl) DescribeRecord(ctx context.Context, id string) (*domain.DnsRecord, error) {
	id = strings.TrimSpace(id)
	if id == "" {
		return nil, exception.NewBadRequest("record id is required")
	}
	var r domain.DnsRecord
	err := datasource.DBFromCtx(ctx).Where("id = ?", id).First(&r).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, exception.NewNotFound("record %s not found", id)
		}
		return nil, err
	}
	return &r, nil
}

func (i *DomainServiceImpl) UpsertRecord(ctx context.Context, in *domain.UpsertRecordRequest) (*domain.DnsRecord, error) {
	_ = ctx
	_ = in
	return nil, exception.NewBadRequest(
		"写云解析不在主仓执行；请通过 plugins/tencent_sync/domain 同步（资源同步唯一标准），业务侧仅 Apply 镜像",
	)
}

func (i *DomainServiceImpl) DeleteRecord(ctx context.Context, in *domain.DeleteRecordRequest) (*domain.DnsRecord, error) {
	_ = ctx
	_ = in
	return nil, exception.NewBadRequest(
		"删云解析不在主仓执行；请通过 plugins/tencent_sync/domain 同步（资源同步唯一标准）",
	)
}

func (i *DomainServiceImpl) ResolveHostname(ctx context.Context, in *domain.ResolveHostnameRequest) (*domain.ResolveHostnameResult, error) {
	if in == nil {
		return nil, exception.NewBadRequest("request is required")
	}
	host := domain.NormalizeHostname(in.Host)
	out := &domain.ResolveHostnameResult{Host: host}
	if host == "" {
		return nil, exception.NewBadRequest("host is required")
	}
	zones, err := i.allZones(ctx)
	if err != nil {
		return nil, err
	}
	z := domain.MatchZoneForHost(host, zones)
	if z == nil {
		return out, nil
	}
	out.Zone = z
	var records []*domain.DnsRecord
	if err := datasource.DBFromCtx(ctx).
		Where("zone_id = ? AND phase = ? AND fqdn = ?", z.Id, domain.PHASE_ACTIVE, host).
		Find(&records).Error; err != nil {
		return nil, err
	}
	out.Records = records
	var bind domain.HostBinding
	if err := datasource.DBFromCtx(ctx).Where("hostname = ?", host).First(&bind).Error; err == nil {
		out.Binding = &bind
	}
	return out, nil
}

func (i *DomainServiceImpl) allZones(ctx context.Context) ([]*domain.DomainZone, error) {
	var rows []*domain.DomainZone
	if err := datasource.DBFromCtx(ctx).Find(&rows).Error; err != nil {
		return nil, err
	}
	return rows, nil
}
