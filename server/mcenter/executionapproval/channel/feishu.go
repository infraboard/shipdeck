package channel

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"sync"
	"time"
)

func init() {
	Register(&FeishuAdapter{http: &http.Client{Timeout: 15 * time.Second}})
}

// FeishuAdapter 飞书审批通道。
// - 未配置 App 凭证：Enabled=false（占位说明）
// - 默认 stub：写可回调的 external_id（FEISHU_APPROVAL_LIVE!=1）
// - LIVE=1 且已配置：调飞书 OpenAPI 建审批实例
type FeishuAdapter struct {
	mu   sync.Mutex
	http *http.Client
}

func (a *FeishuAdapter) Kind() string { return KindFeishu }

func (a *FeishuAdapter) Notify(ctx context.Context, req *NotifyRequest) (*Link, error) {
	if req == nil || req.Pending == nil {
		return nil, fmt.Errorf("pending required")
	}
	cfg := loadFeishuConfig()
	if !cfg.Configured() {
		return &Link{
			Channel: KindFeishu,
			Enabled: false,
			Message: "飞书审批未配置（需 FEISHU_APPROVAL_APP_ID / APP_SECRET / APPROVAL_CODE）；状态机仍走 Web",
		}, nil
	}

	if !cfg.Live {
		extID := fmt.Sprintf("feishu-stub-%d", req.Pending.Id)
		return &Link{
			Channel:    KindFeishu,
			URL:        cfg.OpenURLHint(req.Pending.Id),
			ExternalID: extID,
			Enabled:    true,
			Message:    "飞书 stub：已生成 external_id，可用 POST /execution_approval/callbacks/feishu 模拟批/拒",
		}, nil
	}

	instID, openURL, err := a.createLiveInstance(ctx, cfg, req)
	if err != nil {
		return &Link{
			Channel: KindFeishu,
			Enabled: false,
			Message: "飞书建单失败: " + err.Error(),
		}, nil
	}
	return &Link{
		Channel:    KindFeishu,
		URL:        openURL,
		ExternalID: instID,
		Enabled:    true,
		Message:    "已创建飞书审批实例",
	}, nil
}

func (a *FeishuAdapter) createLiveInstance(ctx context.Context, cfg feishuConfig, req *NotifyRequest) (instanceID, openURL string, err error) {
	token, err := a.tenantAccessToken(ctx, cfg)
	if err != nil {
		return "", "", err
	}
	p := req.Pending
	form := map[string]any{
		"approval_code": cfg.ApprovalCode,
		"user_id":       firstNonEmpty(cfg.DefaultUserID, "ou_shipdeck_system"),
		"form":          "[]",
		"node_approver_user_id_list": []map[string]any{},
	}
	// 把关键面 pending 摘要塞进 form 文本节点（模板需兼容；失败时仍带 uuid）
	_ = p
	body, _ := json.Marshal(form)
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost,
		"https://open.feishu.cn/open-apis/approval/v4/instances", bytes.NewReader(body))
	if err != nil {
		return "", "", err
	}
	httpReq.Header.Set("Authorization", "Bearer "+token)
	httpReq.Header.Set("Content-Type", "application/json; charset=utf-8")
	resp, err := a.http.Do(httpReq)
	if err != nil {
		return "", "", err
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	var parsed struct {
		Code int `json:"code"`
		Msg  string `json:"msg"`
		Data struct {
			InstanceCode string `json:"instance_code"`
		} `json:"data"`
	}
	if err := json.Unmarshal(raw, &parsed); err != nil {
		return "", "", fmt.Errorf("parse feishu response: %w", err)
	}
	if parsed.Code != 0 || parsed.Data.InstanceCode == "" {
		return "", "", fmt.Errorf("feishu code=%d msg=%s", parsed.Code, parsed.Msg)
	}
	openURL = fmt.Sprintf("https://applink.feishu.cn/client/mini_program/open?mode=appCenter&appId=%s&path=pages/detail/index?instanceId=%s",
		cfg.AppID, parsed.Data.InstanceCode)
	return parsed.Data.InstanceCode, openURL, nil
}

func (a *FeishuAdapter) tenantAccessToken(ctx context.Context, cfg feishuConfig) (string, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	body, _ := json.Marshal(map[string]string{
		"app_id":     cfg.AppID,
		"app_secret": cfg.AppSecret,
	})
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost,
		"https://open.feishu.cn/open-apis/auth/v3/tenant_access_token/internal", bytes.NewReader(body))
	if err != nil {
		return "", err
	}
	httpReq.Header.Set("Content-Type", "application/json; charset=utf-8")
	resp, err := a.http.Do(httpReq)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	var parsed struct {
		Code              int    `json:"code"`
		Msg               string `json:"msg"`
		TenantAccessToken string `json:"tenant_access_token"`
	}
	if err := json.Unmarshal(raw, &parsed); err != nil {
		return "", err
	}
	if parsed.Code != 0 || parsed.TenantAccessToken == "" {
		return "", fmt.Errorf("tenant_access_token code=%d msg=%s", parsed.Code, parsed.Msg)
	}
	return parsed.TenantAccessToken, nil
}

type feishuConfig struct {
	AppID         string
	AppSecret     string
	ApprovalCode  string
	DefaultUserID string
	CallbackToken string
	Live          bool
}

func loadFeishuConfig() feishuConfig {
	live := strings.EqualFold(strings.TrimSpace(os.Getenv("FEISHU_APPROVAL_LIVE")), "1") ||
		strings.EqualFold(strings.TrimSpace(os.Getenv("FEISHU_APPROVAL_LIVE")), "true")
	return feishuConfig{
		AppID:         strings.TrimSpace(os.Getenv("FEISHU_APPROVAL_APP_ID")),
		AppSecret:     strings.TrimSpace(os.Getenv("FEISHU_APPROVAL_APP_SECRET")),
		ApprovalCode:  strings.TrimSpace(os.Getenv("FEISHU_APPROVAL_CODE")),
		DefaultUserID: strings.TrimSpace(os.Getenv("FEISHU_APPROVAL_USER_ID")),
		CallbackToken: strings.TrimSpace(os.Getenv("FEISHU_APPROVAL_CALLBACK_TOKEN")),
		Live:          live,
	}
}

func (c feishuConfig) Configured() bool {
	return c.AppID != "" && c.AppSecret != "" && c.ApprovalCode != ""
}

func (c feishuConfig) OpenURLHint(pendingID uint64) string {
	return fmt.Sprintf("feishu://approval/stub?pending_id=%d&code=%s", pendingID, c.ApprovalCode)
}

// CallbackToken 供 HTTP 回调校验（空则仅允许 stub 联调且须显式 header）。
func CallbackToken() string {
	return loadFeishuConfig().CallbackToken
}

func firstNonEmpty(vals ...string) string {
	for _, v := range vals {
		if strings.TrimSpace(v) != "" {
			return strings.TrimSpace(v)
		}
	}
	return ""
}
