package provider

import (
	"context"
	"strings"

	deployconfig "github.com/infraboard/shipdeck/server/mdeploy/deploy_config"
	"github.com/infraboard/shipdeck/server/pkg/kube"
)

// K8sConfigMapAdapter Options: namespace, name, keys(comma), as_file(bool), mount_path
type K8sConfigMapAdapter struct{}

func (a *K8sConfigMapAdapter) Name() deployconfig.CONFIG_PROVIDER {
	return deployconfig.PROVIDER_K8S_CONFIGMAP
}

func (a *K8sConfigMapAdapter) Fetch(ctx context.Context, in *FetchContext) (*FetchResult, error) {
	return fetchK8sMap(ctx, in, false)
}

// K8sSecretAdapter 同 ConfigMap，数据标为 secret
type K8sSecretAdapter struct{}

func (a *K8sSecretAdapter) Name() deployconfig.CONFIG_PROVIDER {
	return deployconfig.PROVIDER_K8S_SECRET
}

func (a *K8sSecretAdapter) Fetch(ctx context.Context, in *FetchContext) (*FetchResult, error) {
	return fetchK8sMap(ctx, in, true)
}

func fetchK8sMap(ctx context.Context, in *FetchContext, isSecret bool) (*FetchResult, error) {
	name := strings.TrimSpace(in.Binding.Options["name"])
	if name == "" {
		return &FetchResult{Message: "skipped: name empty"}, nil
	}
	ns := strings.TrimSpace(in.Binding.Options["namespace"])
	if ns == "" {
		ns = "default"
	}
	cli, err := kube.NewClientFromCredential(in.APIEndpoint, in.Credential)
	if err != nil {
		return nil, err
	}
	defer cli.Close()
	data, err := cli.GetConfigMapOrSecretData(ctx, ns, name, isSecret)
	if err != nil {
		return nil, err
	}
	include := parseCSV(in.Binding.Options["keys"])
	asFile := strings.EqualFold(in.Binding.Options["as_file"], "true")
	mount := strings.TrimSpace(in.Binding.Options["mount_path"])
	out := &FetchResult{Env: map[string]string{}, Files: map[string][]byte{}, SecretEnvKeys: []string{}}
	for k, v := range data {
		if len(include) > 0 && !include[k] {
			continue
		}
		if asFile {
			path := mount
			if path == "" {
				path = "/etc/config/" + k
			} else if strings.HasSuffix(path, "/") {
				path = path + k
			}
			out.Files[path] = v
			continue
		}
		out.Env[k] = string(v)
		if isSecret {
			out.SecretEnvKeys = append(out.SecretEnvKeys, k)
		}
	}
	return out, nil
}

func parseCSV(s string) map[string]bool {
	s = strings.TrimSpace(s)
	if s == "" {
		return nil
	}
	out := map[string]bool{}
	for _, p := range strings.Split(s, ",") {
		p = strings.TrimSpace(p)
		if p != "" {
			out[p] = true
		}
	}
	return out
}
