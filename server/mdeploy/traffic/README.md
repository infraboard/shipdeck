# 流量控制（traffic）

切流 / 调权 / 白名单：**账本 + APISIX 执行面**已落地。`provider=apisix` 走环境网关设施的 Admin API；无网关且无本地 fallback 时动作失败（不会静默当账本）。

- 方案：[DESIGN.md](./DESIGN.md)
- 网关登记与路由总览：[../gateway/DESIGN.md](../gateway/DESIGN.md)
- REST 客户端：[server/pkg/apisix](../../pkg/apisix/README.md)

## 执行面

| provider | 行为 |
|----------|------|
| `apisix` | `APISIXAdapter`：Ensure Route/Upstream 后 PATCH nodes / gray vars |
| `lb` / `mesh` | 有 `webhook_url`（或历史 `backend_ref=https://...`）才 Webhook |
| `ingress` | 第一期仅账本 |
| `manual` | 永不执行 |

生产 Admin 地址来自 `kind=gateway` 设施；yaml `mdeploy_traffic.apisix.base_url` 仅本地/CI fallback。

切流顺序：**Admin API 成功后再改 `is_active` 并写 TrafficOp**（`executed=true` 表示真正打到执行面）。失败不改账本。

`weight_percent` 允许 `0..100`（0% 回滚）；发布会话未传 weight 时自动 +10%。

## API

- `GET /traffic/catalog` — provider / 灰度 Header
- `GET /traffic/observe?service_id=&environment_id=&lane_id=` — 网关当前槽位权重（含 `gateway_facility_ref`）
- `POST /traffic/switch` — 直调切流（Debug）；生产走 ReleaseSession `switch_traffic`
- `POST /traffic/promote` — 直调调权（含 0%）
- `POST /traffic/whitelist` — 直调白名单

## 本地联调

```bash
./server/scripts/apisix-dev-up.sh
./server/scripts/apisix-gateway-smoke.sh   # 登记 local-apisix-e2e
./server/scripts/apisix-traffic-smoke.sh   # 蓝绿切流 + Observe + 网关路由
# 或：make smoke-apisix-gateway && make smoke-apisix-traffic
# 或：make test-traffic-integration
```
