package impl

import (
	"context"
	"testing"

	"github.com/infraboard/shipdeck/server/mdeploy/gateway"

	"github.com/glebarez/sqlite"
	"github.com/infraboard/mcube/v2/ioc/config/datasource"
	"gorm.io/gorm"
)

// a35Ctx 建**只有白名单两张表**的内存库 ✓：搬运的写入口（`writeAdmitMode` ✓）不碰 facility/APISIX ✓
// ⇒ 用例能只读地钉死"搬什么、不搬什么" ✓（这也是把写入口抽出来的原因之一 ✓）。
func a35Ctx(t *testing.T) context.Context {
	t.Helper()
	db, err := gorm.Open(sqlite.Open("file:"+t.Name()+"?mode=memory&cache=shared"), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	if err := db.AutoMigrate(&gateway.AdmitConfig{}, &gateway.AdmitRule{}); err != nil {
		t.Fatal(err)
	}
	return datasource.WithTransactionCtx(context.Background(), db)
}

// a35GrayKey 一个**能过校验**的真实形状 key ✓（校验规则：说明非空、恰好一个默认 ✓）。
func a35GrayKey() []gateway.AdmitKey {
	return []gateway.AdmitKey{{Name: "X-Gray-Uid", Description: "业务用户 id", Default: true}}
}

func a35SeedConfig(t *testing.T, ctx context.Context, cfg gateway.AdmitConfig) {
	t.Helper()
	if err := datasource.DBFromCtx(ctx).Save(&cfg).Error; err != nil {
		t.Fatal(err)
	}
}

func a35LoadConfig(t *testing.T, ctx context.Context, gatewayID string) *gateway.AdmitConfig {
	t.Helper()
	out := &gateway.AdmitConfig{}
	if err := datasource.DBFromCtx(ctx).Where("gateway_id = ?", gatewayID).First(out).Error; err != nil {
		t.Fatal(err)
	}
	return out
}

// TestCopyAdmitModeCarriesRecognition A35 的正题 ✓：网关换了实例（遗留网关 → 环境内网关 ✓）时，
// 白名单**识别方式**必须跟过去 ✓ —— 不跟过去的后果是规则建不出来 ⇒ 灰度**静默失效** ✗
//（现场：新网关 `mode=""`、会话 `block_reason="网关还没有启用白名单模式"` ✓，只能降级成"流量留在当前线上" ✓）。
func TestCopyAdmitModeCarriesRecognition(t *testing.T) {
	ctx := a35Ctx(t)
	a35SeedConfig(t, ctx, gateway.AdmitConfig{GatewayId: "gw-legacy", Mode: gateway.AdmitModeHeader, Keys: a35GrayKey()})

	svc := &GatewayServiceImpl{}
	res, err := svc.CopyAdmitMode(ctx, &gateway.CopyAdmitModeRequest{FromGatewayId: "gw-legacy", ToGatewayId: "gw-env"})
	if err != nil {
		t.Fatal(err)
	}
	if !res.Carried || res.Mode != gateway.AdmitModeHeader || res.Keys != 1 {
		t.Fatalf("应搬运 header 识别方式与 1 个标识，got %+v", res)
	}
	got := a35LoadConfig(t, ctx, "gw-env")
	if got.Mode != gateway.AdmitModeHeader || len(got.Keys) != 1 || got.Keys[0].Name != "X-Gray-Uid" {
		t.Fatalf("目标网关识别方式不对: %+v", got)
	}
}

// TestCopyAdmitModeIsIdempotent 重复搬运（会话/看门狗可能重放 ✓）不得反复改库 ✓。
func TestCopyAdmitModeIsIdempotent(t *testing.T) {
	ctx := a35Ctx(t)
	a35SeedConfig(t, ctx, gateway.AdmitConfig{GatewayId: "gw-legacy", Mode: gateway.AdmitModeHeader, Keys: a35GrayKey()})
	svc := &GatewayServiceImpl{}
	req := &gateway.CopyAdmitModeRequest{FromGatewayId: "gw-legacy", ToGatewayId: "gw-env"}
	if res, err := svc.CopyAdmitMode(ctx, req); err != nil || !res.Carried {
		t.Fatalf("首次应搬运：res=%+v err=%v", res, err)
	}
	res, err := svc.CopyAdmitMode(ctx, req)
	if err != nil {
		t.Fatal(err)
	}
	if res.Carried {
		t.Fatalf("第二次应幂等跳过，got %+v", res)
	}
	if res.Reason == "" {
		t.Fatal("幂等跳过也要给出人话原因")
	}
}

// TestCopyAdmitModeNeverOverwritesExistingMode 目标网关已启用**别的**识别方式 ⇒ 不覆盖 ✓
//（一次网关迁移**不得**顺手改掉别人的人工配置 ✗），只回原因要求人工确认 ✓。
func TestCopyAdmitModeNeverOverwritesExistingMode(t *testing.T) {
	ctx := a35Ctx(t)
	a35SeedConfig(t, ctx, gateway.AdmitConfig{GatewayId: "gw-legacy", Mode: gateway.AdmitModeHeader, Keys: a35GrayKey()})
	a35SeedConfig(t, ctx, gateway.AdmitConfig{
		GatewayId: "gw-env", Mode: gateway.AdmitModeUserCenter,
		Keys: []gateway.AdmitKey{{Name: "uid", Description: "用户中心成员 id", Default: true}},
		DirectoryUri: "https://uc.example/api",
	})

	svc := &GatewayServiceImpl{}
	res, err := svc.CopyAdmitMode(ctx, &gateway.CopyAdmitModeRequest{FromGatewayId: "gw-legacy", ToGatewayId: "gw-env"})
	if err != nil {
		t.Fatal(err)
	}
	if res.Carried {
		t.Fatalf("不得覆盖既有识别方式，got %+v", res)
	}
	got := a35LoadConfig(t, ctx, "gw-env")
	if got.Mode != gateway.AdmitModeUserCenter || got.DirectoryUri != "https://uc.example/api" {
		t.Fatalf("既有配置被改动了: %+v", got)
	}
}

// TestCopyAdmitModeNoSourceMode 来源没启用白名单 ⇒ 无可搬运 ✓（不造空配置 ✗）。
func TestCopyAdmitModeNoSourceMode(t *testing.T) {
	ctx := a35Ctx(t)
	svc := &GatewayServiceImpl{}
	res, err := svc.CopyAdmitMode(ctx, &gateway.CopyAdmitModeRequest{FromGatewayId: "gw-empty", ToGatewayId: "gw-env"})
	if err != nil {
		t.Fatal(err)
	}
	if res.Carried {
		t.Fatalf("来源没模式不应写目标，got %+v", res)
	}
	var n int64
	if err := datasource.DBFromCtx(ctx).Model(&gateway.AdmitConfig{}).
		Where("gateway_id = ?", "gw-env").Count(&n).Error; err != nil {
		t.Fatal(err)
	}
	if n != 0 {
		t.Fatalf("不得为无可搬运的搬运创建目标配置行，rows=%d", n)
	}
}
