package impl

import (
	"context"
	"fmt"
	"regexp"
	"strings"
	"time"

	"github.com/infraboard/shipdeck/server/flow/event"

	"github.com/infraboard/mcube/v2/ioc/config/datasource"
	"github.com/infraboard/mcube/v2/types"
	"gorm.io/gorm"
)

// labelKeyPattern 只允许写入查询表达式的标签名。值仍然走参数，避免拼进 SQL。
var labelKeyPattern = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9_]{0,63}$`)

// AddEventSync 同步批量写入事件。
func (i *EventServiceImpl) AddEventSync(ctx context.Context, specs ...*event.EventSpec) (*types.Set[*event.Event], error) {
	set := types.New[*event.Event]()
	if len(specs) == 0 {
		return set, nil
	}

	items := make([]*event.Event, 0, len(specs))
	for _, spec := range specs {
		if spec == nil {
			continue
		}
		spec.Namespace = event.NormalizeNamespace(spec.Namespace)
		if spec.Label == nil {
			spec.Label = map[string]string{}
		}
		if spec.Meta == nil {
			spec.Meta = map[string]string{}
		}
		spec.SyncIndexedLabels()
		items = append(items, event.NewEvent(*spec))
	}
	if len(items) == 0 {
		return set, nil
	}

	if err := datasource.DBFromCtx(ctx).Create(items).Error; err != nil {
		return nil, err
	}
	set.Items = items
	set.Total = int64(len(items))
	return set, nil
}

func parseQueryTime(raw string) (time.Time, bool) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return time.Time{}, false
	}
	for _, layout := range []string{time.RFC3339Nano, time.RFC3339, "2006-01-02 15:04:05", "2006-01-02"} {
		if t, err := time.ParseInLocation(layout, raw, time.Local); err == nil {
			return t, true
		}
	}
	return time.Time{}, false
}

// QueryEvent 按类型、资源、标签等条件查询事件。
func (i *EventServiceImpl) QueryEvent(ctx context.Context, in *event.QueryEventRequest) (*types.Set[*event.Event], error) {
	if in == nil {
		in = event.NewQueryEventRequest()
	}
	in.ApplyConvenienceFilters()
	in.EnsureAuditNamespace()

	set := types.New[*event.Event]()
	db := datasource.DBFromCtx(ctx)
	query := db.Model(&event.Event{})
	dialect := db.Dialector.Name()

	spaceCode := strings.TrimSpace(in.SpaceCode)
	kindFilter := strings.TrimSpace(in.ResourceKind)
	nsID := strings.TrimSpace(in.NamespaceID)

	if spaceCode != "" {
		// 空间治理聚合：不走单 Namespace 过滤；namespace_id 只用于 OR 左支。
		if in.Label != nil {
			delete(in.Label, event.LabelNamespaceID)
		}
		in.ResourceKind = ""
		var err error
		query, err = applySpaceAuditScope(query, spaceCode, nsID, kindFilter)
		if err != nil {
			return nil, err
		}
	} else {
		if ns := strings.TrimSpace(in.Namespace); ns != "" {
			// default 同时兼容历史空 Namespace 数据，避免全局操作记录漏查
			if ns == event.NormalizeNamespace("") {
				query = query.Where("namespace = ? OR namespace = '' OR namespace IS NULL", ns)
			} else {
				query = query.Where("namespace = ?", ns)
			}
		}
		if kindFilter != "" {
			query = query.Where("resource_kind = ?", kindFilter)
		}
	}

	if t := strings.TrimSpace(in.Type); t != "" {
		query = query.Where("type = ?", t)
	}
	if start, ok := parseQueryTime(in.StartTime); ok {
		query = query.Where("time >= ?", start)
	}
	if end, ok := parseQueryTime(in.EndTime); ok {
		query = query.Where("time <= ?", end)
	}

	// 操作人：label.operator 或 source（兼容仅写了 source 的旧数据）
	operatorFilter := strings.TrimSpace(in.Operator)
	if operatorFilter != "" {
		switch dialect {
		case "postgres":
			query = query.Where("(source = ? OR label->>? = ?)", operatorFilter, event.LabelOperator, operatorFilter)
		case "mysql", "sqlite":
			// 用拆出来的 operator 列（而不是 label JSON）：否则每行都要做一次 JSON 提取，
			// 索引也用不上 —— 这是与 actor_kind 同一类的性能坑（实测 0.4s → 毫秒级）。
			// source 仍然保留在 OR 里，兼容只写了 source 的历史数据。
			query = query.Where("(source = ? OR operator = ?)", operatorFilter, event.ClipIndexedID(operatorFilter))
		default:
			return nil, fmt.Errorf("unsupported dialect for operator filter: %s", dialect)
		}
	}

	for k, v := range in.Label {
		if operatorFilter != "" && k == event.LabelOperator {
			continue
		}
		if col, ok := event.IndexedLabelColumn(k); ok {
			query = query.Where(col+" = ?", event.ClipIndexedID(v))
			continue
		}
		expr, args, err := labelEqualsExpr(dialect, k, v)
		if err != nil {
			return nil, err
		}
		query = query.Where(expr, args...)
	}

	orderBy := in.OrderBy
	if orderBy == "" {
		orderBy = event.ORDER_BY_DESC
	}
	query = query.Order(fmt.Sprintf("time %s", orderBy))

	if err := query.Count(&set.Total).Error; err != nil {
		return nil, err
	}

	if !in.SkipPage {
		query = query.
			Offset(int(in.ComputeOffset())).
			Limit(int(in.PageSize))
	}

	if err := query.Find(&set.Items).Error; err != nil {
		return nil, err
	}
	return set, nil
}

func labelEqualsExpr(dialect, key, value string) (string, []any, error) {
	if !labelKeyPattern.MatchString(key) {
		return "", nil, fmt.Errorf("invalid event label key %q", key)
	}
	switch dialect {
	case "postgres":
		return "label->>? = ?", []any{key, value}, nil
	case "mysql", "sqlite":
		return fmt.Sprintf("JSON_UNQUOTE(JSON_EXTRACT(label, '$.%s')) = ?", key), []any{value}, nil
	default:
		return "", nil, fmt.Errorf("unsupported dialect for label filter: %s", dialect)
	}
}

func applySpaceAuditScope(
	query *gorm.DB,
	spaceCode, nsID, kindFilter string,
) (*gorm.DB, error) {
	bizKinds := event.SpaceAuditBizResourceKinds()
	sysNS := event.GlobalAuditNamespace()

	wantNS := kindFilter == "" || kindFilter == event.ResourceKindNamespace
	wantBiz := kindFilter == "" || event.IsSpaceAuditBizKind(kindFilter)
	if kindFilter != "" && !wantNS && !wantBiz {
		return query.Where("1 = 0"), nil
	}

	switch {
	case wantNS && !wantBiz:
		if nsID == "" {
			return query.Where("1 = 0"), nil
		}
		return query.Where(
			"namespace = ? AND resource_kind = ? AND namespace_id = ?",
			sysNS, event.ResourceKindNamespace, event.ClipIndexedID(nsID),
		), nil
	case !wantNS && wantBiz:
		if kindFilter != "" {
			return query.Where("namespace = ? AND resource_kind = ?", spaceCode, kindFilter), nil
		}
		return query.Where("namespace = ? AND resource_kind IN ?", spaceCode, bizKinds), nil
	default:
		bizClause := "namespace = ? AND resource_kind IN ?"
		bizArgs := []any{spaceCode, bizKinds}
		if nsID == "" {
			return query.Where(bizClause, bizArgs...), nil
		}
		nsClause := "namespace = ? AND resource_kind = ? AND namespace_id = ?"
		nsArgs := []any{sysNS, event.ResourceKindNamespace, event.ClipIndexedID(nsID)}
		return query.Where("("+nsClause+") OR ("+bizClause+")", append(nsArgs, bizArgs...)...), nil
	}
}
