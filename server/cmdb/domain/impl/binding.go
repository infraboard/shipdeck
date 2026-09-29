package impl

import (
	"context"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/infraboard/shipdeck/server/cmdb/domain"

	"github.com/infraboard/mcube/v2/exception"
	"github.com/infraboard/mcube/v2/ioc/config/datasource"
	"github.com/infraboard/mcube/v2/types"
	"gorm.io/gorm"
)

func (i *DomainServiceImpl) BindHostname(ctx context.Context, in *domain.BindHostnameRequest) (*domain.HostBinding, error) {
	if in == nil {
		return nil, exception.NewBadRequest("request is required")
	}
	if err := in.Validate(); err != nil {
		return nil, err
	}
	now := time.Now()
	db := datasource.DBFromCtx(ctx)
	var existing domain.HostBinding
	err := db.Where("hostname = ?", in.Hostname).First(&existing).Error
	zones, _ := i.allZones(ctx)
	z := domain.MatchZoneForHost(in.Hostname, zones)

	if err == nil {
		existing.GatewayFacilityRef = strings.TrimSpace(in.GatewayFacilityRef)
		existing.ExpectedValue = strings.TrimSpace(in.ExpectedValue)
		existing.Namespace = strings.TrimSpace(in.Namespace)
		existing.ApplicationId = strings.TrimSpace(in.ApplicationId)
		existing.Note = strings.TrimSpace(in.Note)
		existing.UpdateAt = now
		if z != nil {
			existing.ZoneId = z.Id
			existing.RecordId = i.findActiveRecordID(ctx, z.Id, in.Hostname)
		}
		if err := db.Save(&existing).Error; err != nil {
			return nil, err
		}
		_ = i.refreshBindingDrift(ctx, existing.ZoneId)
		return &existing, nil
	}
	if err != gorm.ErrRecordNotFound {
		return nil, err
	}

	b := &domain.HostBinding{
		Id:                 uuid.NewString(),
		Hostname:           in.Hostname,
		GatewayFacilityRef: strings.TrimSpace(in.GatewayFacilityRef),
		ExpectedValue:      strings.TrimSpace(in.ExpectedValue),
		Namespace:          strings.TrimSpace(in.Namespace),
		ApplicationId:      strings.TrimSpace(in.ApplicationId),
		Note:               strings.TrimSpace(in.Note),
		CreateAt:           now,
		UpdateAt:           now,
		CreateBy:           strings.TrimSpace(in.CreateBy),
	}
	if z != nil {
		b.ZoneId = z.Id
		b.RecordId = i.findActiveRecordID(ctx, z.Id, in.Hostname)
	}
	if err := db.Create(b).Error; err != nil {
		return nil, err
	}
	if b.ZoneId != "" {
		_ = i.refreshBindingDrift(ctx, b.ZoneId)
	}
	return b, nil
}

func (i *DomainServiceImpl) UnbindHostname(ctx context.Context, idOrHost string) (*domain.HostBinding, error) {
	key := strings.TrimSpace(idOrHost)
	if key == "" {
		return nil, exception.NewBadRequest("id or hostname is required")
	}
	db := datasource.DBFromCtx(ctx)
	var b domain.HostBinding
	err := db.Where("id = ?", key).First(&b).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			err = db.Where("hostname = ?", domain.NormalizeHostname(key)).First(&b).Error
		}
		if err != nil {
			if err == gorm.ErrRecordNotFound {
				return nil, exception.NewNotFound("binding %s not found", key)
			}
			return nil, err
		}
	}
	zoneID := b.ZoneId
	if err := db.Delete(&b).Error; err != nil {
		return nil, err
	}
	if zoneID != "" {
		_ = i.refreshBindingDrift(ctx, zoneID)
	}
	return &b, nil
}

func (i *DomainServiceImpl) QueryBindings(ctx context.Context, in *domain.QueryBindingRequest) (*types.Set[*domain.HostBinding], error) {
	if in == nil {
		in = domain.NewQueryBindingRequest()
	}
	if in.PageRequest == nil {
		in.PageRequest = domain.NewQueryBindingRequest().PageRequest
	}
	db := datasource.DBFromCtx(ctx).Model(&domain.HostBinding{})
	if h := domain.NormalizeHostname(in.Hostname); h != "" {
		db = db.Where("hostname = ?", h)
	}
	if z := strings.TrimSpace(in.ZoneId); z != "" {
		db = db.Where("zone_id = ?", z)
	}
	if g := strings.TrimSpace(in.GatewayFacilityRef); g != "" {
		db = db.Where("gateway_facility_ref = ?", g)
	}
	if ns := strings.TrimSpace(in.Namespace); ns != "" {
		db = db.Where("namespace = ?", ns)
	}
	out := domain.NewBindingSet()
	if err := db.Count(&out.Total).Error; err != nil {
		return nil, err
	}
	var rows []*domain.HostBinding
	if err := db.Order("hostname asc").
		Offset(int(in.ComputeOffset())).
		Limit(int(in.PageSize)).
		Find(&rows).Error; err != nil {
		return nil, err
	}
	out.Items = rows
	return out, nil
}

func (i *DomainServiceImpl) findActiveRecordID(ctx context.Context, zoneID, host string) string {
	var rec domain.DnsRecord
	err := datasource.DBFromCtx(ctx).
		Where("zone_id = ? AND phase = ? AND fqdn = ?", zoneID, domain.PHASE_ACTIVE, domain.NormalizeHostname(host)).
		Order("type asc").
		First(&rec).Error
	if err != nil {
		return ""
	}
	return rec.Id
}

// refreshBindingDrift 按 Binding.ExpectedValue 与云记录对账；不一致只打标记。
func (i *DomainServiceImpl) refreshBindingDrift(ctx context.Context, zoneID string) error {
	zoneID = strings.TrimSpace(zoneID)
	if zoneID == "" {
		return nil
	}
	db := datasource.DBFromCtx(ctx)
	var binds []*domain.HostBinding
	if err := db.Where("zone_id = ?", zoneID).Find(&binds).Error; err != nil {
		return err
	}
	now := time.Now()
	for _, b := range binds {
		if b == nil {
			continue
		}
		expect := strings.TrimSpace(b.ExpectedValue)
		var records []*domain.DnsRecord
		_ = db.Where("zone_id = ? AND phase = ? AND fqdn = ?", zoneID, domain.PHASE_ACTIVE, b.Hostname).
			Find(&records).Error
		drift := false
		msg := ""
		if expect != "" {
			vals := make([]string, 0, len(records))
			for _, r := range records {
				if r != nil {
					vals = append(vals, r.Value)
				}
			}
			if len(vals) == 0 || !domain.ValuesMatchTarget(vals, []string{expect}) {
				drift = true
				msg = "解析与 HostBinding.expected_value 不一致"
			}
		}
		for _, r := range records {
			if r == nil {
				continue
			}
			_ = db.Model(r).Updates(map[string]any{
				"drift":         drift,
				"drift_message": msg,
				"update_at":     now,
			}).Error
		}
	}
	return nil
}
