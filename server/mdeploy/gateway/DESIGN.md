# 网关管理（gateway）

> **状态：G1–G6 已实施（切流仍归 [traffic/DESIGN.md](../traffic/DESIGN.md)）**  
> **动机**：流量切流发生在泳道上，但运维还需要 **网关视角**：这一套入口上现在挂了哪些路由、哪些应用、健康与后期统计。  
> **登记面**：与 Kubernetes 相同，网关是环境 **公共设施**（`kind=gateway`）。  
> **管理面**：独立模块 `mdeploy/gateway`（产品名「网关」），不另建第二套身份表。  
> **执行面切流**：仍归 [traffic/DESIGN.md](../traffic/DESIGN.md)；本模块不点 `switch_traffic`。

---

## 0. 和 K8s 公共设施对齐

```text
Environment（prod）
  ├── Facility kind=kubernetes   运行面：工作负载落到哪套集群
  └── Facility kind=gateway      流量面：请求从哪套入口进来（通常 1 套公共 APISIX）
        ├── share_mode=shared      环境默认公共入口
        └── share_mode=namespace   登记空间独占（须显式钉 gateway_facility_ref）

DeployUnit
  ├── target.facility_ref        钉 K8s（已有）
  └── traffic_binding.gateway_facility_ref  钉网关（本方案新增）
```

| | Kubernetes 设施 | 网关设施 |
|--|----------------|----------|
| 环境内数量 | 生产常 ≥2 同 pool | **默认 1 套公共**；空间独占按需加 |
| 凭证 | kubeconfig Secret | Admin API Key Secret |
| 解析 | `PickFacility(KIND_KUBERNETES)` | `PickGateway`（仅 enabled shared 自动选） |
| 谁消费 | 部署 / 实例同步 | traffic Adapter / 网关管理页 |
| 产品入口 | 环境「公共设施」+ 部署单元投放 | 环境可登记；**资产中心「网关」列表/详情** 看路由总览 |

**禁止**：再搞一张 `mdeploy_gateways` 存地址和密钥（和 Facility 双头）。  
**禁止**：用全局 `application.yml` 里的一个 APISIX URL 当生产默认（本地调试可作 fallback）。

---

## 1. 产品原则

1. **一套环境一套公共网关就够**（默认）。创建环境或启用流量时引导登记，不强制（与 K8s「建议双活」同级：提示不阻断无网关的直发）。
2. **公共 / 独占是一等概念**，不是靠应用自己偷偷装一套 APISIX 却不登记。
3. **切流仍在发布会话**；网关页是 **只读总览 + 登记/探测**，不替代会话里的切流按钮（避免两个地方改权重）。
4. **整体路由以网关为准**：详情「路由」Tab 调 Admin API 列出 Route/Upstream，再 **左连** mdeploy 泳道（label `mdeploy.lane-id`）。未纳管路由也展示（只读），方便发现手工配置。
5. **统计接 APISIX Prometheus / 外部 Prometheus**：详情「指标」Tab 展示 QPS、4xx/5xx、按 route Top。

---

## 2. 登记：Facility `kind=gateway`

### 2.1 Catalog

设施类型增加（**推荐组**，计入建设完整度）：

| value | 展示 | 说明 |
|-------|------|------|
| `gateway` | 流量网关 | 环境南北向入口；实现默认 APISIX |

`provider` 字段填引擎：`apisix`（第一期只支持这一个）。其它引擎（nginx、云 ALB）二期再开，仍是同一 `kind=gateway`。

### 2.2 接入字段怎么填（APISIX）

| Facility 字段 | 含义 |
|---------------|------|
| `address` | Admin API，如 `http://apisix.prod.internal:9180` |
| `protocol` / `host` / `port` | 可与 address 重复；port 默认 9180 |
| `console_url` | Dashboard（可选） |
| `healthcheck_url` | 探测用，缺省则 GET `{address}/apisix/admin/routes` |
| `auth_type` | `token` |
| `credential_secret_id` | Secret，明文为 Admin `X-API-KEY` |
| `version` | APISIX 版本（手填或探测回写；成功探测时优先用响应头） |

补充（已升为 Facility 一等字段；其它 kind 可空）：

```go
ShareMode string // shared | namespace，默认 shared（历史 dedicated 归一为 namespace）
// Facility.Namespace：空间独占时表示绑定的工作空间；公共网关亦记录登记空间，但不限制谁可用
DataplaneURL string
MetricsURL   string
```

`engine` 仍用 `provider=apisix`；探测状态写 labels（`gateway.last_probe_*`），不回退用 labels 存 share_mode。

