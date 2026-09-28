# APISIX Admin API 客户端

独立 REST 封装，**不含**发布会话、泳道、DeployUnit 等业务逻辑。
`mdeploy/traffic` 的 APISIX Adapter 与 `mdeploy/gateway` 管理页已调用本包（`devops/server/pkg/apisix`）；本包只认识 Route / Upstream，不含业务。

Admin API 文档：https://apisix.apache.org/docs/apisix/admin-api/

## 分层

```text
ReleaseSession / TrafficOp     业务：何时切流、切多少
        │
traffic.Adapter                业务映射：lane → route id，slot → node
        │
apisix.Client   ← 本包         REST：PUT/PATCH/GET/DELETE
        │
APISIX Admin API :9180
```

禁止在本包引入 `deploy_unit` / `traffic`。业务字段用 `labels` 透传即可（如 `managed-by=mdeploy`）。

## 与流量轴的资源约定（给 Adapter 用，本包不执行）

一泳道一套固定 id（建议 `lane_id`）：

| mdeploy | Admin API | 方法 |
|---------|-----------|------|
| 建入口 | `PUT /routes/{id}` + `PUT /upstreams/{id}` | 一次绑定 |
| `switch_traffic` | `PATCH /upstreams/{id}` `nodes` 0/100 | `SetUpstreamNodes` |
| `promote_weight` | 同上，`slot_b=w` / `slot_a=100-w` | `SetUpstreamNodes` |
| `apply_whitelist` | `PATCH /routes/{id}` `vars` 或 `plugins` | `PatchRoute` |

`backend_ref` 填 APISIX node 地址，如 `10.0.1.12:8080`、`web1:80`。

## 客户端

- `ListRoutes` / `ListUpstreams` 分页拉取（管理页总览）

```go
cli, err := apisix.New(apisix.Config{
    BaseURL: "http://127.0.0.1:9180",
    APIKey:  "edd1c9f034335f136f87ad84b625c8f1",
})
defer cli.Close()

_, err = cli.PutUpstream(ctx, "order-api-prod-serving", &apisix.Upstream{
    Name:  "order-api-prod-serving",
    Nodes: apisix.Nodes{"web1:80": 100, "web2:80": 0},
})
_, err = cli.PutRoute(ctx, "order-api-prod-serving", &apisix.Route{
    URI:        "/*",
    UpstreamID: "order-api-prod-serving",
})
_, err = cli.SetUpstreamNodes(ctx, "order-api-prod-serving", apisix.Nodes{
    "web1:80": 80,
    "web2:80": 20,
})
```

无官方 Go SDK；不要再引入社区 SDK。本包基于工程已有的 `resty.dev/v3`。

## 测试

单元测试用内存假 Admin API，不依赖 Docker：

```bash
make test-apisix
# 或
go test ./server/pkg/apisix -count=1
```

对接真实容器（etcd 传统模式，**不要** `APISIX_STAND_ALONE`）：

```bash
make apisix-up
make test-apisix-integration

# traffic Adapter 切流/调权/白名单（需先 apisix-up）
make test-traffic-integration
make apisix-down
```

环境变量（可选）：`APISIX_ADMIN_URL`（默认 `http://127.0.0.1:9180`）、`APISIX_ADMIN_KEY`（默认 example 密钥）。
`make apisix-up` 默认 APISIX 镜像为 DaoCloud `docker.m.daocloud.io/apache/apisix:3.18.0-debian`；etcd 用本机已有的 `bitnamilegacy/etcd:3.5.11`（`--pull missing`）。覆盖：`APISIX_IMAGE` / `APISIX_ETCD_IMAGE`。

本地端口：Admin `9180`，数据面 `9080`，Prometheus 导出 `9091`（`/apisix/prometheus/metrics`）。

网关 metrics 集成测试（需 `make apisix-up`）：

```bash
make test-gateway-metrics-integration
```
