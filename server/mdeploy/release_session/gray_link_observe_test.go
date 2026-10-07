package releasesession

import (
	"encoding/json"
	"testing"
)

// 用**真实网关下发的路由**做验证（就是那次 502 排查里抓到的两条）：
//   - demo-shop-api-prod-serving：有 uri、**没有** admit 插件、不是灰度路由
//   - demo-shop-web-prod--gray：vars 里按 http_x_release_tag 匹配 rs-…
//
// 观测层必须如实反映这两点 —— 否则自检会误判成"链路是通的"。
func TestObservedRoutesOnRealGatewayPayload(t *testing.T) {
	payload := []string{
		`{"value":{"id":"demo-shop-api-prod-serving","uri":"/version","upstream_id":"demo-shop-api-prod-serving"}}`,
		`{"value":{"id":"demo-shop-web-prod","uri":"/*","hosts":["demo-shop-web-prod.local"],
		   "upstream_id":"demo-shop-web-prod",
		   "plugins":{"shipdeck-admit":{"ack_uri":"http://x/admit/ack","gateway_id":"aaf32467"}}}}`,
		`{"value":{"id":"demo-shop-web-prod--gray","uri":"/*","upstream_id":"demo-shop-web-prod--gray",
		   "vars":[["http_x_release_tag","==","rs-e8c4a7a1-1791119488"]],"priority":10}}`,
	}
	raws := make([]json.RawMessage, 0, len(payload))
	for _, p := range payload {
		raws = append(raws, json.RawMessage(p))
	}
	routes, err := ObservedRoutes(raws)
	if err != nil {
		t.Fatalf("解析失败: %v", err)
	}
	if len(routes) != 3 {
		t.Fatalf("应解析出 3 条路由，got %d", len(routes))
	}

	byId := map[string]GrayRoute{}
	for _, r := range routes {
		byId[r.Id] = r
	}

	api := byId["demo-shop-api-prod-serving"]
	if api.HasAdmit {
		t.Error("api 的 serving 路由没有 admit 插件，观测层不得报成有（否则自检会漏掉 I1）")
	}
	if api.IsGray {
		t.Error("serving 路由不是灰度路由")
	}
	if api.Service != "demo-shop-api-prod" {
		t.Errorf("服务归属应为 demo-shop-api-prod，got %q", api.Service)
	}

	web := byId["demo-shop-web-prod"]
	if !web.HasAdmit {
		t.Error("web 的入口路由挂了 admit 插件，观测层必须报出来")
	}
	if web.IsGray {
		t.Error("有插件不代表是灰度路由")
	}

	gray := byId["demo-shop-web-prod--gray"]
	if !gray.IsGray {
		t.Error("vars 里按 release tag 匹配的路由必须识别为灰度路由")
	}
	if gray.MatchTag != "rs-e8c4a7a1-1791119488" {
		t.Errorf("灰度匹配标记解析错误: %q", gray.MatchTag)
	}
	if gray.Service != "demo-shop-web-prod" {
		t.Errorf("灰度路由的服务归属应为 demo-shop-web-prod，got %q", gray.Service)
	}
}

// 观测层喂给自检后，必须得出"该服务灰度不可测"（I1/I2）—— 端到端串起来验收。
func TestObservedRoutesFeedGrayLinkCheck(t *testing.T) {
	raws := []json.RawMessage{
		json.RawMessage(`{"value":{"id":"demo-shop-api-prod-serving","uri":"/version"}}`),
	}
	routes, err := ObservedRoutes(raws)
	if err != nil {
		t.Fatalf("解析失败: %v", err)
	}
	findings := EvaluateGrayLink(GrayLinkInput{
		ReleaseTag:      "rs-5315652c-1791119488",
		SessionTags:     []string{"rs-5315652c-1791119488"},
		Services:        []string{"demo-shop-api-prod"},
		Routes:          routes,
		WhitelistShared: true,
	})
	var missAdmit, missGray bool
	for _, f := range findings {
		if f.Issue == GRAY_ISSUE_ROUTE_WITHOUT_ADMIT {
			missAdmit = true
		}
		if f.Issue == GRAY_ISSUE_MISSING_GRAY_ROUTE {
			missGray = true
		}
	}
	if !missAdmit || !missGray {
		t.Fatalf("观测→自检链路必须报出「缺插件」与「缺灰度路由」，got %+v", findings)
	}
	if GrayLinkReady(findings) {
		t.Fatal("该观测下必须判定灰度不可测")
	}
}