### 2.3 公共 vs 空间独占

| share_mode | 谁能绑 | Pick 规则 |
|------------|--------|-----------|
| `shared` | 该环境内可见的部署单元 | 单元未填 `gateway_facility_ref` 时：环境内 **恰好 1 套** enabled shared → 用之；0 套 → 切流失败并提示去登记；**≥2 套** → 必须显式指定 |
| `namespace` | 仅 `Facility.Namespace`（登记时的工作空间） | 必须显式 `gateway_facility_ref`；默认 Pick **不会**落到空间独占网关 |

不做「多空间白名单共享一套」：多空间共用走环境公共网关（或环境可见性）；要隔离就登记空间独占。

同一环境可以：多数泳道走公共网关，个别泳道钉空间独占网关。

**业务自建 APISIX 但不登记**：网关列表看不到，traffic 也无法切流——这是有意的，和「K8s 必须登记设施才能部署」一致。

### 2.4 CRUD 走哪

身份仍是 `POST /facility`。产品上 **网关新建页** 可以封装调用 Facility API（kind 写死 gateway），避免用户在「公共设施」里翻类型。  
删除：有 DeployUnit **显式**引用 `gateway_facility_ref`，或当前网关是环境内唯一 enabled shared、存在 **隐式**依赖单元时拒绝（请先停用 `enabled=false` 或改绑）。

---

## 3. 管理服务：`mdeploy/gateway`

独立包、独立 REST 前缀 `/gateway`，产品入口独立列表（Hero 列表页），不是设施列表的筛选项。

### 3.1 为什么不放在 cmdb

路由上的 `mdeploy.lane-id`、绑定反查 DeployUnit 属于发布中心。cmdb 继续只当 **接入点登记**。gateway 模块依赖 `facility` + `deploy_unit` + `pkg/apisix`，**不**让 cmdb 依赖 mdeploy。

### 3.2 领域对象（视图，不是第二张身份表）

```go
type Gateway struct {
    FacilityId    string
    EnvironmentId string
    Name          string
    Engine        string // apisix
    ShareMode     string
    // Namespace 登记空间；share_mode=namespace 时用于独占校验
    Namespace     string
    Address       string // admin
    DataplaneURL  string
    Status        string // facility.status + 探测
    Probe         *GatewayProbe
    Summary       GatewaySummary
}

type GatewaySummary struct {
    RouteCount     int
    UpstreamCount  int
    ManagedRoutes  int // label managed-by=mdeploy
    BoundLaneCount int
    BoundAppCount  int
}

type GatewayRoute struct {
    Id           string
    URI          string
    Hosts        []string
    UpstreamId   string
    Priority     int
    Labels       map[string]string
    Managed      bool
    LaneId       string // 从 label 解析
    ServiceId    string
    Orphan       bool   // 纳管路由在本环境无对应存活 DeployUnit（lane[+service]），或缺 lane label
}
```

### 3.3 HTTP API（规划）

前缀：`/api/devops-server/v1/gateway`  
Catalog：`GET /gateway/catalog`（engine / share_mode）。

| 方法 | 路径 | 说明 |
|------|------|------|
| GET | `/catalog` | 字典 |
| GET | `/` | 列表（`environment_id` 可选；筛选 share_mode） |
| GET | `/{id}` | 详情 = Facility + Probe + Summary |
| POST | `/` | 封装创建 Facility(kind=gateway) |
| PUT | `/{id}` | 封装更新 Facility |
| DELETE | `/{id}` | 删除（显式/隐式绑定均拒绝） |
| POST | `/probe` | 创建前探测（不写库） |
| POST | `/{id}/probe` | 用凭证/healthcheck Ping，回写 version + 连通 labels |
| GET | `/{id}/routes` | **网关视角路由表**（Admin list + 泳道左连） |
| GET | `/{id}/upstreams` | 上游与节点 |
| GET | `/{id}/bindings` | 绑了这套网关的 DeployUnit / lane |
| GET | `/{id}/metrics` | Prometheus 或 APISIX scrape；QPS / 4xx / 5xx / route Top |

`{id}` = `facility_id`。

列表不调 Admin（快）。进详情 / routes 再拉 APISIX；失败则 `probe.connected=false`，仍展示登记信息。

### 3.4 页面（实施时遵守全局 UI 规约）

