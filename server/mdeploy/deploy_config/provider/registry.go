package provider

import (
	"context"
	"fmt"
	"sync"

	deployconfig "github.com/infraboard/shipdeck/server/mdeploy/deploy_config"
)

// FetchContext 外部 Provider 拉取上下文
type FetchContext struct {
	Binding      deployconfig.ConfigProviderBinding
	Namespace    string
	DeployUnitId string
	// 运行平台凭证（可选，由调用方注入）
	APIEndpoint string
	Credential  []byte // kubeconfig 或 token
}

// FetchResult 并入 EffectiveConfig 的片段
type FetchResult struct {
	Env           map[string]string
	Files         map[string][]byte
	SecretEnvKeys []string
	Message       string
}

func (r *FetchResult) Ensure() {
	if r.Env == nil {
		r.Env = map[string]string{}
	}
	if r.Files == nil {
		r.Files = map[string][]byte{}
	}
	if r.SecretEnvKeys == nil {
		r.SecretEnvKeys = []string{}
	}
}

// Adapter 外部配置中心适配器
type Adapter interface {
	Name() deployconfig.CONFIG_PROVIDER
	Fetch(ctx context.Context, in *FetchContext) (*FetchResult, error)
}

var (
	mu       sync.RWMutex
	adapters = map[deployconfig.CONFIG_PROVIDER]Adapter{}
)

func Register(a Adapter) {
	if a == nil {
		return
	}
	mu.Lock()
	defer mu.Unlock()
	adapters[a.Name()] = a
}

func Get(name deployconfig.CONFIG_PROVIDER) (Adapter, bool) {
	mu.RLock()
	defer mu.RUnlock()
	a, ok := adapters[name]
	return a, ok
}

func List() []deployconfig.CONFIG_PROVIDER {
	mu.RLock()
	defer mu.RUnlock()
	out := make([]deployconfig.CONFIG_PROVIDER, 0, len(adapters))
	for k := range adapters {
		out = append(out, k)
	}
	return out
}

func FetchEnabled(ctx context.Context, bindings []deployconfig.ConfigProviderBinding, base *FetchContext) ([]*FetchResult, error) {
	var out []*FetchResult
	for _, b := range bindings {
		if !b.Enabled || b.Provider == "" || b.Provider == deployconfig.PROVIDER_NATIVE {
			continue
		}
		ad, ok := Get(b.Provider)
		if !ok {
			return nil, fmt.Errorf("config provider %s not registered", b.Provider)
		}
		fc := *base
		fc.Binding = b
		res, err := ad.Fetch(ctx, &fc)
		if err != nil {
			return nil, fmt.Errorf("provider %s: %w", b.Provider, err)
		}
		if res != nil {
			res.Ensure()
			out = append(out, res)
		}
	}
	return out, nil
}
