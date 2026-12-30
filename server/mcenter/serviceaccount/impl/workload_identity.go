package impl

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/infraboard/shipdeck/server/mcenter/authz"
	"github.com/infraboard/shipdeck/server/mcenter/serviceaccount"

	"github.com/infraboard/mcube/v2/exception"
)

type workloadBinding struct {
	Namespace        string `json:"namespace"`
	ServiceAccountId uint64 `json:"service_account_id"`
}

// ExchangeWorkloadToken 验证 Kubernetes OIDC JWT（经 Vault JWT auth），
// 对照显式 workload binding（环境变量 SHIPDECK_OIDC_WORKLOAD_BINDINGS JSON）后
// 签发短时 ShipDeck Runtime Token。不会把长期 API Key 注入 Job。
func (i *ServiceAccountServiceImpl) ExchangeWorkloadToken(ctx context.Context, in *serviceaccount.ExchangeWorkloadTokenRequest) (*serviceaccount.APIKeyCreated, error) {
	if in == nil {
		return nil, exception.NewBadRequest("request is required")
	}
	in.Normalize()
	if in.Namespace == "" || in.ServiceAccountId == 0 || in.JWT == "" {
		return nil, exception.NewBadRequest("namespace, service_account_id and jwt are required")
	}
	sa, err := i.loadSA(ctx, in.ServiceAccountId, in.Namespace)
	if err != nil {
		return nil, err
	}
	if sa.Locked || !sa.EnabledApi {
		return nil, exception.NewBadRequest("Service Account 已禁用，无法签发 Runtime Token")
	}
	subject, err := verifyWorkloadOIDC(ctx, in.JWT)
	if err != nil {
		return nil, exception.NewUnauthorized("workload identity verification failed: %s", err.Error())
	}
	ns, saID := lookupWorkloadBinding(subject)
	if ns != in.Namespace || saID != in.ServiceAccountId {
		return nil, exception.NewPermissionDeny("OIDC subject is not bound to this service account")
	}
	if err := authz.ValidateScopesSubset(ctx, sa.Id, sa.UserName, in.Namespace, in.Scopes); err != nil {
		return nil, err
	}
	return i.IssueRuntimeToken(ctx, &serviceaccount.IssueRuntimeTokenRequest{
		ServiceAccountId: in.ServiceAccountId, Namespace: in.Namespace, Scopes: in.Scopes, TTLSecond: in.TTLSecond,
	})
}

func lookupWorkloadBinding(subject string) (namespace string, saID uint64) {
	raw := strings.TrimSpace(os.Getenv("SHIPDECK_OIDC_WORKLOAD_BINDINGS"))
	if raw == "" {
		return "", 0
	}
	var bindings map[string]workloadBinding
	if err := json.Unmarshal([]byte(raw), &bindings); err != nil {
		return "", 0
	}
	b, ok := bindings[strings.TrimSpace(subject)]
	if !ok {
		return "", 0
	}
	return strings.TrimSpace(b.Namespace), b.ServiceAccountId
}

func verifyWorkloadOIDC(ctx context.Context, jwt string) (string, error) {
	addr := strings.TrimRight(strings.TrimSpace(os.Getenv("SHIPDECK_OIDC_VAULT_ADDR")), "/")
	if addr == "" {
		addr = "http://127.0.0.1:8200"
	}
	role := strings.TrimSpace(os.Getenv("SHIPDECK_OIDC_VAULT_ROLE"))
	if role == "" {
		role = "shipdeck-agent"
	}
	body, _ := json.Marshal(map[string]string{"role": role, "jwt": jwt})
	client := &http.Client{Timeout: 10 * time.Second}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, addr+"/v1/auth/jwt/login", bytes.NewReader(body))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return "", fmt.Errorf("vault jwt login http %d: %s", resp.StatusCode, strings.TrimSpace(string(raw)))
	}
	var out struct {
		Auth struct {
			ClientToken string `json:"client_token"`
		} `json:"auth"`
	}
	if err := json.Unmarshal(raw, &out); err != nil {
		return "", err
	}
	if out.Auth.ClientToken != "" {
		revokeVaultToken(client, addr, out.Auth.ClientToken)
	}
	parts := strings.Split(jwt, ".")
	if len(parts) != 3 {
		return "", fmt.Errorf("invalid compact jwt")
	}
	payload, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return "", err
	}
	var claims map[string]any
	if err := json.Unmarshal(payload, &claims); err != nil {
		return "", err
	}
	sub, _ := claims["sub"].(string)
	if strings.TrimSpace(sub) == "" {
		return "", fmt.Errorf("jwt has no sub claim")
	}
	return sub, nil
}

func revokeVaultToken(client *http.Client, addr, token string) {
	req, err := http.NewRequest(http.MethodPost, addr+"/v1/auth/token/revoke-self", nil)
	if err != nil {
		return
	}
	req.Header.Set("X-Vault-Token", token)
	resp, err := client.Do(req)
	if err == nil {
		_ = resp.Body.Close()
	}
}
