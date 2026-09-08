package connect

import (
	"fmt"
	"strings"
	"sync"

	"github.com/infraboard/shipdeck/server/flow/task"
	"github.com/infraboard/shipdeck/server/mcenter/token/encryption"
)

var (
	encPrivMu   sync.Mutex
	encPrivKey  any
	encPrivPath string
)

// loadEncPrivateKey 从 PEM 文件加载 RSA/EC 私钥（缓存）。
func (c *Client) loadEncPrivateKey() (any, error) {
	path := strings.TrimSpace(c.EncPrivateKeyFile)
	if path == "" {
		return nil, fmt.Errorf("enc_private_key_file 未配置")
	}
	encPrivMu.Lock()
	defer encPrivMu.Unlock()
	if encPrivKey != nil && encPrivPath == path {
		return encPrivKey, nil
	}
	priv, err := encryption.LoadPrivateKeyFile(path)
	if err != nil {
		return nil, fmt.Errorf("加载加密私钥失败: %w", err)
	}
	encPrivKey = priv
	encPrivPath = path
	return priv, nil
}

// unsealTaskInputParams 解密 InputParamsSealed 写回 InputParams。
func (c *Client) unsealTaskInputParams(t *task.Task) error {
	if t == nil || len(t.InputParamsSealed) == 0 {
		return nil
	}
	priv, err := c.loadEncPrivateKey()
	if err != nil {
		return err
	}
	wantKid := strings.TrimSpace(c.EncKid)
	if t.InputParams == nil {
		t.InputParams = map[string]string{}
	}
	for k, sealed := range t.InputParamsSealed {
		if sealed.JWE == "" {
			continue
		}
		if wantKid != "" && sealed.Kid != "" && sealed.Kid != wantKid {
			return fmt.Errorf("param %s kid 不匹配: got %s want %s", k, sealed.Kid, wantKid)
		}
		pt, err := encryption.UnsealString(sealed.JWE, priv)
		if err != nil {
			return fmt.Errorf("解密参数 %s 失败: %w", k, err)
		}
		t.InputParams[k] = pt
	}
	t.InputParamsSealed = nil
	return nil
}

func secretEnvDenyKeysFromTask(t *task.Task) []string {
	if t == nil {
		return nil
	}
	raw := strings.TrimSpace(t.Extras["secret_env_deny_keys"])
	if raw == "" {
		// fallback: sealed keys before clear already done; use template refs
		seen := map[string]struct{}{}
		var out []string
		for k, tmpl := range t.InputParamsTemplate {
			if strings.Contains(tmpl, "${secret:") || strings.Contains(tmpl, ".value}") || strings.Contains(tmpl, ".metadata.") {
				k = strings.TrimSpace(k)
				if k == "" {
					continue
				}
				if _, ok := seen[k]; ok {
					continue
				}
				seen[k] = struct{}{}
				out = append(out, k)
			}
		}
		return out
	}
	parts := strings.Split(raw, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p != "" {
			out = append(out, p)
		}
	}
	return out
}
