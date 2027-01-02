package impl

import (
	"context"
	"encoding/json"
	"time"

	"github.com/google/uuid"
	"github.com/infraboard/shipdeck/server/artifact/artifact"

	"github.com/infraboard/mcube/v2/exception"
	"github.com/infraboard/mcube/v2/ioc/config/datasource"
	"gorm.io/gorm"
)

// RegisterPluginManifest 创建或更新插件 evidence 的 manifest 契约。
func (i *ServiceImpl) RegisterPluginManifest(ctx context.Context, in *artifact.RegisterPluginManifestRequest) (*artifact.PluginManifest, error) {
	if in == nil {
		return nil, exception.NewBadRequest("request is required")
	}
	in.Normalize()
	if err := in.Validate(); err != nil {
		return nil, err
	}
	db := datasource.DBFromCtx(ctx)
	var m artifact.PluginManifest
	err := db.Where("plugin_name = ? AND `schema` = ?", in.PluginName, in.Schema).First(&m).Error
	now := time.Now()
	if err == nil {
		m.Description = in.Description
		m.PluginVersion = in.PluginVersion
		m.Metrics = in.Metrics
		m.MetricTypes = in.MetricTypes
		m.Inputs = in.Inputs
		m.Scopes = in.Scopes
		if in.Enabled != nil {
			m.Enabled = *in.Enabled
		}
		m.UpdatedAt = &now
		if err := db.Save(&m).Error; err != nil {
			return nil, err
		}
		return &m, nil
	}
	if err != gorm.ErrRecordNotFound {
		return nil, err
	}
	enabled := true
	if in.Enabled != nil {
		enabled = *in.Enabled
	}
	m = artifact.PluginManifest{
		Id:            uuid.NewString(),
		PluginName:    in.PluginName,
		Schema:        in.Schema,
		Description:   in.Description,
		PluginVersion: in.PluginVersion,
		Metrics:       in.Metrics,
		MetricTypes:   in.MetricTypes,
		Inputs:        in.Inputs,
		Scopes:        in.Scopes,
		Enabled:       enabled,
		CreatedBy:     in.CreatedBy,
		CreatedAt:     now,
		UpdatedAt:     &now,
	}
	if err := db.Create(&m).Error; err != nil {
		return nil, err
	}
	return &m, nil
}

// QueryPluginManifests 按插件名、schema 等条件查询 manifest。
func (i *ServiceImpl) QueryPluginManifests(ctx context.Context, in *artifact.QueryPluginManifestsRequest) (*artifact.PluginManifestSet, error) {
	if in == nil {
		in = &artifact.QueryPluginManifestsRequest{}
	}
	in.Normalize()
	q := datasource.DBFromCtx(ctx).Model(&artifact.PluginManifest{})
	if in.PluginName != "" {
		q = q.Where("plugin_name = ?", in.PluginName)
	}
	if in.Schema != "" {
		q = q.Where("`schema` = ?", in.Schema)
	}
	if in.Enabled != nil {
		q = q.Where("enabled = ?", *in.Enabled)
	}
	var total int64
	if err := q.Count(&total).Error; err != nil {
		return nil, err
	}
	items := make([]*artifact.PluginManifest, 0)
	if err := q.Order("plugin_name ASC, `schema` ASC").Limit(in.Limit).Find(&items).Error; err != nil {
		return nil, err
	}
	return &artifact.PluginManifestSet{Total: int(total), Items: items}, nil
}

// validatePluginEvidence 校验通用 plugin evidence 的 manifest 与 metrics 键。
// 未注册或已禁用的插件拒绝上报；插件声明了 metrics 白名单时，多出的键拒绝。
func (i *ServiceImpl) ValidatePluginEvidence(ctx context.Context, in *artifact.ReportEvidenceRequest) error {
	var m artifact.PluginManifest
	err := datasource.DBFromCtx(ctx).
		Where("plugin_name = ? AND `schema` = ? AND enabled = ?", in.PluginName, in.Schema, true).
		First(&m).Error
	if err == gorm.ErrRecordNotFound {
		return exception.NewBadRequest("plugin manifest not registered or disabled: %s (%s)", in.PluginName, in.Schema)
	}
	if err != nil {
		return err
	}
	for k, v := range in.PluginMetrics {
		if !m.AllowsMetric(k) {
			return exception.NewBadRequest("plugin metric %s is not declared by manifest %s (%s)", k, in.PluginName, in.Schema)
		}
		if typ := m.MetricType(k); typ != "" && !pluginMetricTypeOK(v, typ) {
			return exception.NewBadRequest("plugin metric %s must be %s", k, typ)
		}
	}
	return nil
}

func pluginMetricTypeOK(v any, typ string) bool {
	switch typ {
	case "number":
		// go-restful / JSON 解码可能给 json.Number；同时兼容原生的 int/float 值。
		if n, ok := v.(json.Number); ok {
			_, err := n.Float64()
			return err == nil
		}
		switch v.(type) {
		case int, int8, int16, int32, int64, uint, uint8, uint16, uint32, uint64, float32, float64:
			return true
		default:
			return false
		}
	case "bool":
		_, ok := v.(bool)
		return ok
	case "string":
		_, ok := v.(string)
		return ok
	default:
		return false
	}
}
