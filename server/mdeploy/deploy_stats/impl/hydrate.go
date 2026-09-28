package impl

import (
	"context"
	"strings"

	"github.com/infraboard/shipdeck/server/flow/application"
	"github.com/infraboard/shipdeck/server/mcenter/namespace"
	deploystats "github.com/infraboard/shipdeck/server/mdeploy/deploy_stats"

	"github.com/infraboard/mcube/v2/ioc/config/datasource"
)

func (i *ServiceImpl) hydrateNamespaces(ctx context.Context, rows []*deploystats.NamedRow) {
	codes := uniqueKeys(len(rows), func(idx int) string {
		if rows[idx] == nil {
			return ""
		}
		if rows[idx].Namespace != "" {
			return rows[idx].Namespace
		}
		return rows[idx].Key
	})
	if len(codes) == 0 {
		return
	}
	req := namespace.NewQueryNamespaceRequest()
	req.PageSize = 500
	req.AddCodes(codes...)
	set, err := namespace.GetService().QueryNamespace(ctx, req)
	if err != nil || set == nil {
		return
	}
	names := map[string]string{}
	ids := map[string]uint64{}
	for _, ns := range set.Items {
		if ns == nil {
			continue
		}
		label := strings.TrimSpace(ns.Name)
		if label == "" {
			label = ns.Code
		}
		names[ns.Code] = label
		ids[ns.Code] = ns.Id
	}
	for _, row := range rows {
		if row == nil {
			continue
		}
		code := row.Namespace
		if code == "" {
			code = row.Key
		}
		if n := names[code]; n != "" {
			row.Name = n
		} else if row.Name == "" {
			row.Name = code
		}
		if id := ids[code]; id != 0 {
			row.NamespaceId = id
		}
	}
}

func (i *ServiceImpl) hydrateApps(ctx context.Context, rows []*deploystats.NamedRow) {
	ids := uniqueKeys(len(rows), func(idx int) string {
		if rows[idx] == nil {
			return ""
		}
		if rows[idx].AppId != "" {
			return rows[idx].AppId
		}
		return rows[idx].Key
	})
	if len(ids) == 0 {
		return
	}
	type appName struct {
		Id          string
		Name        string
		DisplayName string
	}
	var items []appName
	if err := datasource.DBFromCtx(ctx).Table((&application.Application{}).TableName()).
		Select("id, name, display_name").
		Where("id IN ?", ids).
		Find(&items).Error; err != nil {
		return
	}
	names := map[string]string{}
	for _, a := range items {
		label := strings.TrimSpace(a.DisplayName)
		if label == "" {
			label = strings.TrimSpace(a.Name)
		}
		if label == "" {
			label = a.Id
		}
		names[a.Id] = label
	}
	for _, row := range rows {
		if row == nil {
			continue
		}
		id := row.AppId
		if id == "" {
			id = row.Key
		}
		if n := names[id]; n != "" {
			row.Name = n
		} else if row.Name == "" {
			row.Name = id
		}
	}
}

func (i *ServiceImpl) hydrateServices(ctx context.Context, rows []*deploystats.NamedRow) {
	ids := uniqueKeys(len(rows), func(idx int) string {
		if rows[idx] == nil {
			return ""
		}
		if rows[idx].ServiceId != "" {
			return rows[idx].ServiceId
		}
		return rows[idx].Key
	})
	if len(ids) == 0 {
		return
	}
	type svcName struct {
		Id          string
		Name        string
		DisplayName string
	}
	var items []svcName
	if err := datasource.DBFromCtx(ctx).Table((&application.AppService{}).TableName()).
		Select("id, name, display_name").
		Where("id IN ?", ids).
		Find(&items).Error; err != nil {
		return
	}
	names := map[string]string{}
	for _, a := range items {
		label := strings.TrimSpace(a.DisplayName)
		if label == "" {
			label = strings.TrimSpace(a.Name)
		}
		if label == "" {
			label = a.Id
		}
		names[a.Id] = label
	}
	for _, row := range rows {
		if row == nil {
			continue
		}
		id := row.ServiceId
		if id == "" {
			id = row.Key
		}
		if n := names[id]; n != "" {
			row.Name = n
		} else if row.Name == "" {
			row.Name = id
		}
	}
}

func uniqueKeys(n int, at func(int) string) []string {
	seen := map[string]struct{}{}
	out := make([]string, 0, n)
	for i := 0; i < n; i++ {
		k := strings.TrimSpace(at(i))
		if k == "" {
			continue
		}
		if _, ok := seen[k]; ok {
			continue
		}
		seen[k] = struct{}{}
		out = append(out, k)
	}
	return out
}
