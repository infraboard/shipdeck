package apisix

import (
	"context"
	"fmt"
	"net/http"
)

func (c *Client) GetRoute(ctx context.Context, id string) (*Route, error) {
	path, err := resourcePath("routes", id)
	if err != nil {
		return nil, err
	}
	raw, err := c.do(ctx, http.MethodGet, path, nil)
	if err != nil {
		return nil, err
	}
	return decodeResource[Route](raw)
}

func (c *Client) PutRoute(ctx context.Context, id string, in *Route) (*Route, error) {
	if in == nil {
		return nil, fmt.Errorf("route is required")
	}
	path, err := resourcePath("routes", id)
	if err != nil {
		return nil, err
	}
	body := *in
	if body.ID == "" {
		body.ID = id
	}
	raw, err := c.do(ctx, http.MethodPut, path, body)
	if err != nil {
		return nil, err
	}
	return decodeResource[Route](raw)
}

func (c *Client) PatchRoute(ctx context.Context, id string, patch map[string]any) (*Route, error) {
	if len(patch) == 0 {
		return nil, fmt.Errorf("route patch is required")
	}
	path, err := resourcePath("routes", id)
	if err != nil {
		return nil, err
	}
	raw, err := c.do(ctx, http.MethodPatch, path, patch)
	if err != nil {
		return nil, err
	}
	return decodeResource[Route](raw)
}

func (c *Client) ListRoutes(ctx context.Context) ([]Route, error) {
	return listResources[Route](c, ctx, "routes")
}

func (c *Client) DeleteRoute(ctx context.Context, id string) error {
	path, err := resourcePath("routes", id)
	if err != nil {
		return err
	}
	_, err = c.do(ctx, http.MethodDelete, path, nil)
	return err
}
