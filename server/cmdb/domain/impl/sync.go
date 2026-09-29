package impl

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/infraboard/shipdeck/server/cmdb/domain"
	"github.com/infraboard/shipdeck/server/cmdb/environment"
	"github.com/infraboard/shipdeck/server/cmdb/resource"

	"github.com/infraboard/mcube/v2/exception"
	"github.com/infraboard/mcube/v2/ioc/config/datasource"
	"gorm.io/gorm"
)

// SyncZone 提交 tencent_domain 资源同步 Job；拉云只在插件内执行。
func (i *DomainServiceImpl) SyncZone(ctx context.Context, in *domain.SyncZoneRequest) (*domain.SyncZoneResult, error) {
	if in == nil {
		return nil, exception.NewBadRequest("request is required")
	}
	if err := in.Validate(); err != nil {
		return nil, err
	}
	z, err := i.DescribeZone(ctx, in.ZoneId)
	if err != nil {
		return nil, err
	}
	fac, err := i.loadDNSFacility(ctx, z.FacilityRef)
	if err != nil {
		return nil, err
	}
	secretID := strings.TrimSpace(fac.CredentialSecretId)
	if secretID == "" {
		return nil, exception.NewBadRequest("DNS 设施未绑定 credential_secret_id，无法提交同步 Job")
	}
	if strings.TrimSpace(in.AgentEnvName) == "" {
		return nil, exception.NewBadRequest("agent_env_name is required：提交同步 Job 需指定 Agent 环境")
	}
	env, err := environment.GetService().DescribeEnvironment(ctx, environment.NewDescribeEnvironmentRequest(fac.EnvironmentId))
	if err != nil {
		return nil, err
	}
	region, err := pickSyncRegion(fac.Region, env)
	if err != nil {
		return nil, err
	}

	jobNames, err := matchDomainSyncJobNames(ctx, fac.EnvironmentId, firstNonEmpty(in.Namespace, fac.Namespace, env.Namespace), secretID)
	if err != nil {
		return nil, err
	}
	if len(jobNames) == 0 {
		return nil, exception.NewBadRequest(
			"系统空间未找到匹配的资源同步 Job（purpose=resource_sync, vendor=tencent, category=%s）；请导入 plugins/tencent_sync/domain",
			resource.CATEGORY_TENCENT_DOMAIN,
		)
	}

	now := time.Now()
	_ = datasource.DBFromCtx(ctx).Model(z).Updates(map[string]any{
		"sync_status":       domain.SYNC_RUNNING,
		"last_sync_message": "submitted job",
		"update_at":         now,
	}).Error

	extra := map[string]string{}
	if ref := strings.TrimSpace(z.FacilityRef); ref != "" {
		extra["facility_ref"] = ref
	}

	runOut, err := environment.GetService().RunAssetSync(ctx, &environment.RunAssetSyncRequest{
		EnvironmentId:    fac.EnvironmentId,
		Namespace:        firstNonEmpty(in.Namespace, fac.Namespace, env.Namespace),
		Operator:         in.SyncBy,
		ChannelKind:      environment.AssetSyncChannelSecret,
		ChannelId:        secretID,
		JobNames:         jobNames,
		Region:           region,
		InstanceIDs:      []string{z.Apex},
		AgentEnvName:     in.AgentEnvName,
		DryRun:           in.DryRun,
		ExtraInputParams: extra,
	})
	if err != nil {
		i.markSyncFailed(ctx, z, err)
		return nil, err
	}

	jobName := ""
	taskID := ""
	if runOut != nil && len(runOut.Tasks) > 0 && runOut.Tasks[0] != nil {
		jobName = strings.TrimSpace(runOut.Tasks[0].RefJobName)
		taskID = strings.TrimSpace(runOut.Tasks[0].Id)
	}
	if jobName == "" && len(jobNames) > 0 {
		jobName = jobNames[0]
	}
	if taskID != "" {
		_ = datasource.DBFromCtx(ctx).Model(z).Updates(map[string]any{
			"last_sync_task_id": taskID,
			"last_sync_message": "submitted job " + taskID,
			"update_at":         time.Now(),
		}).Error
		z.LastSyncTaskId = taskID
	}
	msg := "已提交域名同步任务（插件拉云后 Apply）"
	if runOut != nil && strings.TrimSpace(runOut.Message) != "" {
		msg = runOut.Message
	}
	return &domain.SyncZoneResult{
		Zone:    z,
		Action:  "submitted",
		Message: msg,
		JobName: jobName,
		TaskId:  taskID,
	}, nil
}

