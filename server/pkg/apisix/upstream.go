package apisix

import (
	"context"
	"fmt"
	"net/http"
)

func (c *Client) GetUpstream(ctx context.Context, id string) (*Upstream, error) {
	path, err := resourcePath("upstreams", id)
	if err != nil {
		return nil, err
	}
	raw, err := c.do(ctx, http.MethodGet, path, nil)
	if err != nil {
		return nil, err
	}
	return decodeResource[Upstream](raw)
}

func (c *Client) PutUpstream(ctx context.Context, id string, in *Upstream) (*Upstream, error) {
	if in == nil {
		return nil, fmt.Errorf("upstream is required")
	}
	path, err := resourcePath("upstreams", id)
	if err != nil {
		return nil, err
	}
	body := *in
	if body.ID == "" {
		body.ID = id
	}
	if body.Type == "" {
		body.Type = "roundrobin"
	}
	raw, err := c.do(ctx, http.MethodPut, path, body)
	if err != nil {
		return nil, err
	}
	return decodeResource[Upstream](raw)
}

func (c *Client) ListUpstreams(ctx context.Context) ([]Upstream, error) {
	return listResources[Upstream](c, ctx, "upstreams")
}

func (c *Client) DeleteUpstream(ctx context.Context, id string) error {
	path, err := resourcePath("upstreams", id)
	if err != nil {
		return err
	}
	_, err = c.do(ctx, http.MethodDelete, path, nil)
	return err
}

// SetUpstreamChecks 只写主动健康检查，不改节点与标签。
func (c *Client) SetUpstreamChecks(ctx context.Context, id string, checks *UpstreamChecks) (*Upstream, error) {
	if checks == nil || checks.Active == nil {
		return nil, fmt.Errorf("upstream checks are required")
	}
	path, err := resourcePath("upstreams", id)
	if err != nil {
		return nil, err
	}
	raw, err := c.do(ctx, http.MethodPatch, path, map[string]any{"checks": checks})
	if err != nil {
		return nil, err
	}
	return decodeResource[Upstream](raw)
}

// SetUpstreamNodes 只改权重节点，不覆盖 name/type/labels。
func (c *Client) SetUpstreamNodes(ctx context.Context, id string, nodes Nodes) (*Upstream, error) {
	if len(nodes) == 0 {
		return nil, fmt.Errorf("upstream nodes are required")
	}
	path, err := resourcePath("upstreams", id)
	if err != nil {
		return nil, err
	}
	// APISIX 的 PATCH 会合并 nodes。少写的旧地址要显式置空，否则解析失败的节点会留在上游里。
	patchNodes := map[string]any{}
	for k, v := range nodes {
		patchNodes[k] = v
	}
	if existing, getErr := c.GetUpstream(ctx, id); getErr == nil && existing != nil {
		for k := range existing.Nodes {
			if _, ok := nodes[k]; !ok {
				patchNodes[k] = nil
			}
		}
	}
	raw, err := c.do(ctx, http.MethodPatch, path, map[string]any{"nodes": patchNodes})
	if err != nil {
		return nil, err
	}
	return decodeResource[Upstream](raw)
}
