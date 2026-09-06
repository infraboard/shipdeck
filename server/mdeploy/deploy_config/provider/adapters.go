package provider

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	deployconfig "github.com/infraboard/shipdeck/server/mdeploy/deploy_config"

	"resty.dev/v3"
)

func init() {
	Register(&HTTPJSONAdapter{provider: deployconfig.PROVIDER_APOLLO})
	Register(&HTTPJSONAdapter{provider: deployconfig.PROVIDER_NACOS})
	Register(&VaultKVAdapter{})
	Register(&K8sConfigMapAdapter{})
	Register(&K8sSecretAdapter{})
}

// HTTPJSONAdapter 通用 HTTP JSON → env 映射（Apollo/Nacos 轻量对接）
// Options:
//   - endpoint: 必填，如 http://apollo/configs/...
//   - headers: 可选 JSON map
//   - prefix: 可选，写入 env 时加前缀
type HTTPJSONAdapter struct {
	provider deployconfig.CONFIG_PROVIDER
}

func (a *HTTPJSONAdapter) Name() deployconfig.CONFIG_PROVIDER { return a.provider }

func (a *HTTPJSONAdapter) Fetch(ctx context.Context, in *FetchContext) (*FetchResult, error) {
	endpoint := strings.TrimSpace(in.Binding.Options["endpoint"])
	if endpoint == "" {
		return &FetchResult{Message: "skipped: endpoint empty"}, nil
	}
	cli := resty.New()
	defer cli.Close()
	req := cli.R().SetContext(ctx)
	if h := strings.TrimSpace(in.Binding.Options["headers"]); h != "" {
		var headers map[string]string
		if err := json.Unmarshal([]byte(h), &headers); err == nil {
			for k, v := range headers {
				req.SetHeader(k, v)
			}
		}
	}
	resp, err := req.Get(endpoint)
	if err != nil {
		return nil, err
	}
	if resp.IsError() {
		return nil, fmt.Errorf("http %d: %s", resp.StatusCode(), resp.String())
	}
	var raw map[string]any
	if err := json.Unmarshal(resp.Bytes(), &raw); err != nil {
		return nil, fmt.Errorf("parse json: %w", err)
	}
	// Apollo openapi 常见 configurations；Nacos 可能是直接 kv 或 content
	kv := flattenJSONConfig(raw)
	prefix := strings.TrimSpace(in.Binding.Options["prefix"])
	out := &FetchResult{Env: map[string]string{}}
	for k, v := range kv {
		if prefix != "" {
			k = prefix + k
		}
		out.Env[k] = v
	}
	return out, nil
}

func flattenJSONConfig(raw map[string]any) map[string]string {
	out := map[string]string{}
	if c, ok := raw["configurations"].(map[string]any); ok {
		for k, v := range c {
			out[k] = fmt.Sprint(v)
		}
		return out
	}
	if c, ok := raw["content"].(string); ok && c != "" {
		var nested map[string]any
		if json.Unmarshal([]byte(c), &nested) == nil {
			for k, v := range nested {
				out[k] = fmt.Sprint(v)
			}
			return out
		}
		out["content"] = c
		return out
	}
	for k, v := range raw {
		switch t := v.(type) {
		case map[string]any, []any:
			b, _ := json.Marshal(t)
			out[k] = string(b)
		default:
			out[k] = fmt.Sprint(v)
		}
	}
	return out
}

// VaultKVAdapter 读取 Vault KV（HTTP）
// Options: endpoint, token(or use Credential), path, mount
type VaultKVAdapter struct{}

func (a *VaultKVAdapter) Name() deployconfig.CONFIG_PROVIDER { return deployconfig.PROVIDER_VAULT }

func (a *VaultKVAdapter) Fetch(ctx context.Context, in *FetchContext) (*FetchResult, error) {
	endpoint := strings.TrimSpace(in.Binding.Options["endpoint"])
	path := strings.TrimSpace(in.Binding.Options["path"])
	if endpoint == "" || path == "" {
		return &FetchResult{Message: "skipped: endpoint/path empty"}, nil
	}
	token := strings.TrimSpace(in.Binding.Options["token"])
	if token == "" && len(in.Credential) > 0 {
		token = strings.TrimSpace(string(in.Credential))
	}
	if token == "" {
		return nil, fmt.Errorf("vault token required")
	}
	url := strings.TrimRight(endpoint, "/") + "/v1/" + strings.TrimLeft(path, "/")
	cli := resty.New()
	defer cli.Close()
	resp, err := cli.R().
		SetContext(ctx).
		SetHeader("X-Vault-Token", token).
		Get(url)
	if err != nil {
		return nil, err
	}
	if resp.IsError() {
		return nil, fmt.Errorf("vault http %d: %s", resp.StatusCode(), resp.String())
	}
	var body struct {
		Data struct {
			Data map[string]any `json:"data"`
		} `json:"data"`
	}
	if err := json.Unmarshal(resp.Bytes(), &body); err != nil {
		return nil, err
	}
	kv := body.Data.Data
	if kv == nil {
		// KV v1
		var v1 struct {
			Data map[string]any `json:"data"`
		}
		_ = json.Unmarshal(resp.Bytes(), &v1)
		kv = v1.Data
	}
	out := &FetchResult{Env: map[string]string{}, SecretEnvKeys: []string{}}
	for k, v := range kv {
		out.Env[k] = fmt.Sprint(v)
		out.SecretEnvKeys = append(out.SecretEnvKeys, k)
	}
	return out, nil
}