func pickSyncRegion(facilityRegion string, env *environment.Environment) (string, error) {
	region := strings.TrimSpace(facilityRegion)
	if region == "" && env != nil {
		region = strings.TrimSpace(env.Region)
	}
	allowed := []string{}
	if env != nil {
		allowed = env.EffectiveResourceRegions()
	}
	if region == "" && len(allowed) > 0 {
		region = allowed[0]
	}
	if region == "" {
		return "", exception.NewBadRequest("无法确定同步 region：请在 DNS 设施或环境上配置地域，或配置环境资源地域列表")
	}
	if len(allowed) > 0 {
		ok := false
		for _, r := range allowed {
			if r == region {
				ok = true
				break
			}
		}
		if !ok {
			// DNS 设施地域常与 CVM 资源地域列表不一致：回落到环境默认/列表首项
			fallback := ""
			if env != nil {
				fallback = strings.TrimSpace(env.Region)
			}
			if fallback == "" {
				fallback = allowed[0]
			}
			inAllowed := false
			for _, r := range allowed {
				if r == fallback {
					inAllowed = true
					break
				}
			}
			if !inAllowed {
				fallback = allowed[0]
			}
			region = fallback
		}
	}
	return region, nil
}

func matchDomainSyncJobNames(ctx context.Context, environmentID, namespace, secretID string) ([]string, error) {
	set, err := environment.GetService().ListAssetSyncJobs(ctx, &environment.ListAssetSyncJobsRequest{
		EnvironmentId: environmentID,
		Namespace:     namespace,
		ChannelKind:   environment.AssetSyncChannelSecret,
		ChannelId:     secretID,
	})
	if err != nil {
		return nil, err
	}
	wantVendor := "tencent"
	wantCat := resource.CATEGORY_TENCENT_DOMAIN
	names := make([]string, 0)
	for _, j := range set.Items {
		if j == nil {
			continue
		}
		if strings.ToLower(strings.TrimSpace(j.Vendor)) != wantVendor {
			continue
		}
		if strings.ToLower(strings.TrimSpace(j.Category)) != wantCat {
			continue
		}
		names = append(names, j.Name)
	}
	return names, nil
}

// ApplyZoneSync 插件入站：云侧 RR 全量对齐本地（2A，单事务）。
func (i *DomainServiceImpl) ApplyZoneSync(ctx context.Context, in *domain.ApplyZoneSyncRequest) (*domain.SyncZoneResult, error) {
	if err := in.Validate(); err != nil {
		return nil, err
	}
	db := datasource.DBFromCtx(ctx)
	z, err := i.findOrCreateZoneForApply(ctx, in)
	if err != nil {
		return nil, err
	}

	result := &domain.SyncZoneResult{Pulled: len(in.Records), Action: "applied"}
	err = db.Transaction(func(tx *gorm.DB) error {
		now := time.Now()
		seen := map[string]struct{}{}
		for _, rr := range in.Records {
			ext := strings.TrimSpace(rr.ExternalId)
			if ext == "" {
				continue
			}
			seen[ext] = struct{}{}
			if _, err := upsertLocalRecordTx(tx, z, rr, now); err != nil {
				return err
			}
			result.Upserted++
		}

		var locals []*domain.DnsRecord
		if err := tx.Where("zone_id = ? AND phase = ?", z.Id, domain.PHASE_ACTIVE).Find(&locals).Error; err != nil {
			return err
		}
		for _, loc := range locals {
			if loc == nil || loc.ExternalId == "" {
				continue
			}
			if _, ok := seen[loc.ExternalId]; ok {
				continue
			}
			if err := tx.Model(loc).Updates(map[string]any{
				"phase":     domain.PHASE_MISSING,
				"update_at": now,
				"sync_at":   now,
			}).Error; err != nil {
				return err
			}
			result.MarkedMissing++
		}

		var activeCount int64
		if err := tx.Model(&domain.DnsRecord{}).
			Where("zone_id = ? AND phase = ?", z.Id, domain.PHASE_ACTIVE).
			Count(&activeCount).Error; err != nil {
			return err
		}

		if id := strings.TrimSpace(in.ExternalDomainId); id != "" {
			z.ExternalDomainId = id
		}
		z.SyncStatus = domain.SYNC_OK
		z.LastSyncAt = &now
		z.LastSyncMessage = "ok"
		z.RecordCount = int(activeCount)
		z.UpdateAt = now
		return tx.Save(z).Error
	})
	if err != nil {
		i.markSyncFailed(ctx, z, err)
		return nil, err
	}
	_ = i.refreshBindingDrift(ctx, z.Id)
	result.Zone = z
	result.Message = fmt.Sprintf("applied records upserted=%d missing=%d", result.Upserted, result.MarkedMissing)
	return result, nil
}

