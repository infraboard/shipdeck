package traffic

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	deployunit "github.com/infraboard/shipdeck/server/mdeploy/deploy_unit"
)

const webhookKindSwitch = "switch_blue_green"
const webhookKindWeights = "set_weights"
const webhookKindWhitelist = "apply_whitelist"
const webhookKindReleaseTag = "sync_release_tag_header"

// WebhookPayload 对接外部流量控制器的通用 JSON 契约。
type WebhookPayload struct {
	Kind          string                    `json:"kind" description:"类型/形态"`
	Namespace     string                    `json:"namespace" description:"所属空间 code"`
	ServiceId     string                    `json:"service_id" description:"服务 Id"`
	EnvironmentId string                    `json:"environment_id" description:"环境 Id"`
	LaneId        string                    `json:"lane_id" description:"泳道 Id"`
	Provider      string                    `json:"provider"`
	GatewayRef    string                    `json:"gateway_ref,omitempty"`
	FromSlotRole  string                    `json:"from_slot_role,omitempty"`
	ToSlotRole    string                    `json:"to_slot_role,omitempty"`
	WeightPercent int                       `json:"weight_percent,omitempty"`
	Weights       map[string]int            `json:"weights,omitempty"`
	Policy        *deployunit.TrafficPolicy `json:"policy,omitempty"`
	ReleaseTag    string                    `json:"release_tag,omitempty"`
	Slots         []SlotBackend             `json:"slots"`
}

// WebhookAdapter 通过 HTTP POST 将流量变更下发到外部控制器（LB API / 自研编排等）。
type WebhookAdapter struct{}

func (WebhookAdapter) SwitchBlueGreen(ctx context.Context, route *RouteContext, from, to deployunit.SLOT_ROLE) error {
	return postWebhook(ctx, route, WebhookPayload{
		Kind:         webhookKindSwitch,
		FromSlotRole: string(from),
		ToSlotRole:   string(to),
	})
}

func (WebhookAdapter) SetWeights(ctx context.Context, route *RouteContext, weights map[string]int) error {
	return postWebhook(ctx, route, WebhookPayload{
		Kind:    webhookKindWeights,
		Weights: weights,
	})
}

func (WebhookAdapter) ApplyWhitelist(ctx context.Context, route *RouteContext, policy *deployunit.TrafficPolicy) error {
	return postWebhook(ctx, route, WebhookPayload{
		Kind:   webhookKindWhitelist,
		Policy: policy,
	})
}

func (WebhookAdapter) SyncReleaseTagHeader(ctx context.Context, route *RouteContext, releaseTag string) error {
	return postWebhook(ctx, route, WebhookPayload{
		Kind:       webhookKindReleaseTag,
		ReleaseTag: releaseTag,
	})
}

func (WebhookAdapter) Observe(ctx context.Context, route *RouteContext) (map[string]int, error) {
	return map[string]int{}, nil
}

func (WebhookAdapter) ReleaseGray(ctx context.Context, route *RouteContext) error {
	return nil
}

func postWebhook(ctx context.Context, route *RouteContext, partial WebhookPayload) error {
	url := strings.TrimSpace(route.WebhookURL)
	if url == "" {
		return fmt.Errorf("traffic webhook url is empty")
	}
	payload := partial
	payload.Namespace = route.Namespace
	payload.ServiceId = route.ServiceId
	payload.EnvironmentId = route.EnvironmentId
	payload.LaneId = route.LaneId
	payload.Provider = string(route.Provider)
	payload.GatewayRef = route.GatewayRef
	payload.Slots = route.SlotBackends()

	body, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	timeout := time.Duration(GetConfig().TimeoutSec) * time.Second
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("User-Agent", "devops-mdeploy-traffic/1.0")

	client := &http.Client{Timeout: timeout}
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		b, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
		if len(b) == 0 {
			return fmt.Errorf("traffic webhook %s returned %d", url, resp.StatusCode)
		}
		return fmt.Errorf("traffic webhook %s returned %d: %s", url, resp.StatusCode, strings.TrimSpace(string(b)))
	}
	return nil
}