- 列表：Hero「网关管理」（资产中心）+ 环境筛选；名称进详情；操作：探测、编辑、更多里停用。
- 新建/编辑：**独立页**（多分组：归属 / 接入 Admin / 数据面 / 共享范围 / 凭证）。
- 详情 Tab（`?tab=` 锚定）：`overview`（默认）/ `routes` / `upstreams` / `bindings` / `metrics` / `events`。
- `routes`：表格 Host、URI、Upstream、是否纳管、泳道链接、优先级。未纳管行可只读。
- **不要**在路由表上提供「改权重」——去该泳道的发布会话。

环境详情「公共设施」Tab 仍能看到 kind=gateway 的行，并链到网关详情。

---

## 4. 和 traffic 的交接

| 动作 | 模块 |
|------|------|
| 登记地址、密钥、公共/独占 | gateway（写 Facility） |
| Pick 用哪套网关 | `PickGateway` + share_mode 规则 |
| 切流 / 调权 / 白名单 | traffic Adapter → `pkg/apisix`（Client 从该 Facility 解析） |
| 看这一套网关上所有路由 | `GET /gateway/{id}/routes` |
| 看这一条泳道怎么切 | 发布会话 + `GET /traffic/observe?lane_id=` |

---

## 4.1 和 Domain（域名 / DNS）的交接

权威设计：[cmdb/domain/DESIGN.md](../../cmdb/domain/DESIGN.md)。

| 动作 | 模块 |
|------|------|
| Zone / Record 纳管、Pull 同步、有限写云 | `cmdb/domain` |
| DNS Provider 接入点登记 | `cmdb/facility` `kind=dns` |
| Route `hosts[]` 只读列表 | gateway |
| Host 是否解析到本网关 dataplane | gateway 调 `domain.CheckGatewayHosts` |
| 改解析规则 | **跳转域名管理**；禁止在路由 Tab 嵌 RR CRUD |

**禁止**：gateway 包内写 DNSPod / 腾讯云 DNS Client；禁止为 DNS 再拆空 Tab。

产品路径：`routes` Tab 增加 DNS 状态摘要（`ok` / `missing` / `drift` / `no_zone`）+ 链到 Zone/Record。

traffic 解析客户端：

```text
gateway_facility_ref
  → 有则用该设施
  → 否则 Pick 环境内唯一 shared gateway
  → address + credential_secret_id → apisix.New(Config{BaseURL, APIKey})
```

全局 yaml `mdeploy_traffic.apisix.base_url` **仅本地/CI 无 Facility 时 fallback**，生产配置了设施则忽略。

---

## 5. pkg/apisix 需补的只读 API

管理页要列全路由，客户端在现有 Get/Put 之外增加（实施 traffic 前可先做）：

- `ListRoutes(ctx) ([]Route, error)`
- `ListUpstreams(ctx) ([]Upstream, error)`

仍禁止包内出现 DeployUnit。

---

## 6. 统计（G6 已实施）

- APISIX `prometheus` 插件 + Facility `metrics_url`（Prometheus `:9090` 或 APISIX `/apisix/prometheus/metrics`）
- `GET /gateway/{id}/metrics`：QPS、4xx/5xx、按 route Top（Prometheus 为近 5m rate；直连 scrape 为累计值）
- 网关详情「指标」Tab 展示；未配置地址时从 `dataplane_url` 推断 scrape 路径

---

## 7. 实施顺序（评审通过后）

| 步 | 内容 |
|----|------|
| G1 | Facility `kind=gateway` + catalog + `share_mode=shared|namespace` |
| G2 | `mdeploy/gateway` 列表/详情/probe；封装 CRUD |
| G3 | `pkg/apisix` List*；`GET /gateway/{id}/routes|upstreams|bindings` |
| G4 | traffic Adapter 从 Facility 解析客户端 | 完成 |
| G5 | 网关列表/详情前端（Hero + Tab 锚定） | 完成 |
| G6 | metrics 接 Prometheus + 详情指标 Tab | 完成 |

G1–G3 可在切流 Adapter 之前交付：**先能看见网关和路由，再接线切流**。

---

## 8. 评审检查（已落地）

- [x] 网关身份复用 Facility，不新开登记表
- [x] 公共/独占用 Facility 一等字段 `share_mode`（非 labels）
- [x] 产品入口：资产中心「网关管理」+ 环境设施互链
- [x] 路由 Tab 只读，切流仍只在发布会话 / traffic
- [x] 环境 0 套 / 2+ 套 shared 时 Pick 失败语义（`PickSharedGateway`）
- [x] 列表分页前 SQL 过滤 namespace 可见性；Describe/按 ID 操作对异空间独占返回 NotFound
- [x] 删除拦截显式 + 隐式绑定（`DeleteBlockMessage`）
- [x] Probe 回写 version + `gateway.last_probe_*` labels
