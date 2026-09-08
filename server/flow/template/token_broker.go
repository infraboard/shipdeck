package template

// TokenBroker S1：Dispatch/Expand 前换票，平台机路径须校验约定凭据可解析。
// SecretMaterialTokenBroker：按业务 ns 解引用 reference，签发带 TTL 的材料票据（本期 Token 为材料本身，供密封下发；
// 完整「仅 ticket、Agent 再兑换」可在 Agent 接 Resolve 后切换）。

import (
	"context"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/infraboard/shipdeck/server/flow/secret"
	"github.com/infraboard/shipdeck/server/mcenter/namespace"

	"github.com/google/uuid"
)

// TokenBrokerKind 令牌类型。
type TokenBrokerKind string

const (
	TokenBrokerRegistry  TokenBrokerKind = "registry"
	TokenBrokerDevOpsAPI TokenBrokerKind = "devops_api"
)

// TokenBrokerMintRequest 控制面在 Dispatch 前换票。
type TokenBrokerMintRequest struct {
	Kind      TokenBrokerKind
	RuntimeNS string
	TaskID    string
	AgentID   string
	TTL       time.Duration
	Scopes    []string
}

// TokenBrokerMintResult 短时凭证（密封前明文仅在控制面内存）。
type TokenBrokerMintResult struct {
	Kind      TokenBrokerKind
	Token     string
	ExpiresAt time.Time
	TicketID  string `json:"ticket_id,omitempty"`
}

// TokenBroker S1 接口。
type TokenBroker interface {
	Mint(ctx context.Context, req *TokenBrokerMintRequest) (*TokenBrokerMintResult, error)
}

// NoopTokenBroker 占位：未配置时失败。
type NoopTokenBroker struct{}

func (NoopTokenBroker) Mint(context.Context, *TokenBrokerMintRequest) (*TokenBrokerMintResult, error) {
	return nil, fmt.Errorf("token broker not configured (S1 pending)")
}

// SecretMaterialTokenBroker 从约定 Secret 取材料并登记 TTL 票据。
type SecretMaterialTokenBroker struct {
	tickets sync.Map // ticketID -> brokerTicket
}

type brokerTicket struct {
	Kind      TokenBrokerKind
	RuntimeNS string
	TaskID    string
	Material  string
	ExpiresAt time.Time
}

func (b *SecretMaterialTokenBroker) Mint(ctx context.Context, req *TokenBrokerMintRequest) (*TokenBrokerMintResult, error) {
	if req == nil {
		return nil, fmt.Errorf("mint request is required")
	}
	name := secretNameForBrokerKind(req.Kind)
	if name == "" {
		return nil, fmt.Errorf("unsupported broker kind %q", req.Kind)
	}
	ns := strings.TrimSpace(req.RuntimeNS)
	if ns == "" {
		ns = namespace.DEFAULT_NS_NAME
	}
	if ns == namespace.SYSTEM_NS_CODE {
		return nil, fmt.Errorf("system namespace does not mint via business TokenBroker")
	}
	ttl := req.TTL
	if ttl <= 0 {
		ttl = defaultTokenBrokerTTL
	}

	sec, err := secret.GetService().GetSecretForResourceByName(ctx, &secret.GetSecretForResourceByNameRequest{
		Namespace:    ns,
		SecretName:   name,
		ResourceKind: secret.RESOURCE_PIPELINE,
		ResourceId:   strings.TrimSpace(req.TaskID),
		ResourceName: strings.TrimSpace(req.TaskID),
		WithValue:    true,
		ExpectedDomain: secret.DOMAIN_DELIVERY,
	})
	if err != nil {
		return nil, fmt.Errorf("resolve %s: %w", name, err)
	}
	if sec == nil || strings.TrimSpace(sec.SecretValue) == "" {
		return nil, fmt.Errorf("secret %q has empty value", name)
	}

	exp := time.Now().Add(ttl)
	tid := uuid.NewString()
	b.tickets.Store(tid, brokerTicket{
		Kind:      req.Kind,
		RuntimeNS: ns,
		TaskID:    strings.TrimSpace(req.TaskID),
		Material:  sec.SecretValue,
		ExpiresAt: exp,
	})
	return &TokenBrokerMintResult{
		Kind:      req.Kind,
		Token:     sec.SecretValue, // S1-lite：密封下发仍用材料；TicketID 供审计/后续兑换
		TicketID:  tid,
		ExpiresAt: exp,
	}, nil
}

// Redeem 兑换未过期票据（供后续 Agent Resolve；本期单测使用）。
func (b *SecretMaterialTokenBroker) Redeem(ticketID string) (string, error) {
	ticketID = strings.TrimSpace(ticketID)
	if ticketID == "" {
		return "", fmt.Errorf("ticket_id required")
	}
	raw, ok := b.tickets.Load(ticketID)
	if !ok {
		return "", fmt.Errorf("ticket not found")
	}
	tk := raw.(brokerTicket)
	if time.Now().After(tk.ExpiresAt) {
		b.tickets.Delete(ticketID)
		return "", fmt.Errorf("ticket expired")
	}
	return tk.Material, nil
}

func secretNameForBrokerKind(kind TokenBrokerKind) string {
	switch kind {
	case TokenBrokerRegistry:
		return secret.PlatformCISecretRegistry
	case TokenBrokerDevOpsAPI:
		return secret.PlatformCISecretDevOpsAPIToken
	default:
		return ""
	}
}

// DefaultTokenBroker 进程默认：材料换票实现。
var DefaultTokenBroker TokenBroker = &SecretMaterialTokenBroker{}
