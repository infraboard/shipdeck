package policy

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/infraboard/mcube/v2/ioc/config/datasource"
)

// OPAClient 调用本地/外部 OPA 服务的 Rego 决策入口。
// 策略执行不在 ShipDeck 进程内；OPA 作为独立组件提供数据面决策。
type OPAClient struct {
	BaseURL string
	HTTP    *http.Client
}

// NewOPAClientFromEnv 从 SHIPDECK_OPA_URL 构造客户端。未配置时返回 nil，由调用方保留 expr fallback。
func NewOPAClientFromEnv() *OPAClient {
	base := strings.TrimRight(strings.TrimSpace(os.Getenv("SHIPDECK_OPA_URL")), "/")
	if base == "" {
		return nil
	}
	return &OPAClient{BaseURL: base, HTTP: &http.Client{Timeout: 2 * time.Second}}
}

type opaResultPayload struct {
	Effect  string `json:"effect"`
	RuleID  string `json:"rule_id"`
	Message string `json:"message"`
}

// Evaluate 向 OPA POST /v1/data/shipdeck/gate/decision，返回统一 PolicyDecision。
func (c *OPAClient) Evaluate(ctx context.Context, action string, input map[string]any) (*PolicyDecision, error) {
	if c == nil || c.BaseURL == "" {
		return nil, fmt.Errorf("opa client is not configured")
	}
	full := map[string]any{}
	for k, v := range input {
		full[k] = v
	}
	full["action"] = action
	body, err := json.Marshal(map[string]any{"input": full})
	if err != nil {
		return nil, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.BaseURL+"/v1/data/shipdeck/gate/decision", bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	client := c.HTTP
	if client == nil {
		client = &http.Client{Timeout: 2 * time.Second}
	}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("opa http %d: %s", resp.StatusCode, truncateOPAError(string(raw)))
	}
	var out struct {
		Result *opaResultPayload `json:"result"`
	}
	if err := json.Unmarshal(raw, &out); err != nil {
		return nil, fmt.Errorf("decode opa result: %w", err)
	}
	if out.Result == nil {
		return nil, fmt.Errorf("opa returned no decision")
	}
	effect := POLICY_EFFECT(strings.ToLower(strings.TrimSpace(out.Result.Effect)))
	switch effect {
	case POLICY_EFFECT_ALLOW, POLICY_EFFECT_WARN, POLICY_EFFECT_DENY, POLICY_EFFECT_NEEDS_APPROVAL:
	default:
		return nil, fmt.Errorf("invalid opa effect %q", out.Result.Effect)
	}
	return &PolicyDecision{
		Id:            uuid.NewString(),
		Engine:        "opa",
		BundleId:      "opa",
		BundleVersion: "local",
		Action:        action,
		InputDigest:   DecisionInputDigest(action, input),
		Result:        effect,
		RuleId:        strings.TrimSpace(out.Result.RuleID),
		Message:       strings.TrimSpace(out.Result.Message),
		EvaluatedAt:   time.Now(),
	}, nil
}

func truncateOPAError(s string) string {
	s = strings.TrimSpace(s)
	if len(s) > 500 {
		return s[:500]
	}
	return s
}

// DecisionInputDigest 与策略决策日志的输入摘要口径一致（action + input）。
func DecisionInputDigest(action string, input map[string]any) string {
	b, _ := json.Marshal(map[string]any{"action": strings.TrimSpace(action), "input": input})
	return digestBytes(b)
}

// RecordPolicyDecision 追加一条 OPA monitor 决策到统一策略决策账本。
func RecordPolicyDecision(ctx context.Context, dec *PolicyDecision) error {
	if dec == nil {
		return fmt.Errorf("decision is required")
	}
	if dec.Id == "" {
		dec.Id = uuid.NewString()
	}
	if dec.EvaluatedAt.IsZero() {
		dec.EvaluatedAt = time.Now()
	}
	return datasource.DBFromCtx(ctx).Create(dec).Error
}
