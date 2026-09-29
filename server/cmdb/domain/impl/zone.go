package impl

import (
	"context"
	"strings"
	"time"

	"github.com/infraboard/shipdeck/server/cmdb/domain"

	"github.com/infraboard/mcube/v2/exception"
	"github.com/infraboard/mcube/v2/ioc/config/datasource"
	"github.com/infraboard/mcube/v2/types"
	"gorm.io/gorm"
)

func (i *DomainServiceImpl) QueryZones(ctx context.Context, in *domain.QueryZoneRequest) (*types.Set[*domain.DomainZone], error) {
	if in == nil {
		in = domain.NewQueryZoneRequest()
	}
	if in.PageRequest == nil {
		in.PageRequest = domain.NewQueryZoneRequest().PageRequest
	}
	db := datasource.DBFromCtx(ctx).Model(&domain.DomainZone{})
	if kw := strings.TrimSpace(in.Keywords); kw != "" {
		like := "%" + kw + "%"
		db = db.Where("apex LIKE ? OR note LIKE ?", like, like)
	}
	if ref := strings.TrimSpace(in.FacilityRef); ref != "" {
		db = db.Where("facility_ref = ?", ref)
	}
	if p := strings.TrimSpace(string(in.Provider)); p != "" {
		db = db.Where("provider = ?", p)
	}
	if s := strings.TrimSpace(in.SyncStatus); s != "" {
		db = db.Where("sync_status = ?", s)
	}
	out := domain.NewZoneSet()
	if err := db.Count(&out.Total).Error; err != nil {
		return nil, err
	}
	var rows []*domain.DomainZone
	if err := db.Order("apex asc").
		Offset(int(in.ComputeOffset())).
		Limit(int(in.PageSize)).
		Find(&rows).Error; err != nil {
		return nil, err
	}
	out.Items = rows
	return out, nil
}

func (i *DomainServiceImpl) DescribeZone(ctx context.Context, id string) (*domain.DomainZone, error) {
	id = strings.TrimSpace(id)
	if id == "" {
		return nil, exception.NewBadRequest("zone id is required")
	}
	var z domain.DomainZone
	err := datasource.DBFromCtx(ctx).Where("id = ?", id).First(&z).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, exception.NewNotFound("zone %s not found", id)
		}
		return nil, err
	}
	return &z, nil
}

func (i *DomainServiceImpl) CreateZone(ctx context.Context, in *domain.CreateZoneRequest) (*domain.DomainZone, error) {
	if in == nil {
		return nil, exception.NewBadRequest("request is required")
	}
	in.Normalize()
	if err := in.Validate(); err != nil {
		return nil, err
	}
	if _, err := i.loadDNSFacility(ctx, in.FacilityRef); err != nil {
		return nil, err
	}
	var exist domain.DomainZone
	err := datasource.DBFromCtx(ctx).Where("apex = ?", in.Apex).First(&exist).Error
	if err == nil {
		return nil, exception.NewConflict("zone apex %s already managed", in.Apex)
	}
	if err != gorm.ErrRecordNotFound {
		return nil, err
	}

	z := domain.NewDomainZone(in.Apex, in.FacilityRef, in.Provider)
	z.Note = in.Note
	z.CreateBy = strings.TrimSpace(in.CreateBy)
	if err := datasource.DBFromCtx(ctx).Create(z).Error; err != nil {
		return nil, err
	}
	if in.SyncAfter {
		if _, err := i.SyncZone(ctx, &domain.SyncZoneRequest{
			ZoneId:       z.Id,
			SyncBy:       in.CreateBy,
			Namespace:    in.Namespace,
			AgentEnvName: in.AgentEnvName,
		}); err != nil {
			return nil, exception.NewBadRequest("Zone 已创建，但提交同步失败: %v（可稍后 POST /domain/zones/{id}/sync）", err)
		}
		return i.DescribeZone(ctx, z.Id)
	}
	return z, nil
}

func (i *DomainServiceImpl) DeleteZone(ctx context.Context, id, deleteBy string) (*domain.DomainZone, error) {
	z, err := i.DescribeZone(ctx, id)
	if err != nil {
		return nil, err
	}
	db := datasource.DBFromCtx(ctx)
	if err := db.Where("zone_id = ?", z.Id).Delete(&domain.DnsRecord{}).Error; err != nil {
		return nil, err
	}
	if err := db.Model(&domain.HostBinding{}).
		Where("zone_id = ?", z.Id).
		Updates(map[string]any{"zone_id": "", "record_id": "", "update_at": time.Now()}).Error; err != nil {
		return nil, err
	}
	if err := db.Delete(z).Error; err != nil {
		return nil, err
	}
	_ = deleteBy
	return z, nil
}
