package apisix

import (
	"context"
	"net/http"
	"strconv"
)

const listPageSize = 100

func listResources[T any](c *Client, ctx context.Context, kind string) ([]T, error) {
	var all []T
	page := 1
	for {
		raw, err := c.doWithQuery(ctx, http.MethodGet, "/"+kind, map[string]string{
			"page":      strconv.Itoa(page),
			"page_size": strconv.Itoa(listPageSize),
		}, nil)
		if err != nil {
			return nil, err
		}
		items, total, err := decodeList[T](raw)
		if err != nil {
			return nil, err
		}
		all = append(all, items...)
		if total > 0 && len(all) >= total {
			break
		}
		if len(items) == 0 || len(items) < listPageSize {
			break
		}
		page++
		if page > 50 {
			break
		}
	}
	return all, nil
}