func (i *DomainServiceImpl) findOrCreateZoneForApply(ctx context.Context, in *domain.ApplyZoneSyncRequest) (*domain.DomainZone, error) {
	db := datasource.DBFromCtx(ctx)
	var z domain.DomainZone
	err := db.Where("apex = ?", in.Apex).First(&z).Error
	if err == nil {
		if ref := strings.TrimSpace(in.FacilityRef); ref != "" && z.FacilityRef == "" {
			z.FacilityRef = ref
			_ = db.Model(&z).Update("facility_ref", ref).Error
		}
		return &z, nil
	}
	if err != gorm.ErrRecordNotFound {
		return nil, err
	}
	ref := strings.TrimSpace(in.FacilityRef)
	if ref == "" {
		return nil, exception.NewBadRequest("zone %s 尚未纳管且未提供 facility_ref，无法自动创建", in.Apex)
	}
	if _, err := i.loadDNSFacility(ctx, ref); err != nil {
		return nil, err
	}
	created := domain.NewDomainZone(in.Apex, ref, in.Provider)
	created.CreateBy = strings.TrimSpace(in.SyncBy)
	created.ExternalDomainId = strings.TrimSpace(in.ExternalDomainId)
	if err := db.Create(created).Error; err != nil {
		return nil, err
	}
	return created, nil
}

func upsertLocalRecordTx(tx *gorm.DB, z *domain.DomainZone, rr domain.ApplyRecordItem, now time.Time) (*domain.DnsRecord, error) {
	var existing domain.DnsRecord
	err := tx.Where("zone_id = ? AND external_id = ?", z.Id, rr.ExternalId).First(&existing).Error
	fqdn := domain.RecordFQDN(rr.Name, z.Apex)
	enabled := rr.Enabled
	if err == nil {
		existing.Name = rr.Name
		existing.Type = strings.ToUpper(rr.Type)
		existing.Value = rr.Value
		existing.TTL = rr.TTL
		existing.Line = rr.Line
		existing.Enabled = enabled
		existing.Phase = domain.PHASE_ACTIVE
		existing.FQDN = fqdn
		existing.UpdateAt = now
		existing.SyncAt = &now
		if err := tx.Save(&existing).Error; err != nil {
			return nil, err
		}
		return &existing, nil
	}
	if err != gorm.ErrRecordNotFound {
		return nil, err
	}
	rec := &domain.DnsRecord{
		Id:         uuid.NewString(),
		ZoneId:     z.Id,
		ExternalId: rr.ExternalId,
		Name:       rr.Name,
		Type:       strings.ToUpper(rr.Type),
		Value:      rr.Value,
		TTL:        rr.TTL,
		Line:       rr.Line,
		Enabled:    enabled,
		Phase:      domain.PHASE_ACTIVE,
		FQDN:       fqdn,
		CreateAt:   now,
		UpdateAt:   now,
		SyncAt:     &now,
	}
	if err := tx.Create(rec).Error; err != nil {
		return nil, err
	}
	return rec, nil
}

func (i *DomainServiceImpl) markSyncFailed(ctx context.Context, z *domain.DomainZone, err error) {
	if z == nil {
		return
	}
	now := time.Now()
	msg := ""
	if err != nil {
		msg = err.Error()
		if len(msg) > 1000 {
			msg = msg[:1000]
		}
	}
	_ = datasource.DBFromCtx(ctx).Model(&domain.DomainZone{}).Where("id = ?", z.Id).Updates(map[string]any{
		"sync_status":       domain.SYNC_FAILED,
		"last_sync_at":      now,
		"last_sync_message": msg,
		"update_at":         now,
	}).Error
}

func firstNonEmpty(vals ...string) string {
	for _, v := range vals {
		if strings.TrimSpace(v) != "" {
			return strings.TrimSpace(v)
		}
	}
	return ""
}
