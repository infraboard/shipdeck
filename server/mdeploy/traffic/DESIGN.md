# 流量控制（traffic）— APISIX 执行面方案

> **状态：已实施（A–F）**  
> **范围**：在 [DESIGN.md](../DESIGN.md) §1.3 / §5 账本与会话模型不变的前提下，把 **P3 执行面** 定型为独立 APISIX + Admin API。  
> **网关作为环境设施 + 管理视图**：[gateway/DESIGN.md](../gateway/DESIGN.md)（与 K8s 公共设施同级登记）。  
> **客户端**：[server/pkg/apisix](../../pkg/apisix/README.md)（已落地，不含业务）。  
> **本期**：Adapter / catalog `apisix` / `traffic_binding` 网关绑定；会话页可观测网关权重；网关↔泳道↔部署单元互链。

---

## 0. 评审时请先拍板的事

| # | 议题 | 方案建议 | 备选 |
|---|------|----------|------|
| 1 | 默认 provider | 新的 serving 泳道默认 `apisix`；`lb` 降为「已有云 LB / Webhook」 | 保持默认 `lb` |
| 2 | `backend_ref` | **只表示槽位节点** `host:port`；Webhook URL 不再塞这个字段 | 维持 http=webhook 的过载 |
| 3 | 灰度 UID/Account | 编译成指定 Header 的 `in` 匹配 | 第一期只做 `Headers` |
| 4 | 账本 vs 执行顺序 | **Admin API 成功后再改 `is_active`** | 保持先账本 |
| 5 | `TrafficRoute` 表 | **第一期不落表** | 同期加表 |
| 6 | 网关身份 | **环境公共设施 `kind=gateway`**，与 K8s 同级；不另开登记表 | 独立 `gateways` 表 |
| 7 | 公共 / 空间独占 | Facility `share_mode=shared|namespace`；默认每环境 1 套 shared | 应用级 allowed_app_ids（已弃用） |
| 8 | Admin 地址从哪来 | **设施 address + credential Secret**；yaml 仅本地 fallback | 继续全局 `mdeploy_traffic.apisix.base_url` |

其余章节按「建议即定稿」写；有反对改上表即可。网关登记与总览细节见 [gateway/DESIGN.md](../gateway/DESIGN.md)。

---

## 1. 目标与边界

### 1.1 一句话

**traffic** 只回答：这条泳道上，请求按什么规则打到哪个槽。  
**谁在什么时候点切流** 仍归 ReleaseSession；**APISIX 怎么发 HTTP** 归 `server/pkg/apisix`。  
对人仍是「网关 + 部署单元」，不另取流量产品名。见 [DEPLOY_DAY2_CONCEPTS.md](../../../docs/DEPLOY_DAY2_CONCEPTS.md)。

### 1.2 与总设计对齐（不变）

- Pipeline 不代点 `switch_traffic` / `promote_weight` / `apply_whitelist`。
- 容量轴（`deploy.roll`）与流量轴正交；蓝绿分批可以只扩缩、不切权。
- `manual` 只记账。
- 不做云厂商 LB SDK、不做 Mesh、不做自动爬坡、不做影子流量。

### 1.3 执行面定型（相对 §5.4 原文的变更）

| 原规划 | 本方案 |
|--------|--------|
| 默认 `provider=lb` → 云 LB API | 默认 **独立 APISIX**（虚拟机也能用，不绑云商） |
| K8s Gateway API 当写路径 | **不作为默认**。仅当客户把 APISIX 跑成 in-cluster Ingress 时另开实现，且禁止与 Admin API 双写同一 etcd |
| P3 只有 Webhook | Webhook **保留**给 `lb` / `mesh`；`apisix` 走原生 Admin API |
| Ingress Controller 写操作禁止进 mdeploy | 遵守：mdeploy 只调 `pkg/apisix`，不写 HTTPRoute / ApisixRoute |

```text
Environment
  └── Facility kind=gateway (通常 1 套 shared APISIX)
                    ▲
                    │ Pick / gateway_facility_ref
ReleaseSession.action
        │
traffic.Service          校验 + TrafficOp 审计
        │
traffic.Adapter          泳道/槽位 → Route/Upstream；Client 从设施解析
        │
pkg/apisix.Client        REST（无 DeployUnit）
        │
该设施的 APISIX Admin

网关管理页（mdeploy/gateway）只读列出该设施上全部 Route，不点切流。
```

---

## 2. Provider 与何时真正打到 APISIX

### 2.1 Catalog（新增一项）

| value | 展示 | 执行 |
|-------|------|------|
| `apisix` | APISIX 边缘网关 | `APISIXAdapter` + `pkg/apisix` |
| `lb` | 负载均衡 / 云 LB | 有 `webhook_url` 才 Webhook；否则仅账本 |
| `ingress` | 通用 Ingress | **第一期视同未实现执行面**（仅账本），避免和 APISIX 抢语义；二期可 alias 到 `apisix` 或 Gateway API |
| `mesh` | Service Mesh | Webhook 或仅账本 |
| `manual` | 手动/内网 | 永不调用执行面 |

预发 `validation/pre_release` 默认 `apisix`，发的是**验证泳道自己的 Route**，不是正式 serving 的旁路。没有环境网关时入口停在「去添加网关」，槽探活仍可用。灰度仍默认 `apisix` 且 `is_active=false`（白名单进候选）。旧文「预发默认 manual」废止。

### 2.2 调度规则（替换当前「没有 webhook 就 noop」）

```text
provider=manual                         → 不执行
provider=apisix 且 Admin BaseURL 已配   → APISIXAdapter
provider=lb|mesh 且 webhook 已配        → WebhookAdapter
其余                                    → 不执行，TrafficOp.Message 标明 ledger-only
```

未配环境网关设施、且无本地 fallback 时，选了 `apisix` 的会话动作应 **失败**（不要静默当账本），避免用户以为已经切流。解析规则见 [gateway/DESIGN.md](../gateway/DESIGN.md) §4。

---

## 3. APISIX 资源模型

一泳道对应 **一套 serving 入口**。现行代码里灰度会话另有一套高优先级旁路（按平台头直送临时槽）。目标模型改为：命中只盖 `x-release-tag`，再按标签选本场临时槽，见 [gateway/DESIGN.md](../gateway/DESIGN.md) §9。

### 3.1 ID

| 资源 | id | 说明 |
|------|-----|------|
| Serving Upstream | `{route_id}` | 与 Route 同 id |
| Serving Route | `{route_id}` | 默认 `lane_id`；可被 `gateway_ref` 覆盖 |
| Gray Upstream | `{route_id}--gray` | 临时灰度槽 |
| Gray Route | `{route_id}--gray` | `priority` 高于 serving |

`route_id`：`gateway_ref` 非空则用它，否则 `lane_id`。须满足 APISIX id 字符集（字母数字 `._-`）；非法则 Adapter 返回 400，不自行哈希（避免排障对不上）。

Labels（全部资源）：

```text
managed-by=mdeploy
mdeploy.lane-id=<lane_id>
mdeploy.service-id=<service_id>
```

Adapter **只改带 `managed-by=mdeploy` 的对象**；Get 到无此 label 则拒绝覆盖，防止误伤手工路由。

### 3.2 Serving：一个 Route + 一个 Upstream

Upstream.nodes 的 key 来自各槽 `traffic_binding.backend_ref`（`host:port`）。同一槽多个节点：逗号分隔，如 `10.0.1.11:8080,10.0.1.12:8080`。

| 会话动作 | Upstream.nodes 权重 |
|----------|---------------------|
| 蓝绿初始 / 暗启动 | 活跃槽各节点 weight=1（或 100），对侧 0 |
| `switch_traffic` → green | green=100（或 1），blue=0 |
| `promote_weight` w% | 金丝雀：`canary` 节点均分 w，`stable` 均分 100-w；灰度滚动：候选（新）槽均分 w，另一槽均分 100-w（同槽多节点时槽内均分） |

Route：

- `uri`：泳道内第一个启用 Exposure 的 `path_prefix`；空或 `/` 视为 `/*`（否则 APISIX 只匹配根路径，`/version` 会落到别的 catch-all）
- `hosts`：Exposure.hosts；全空则不设 host（匹配所有 Host，仅建议本地调试）。预发 Route **禁止**再抄成空 Host，否则会和这条 catch-all 抢流量（见 §3.3）
- `upstream_id`：serving upstream id
- **切流/调权只 PATCH upstream.nodes，不改 Route**（灰度白名单除外）

### 3.3 预发：验证泳道自己的 Route

预发不是 serving Route 上的第三条旁路。初始化已给预发独立 `lane_id`，按「一泳道一套入口」发布：

| 资源 | id | 说明 |
|------|-----|------|
| Pre Upstream | `{pre_lane_id}` | 只有预发槽 `backend_ref`，weight=1 |
| Pre Route | `{pre_lane_id}` | hosts=`pre.`+正式 Host（或 `pre.{slug}.local`）；uri 与正式相同；priority 与灰度旁路同档（高于 serving 0） |

id **必须是预发 lane_id**，禁止用正式槽 `gateway_ref`。首次有 `backend_ref` 才 Put；删预发单元才删 Route。禁止与同网关上任意 Route 的 `(hosts, uri)` 相同。禁止用平台路径前缀当默认隔离。

人与套件走这条 URL。白名单、权重、蓝绿都不作用在这条 Route 上。多服务东西向不靠再开一张 Host，靠预发阶段 chain_tag（见 apprelease §4.6.11.3）：预发 Route **盖** `x-release-tag` = 该 tag，与实例注入同源。细节见 [apprelease/DESIGN.md](../apprelease/DESIGN.md) §4.6.11.2 / §4.6.11.3。

### 3.4 灰度：第二条高优先级 Route


> **2026-10-01 修订：** 白名单不再把用户直接送进临时槽。命中只盖 `x-release-tag`，再按标签选本场临时槽。规则清单、三种模式和真生效见 [gateway/DESIGN.md](../gateway/DESIGN.md) §9。下面的 `apply_whitelist` / `X-Gray-Uid` 旁路是现行代码，待替换。

`apply_whitelist` **不**把 UID 混进 serving 权重。

```text
Gray Route  (priority=10, 同 host/uri)
  vars 命中 → Gray Upstream（ephemeral gray 槽 backend_ref）
Serving Route (priority=0)
  默认 → Serving Upstream（slot_a / slot_b）
```

APISIX 先匹配路由，再跑插件。白名单插件在 rewrite 里才盖上 `x-release-tag`，同一条请求的路由 vars 看不到这个头。命中且 `route_id--gray` 这份 upstream 已经存在时，插件把 `upstream_id` 指过去；这份 upstream 不存在时请求留在当前线上。

会话 `complete` / `cancel` 释放灰度槽时：Adapter **Delete** gray route + gray upstream（忽略 404）。serving 入口保留。

### 3.5 白名单 → APISIX `vars`

| TrafficPolicy | vars（AND） |
|---------------|-------------|
| `Headers["X-Foo"]=bar` | `["http_x_foo", "==", "bar"]` |
| `Uids` | `["http_x_gray_uid", "in", ["u1","u2",...]]`（Header 名可配） |
| `Accounts` | `["http_x_gray_account", "in", [...]]` |

空名单且动作为 apply：删除 gray route（等于关闭旁路）。  
名单过大（建议硬上限 200）直接 400，避免一条 Route vars 爆炸。

现行代码要求客户端带这些平台 Header。目标模型改为读取业务 JWT claim 或业务自己的头，见 gateway §9。JWT 场景不在请求路径上查询用户中心。

### 3.6 容量轴蓝绿 vs 流量轴

| 模式 | 要不要调 APISIX |
|------|-----------------|
| **蓝绿分批（定稿）**：对侧 +N / 主侧 -N，Ready 后按就绪占比写权重 | **必须自动 `SetWeights`**。公式见 [../release_session/BLUE_GREEN_CAPACITY_TRAFFIC.md](../release_session/BLUE_GREEN_CAPACITY_TRAFFIC.md)。用户不手填 % |
| 蓝绿纠偏 / 逃生 | 可选 `switch_traffic`（审批） |
| 金丝雀按请求百分比 | 必须人控 `promote_weight` |
| 灰度白名单 | 写入网关规则，命中盖本场标签，再按标签进临时槽。现行代码仍是 `apply_whitelist` 直送灰度槽。不切主流量 |

第一期 **不**从 `ServiceInstance` 自动灌节点列表；节点以 `backend_ref` 为准（推荐每槽 **稳定可达** 的 Service / NodePort / LB；槽内再 LB 到 Pod）。权重同步只改 Upstream 各槽合计权重。

**硬约束（防「发完 502」）**：`SetWeights` / `switch_traffic` 写入前会探测权重 >0 的 `backend_ref`。不可达则 **拒绝写权重** 并返回明确错误，避免账本 Ready/权重看似成功、入口实际 Bad Gateway。

**`backend_ref` 该写什么 = 唯一判据「网关在哪」** ✓（见 [`docs/CLUSTER_AGENT_ARCHITECTURE.md`](../../../docs/CLUSTER_AGENT_ARCHITECTURE.md) §10 ✓）：

| 网关位置 | `backend_ref` | 槽 Service |
|---|---|---|
| **集群内（生产常态 ✓）** | `<svc>.<ns>.svc:<port>` ✓ | **ClusterIP** ✓（业务零 NodePort ✓） |
| 集群外（仅遗留/本机开发 ✗） | 该环境**已在用**的可达写法（NodePort / `host.docker.internal:<nodePort>` ✗） | node_port / load_balancer |

> ⚠️ **不要**把本地形态写成规则 ✗（本仓库真实踩过 ✗）：网关在 compose 容器里解析不了 `*.svc.cluster.local` ✗
> ⇒ 那时只能退化成 `host.docker.internal:<NodePort>` ✓；但 NodePort **会被重分配** ✗ ⇒ 端口过期 ⇒ 502 ✗，
> 而且"平台在集群外用自己的网卡判集群内地址"会误判不可达 ✗。
> 把网关**装进环境集群**、业务回到 ClusterIP 之后，这一整类故障**整体消失** ✓。
> 相关脚本 `demo-backend-nodeport.sh` / `apisix-k8s-up.sh` 属**遗留形态**的工具 ✓，新环境不要再用 ✗。

平台进程在宿主机上探测 `host.docker.internal` 时，这个名字经常解析不了，端口转发实际听在 `127.0.0.1`。探测失败会再试同一端口的 `127.0.0.1`，写给网关的地址仍是 `host.docker.internal`。已有 Upstream 只去掉账本里已经没有的节点，并保留其余节点的权重。留下一个解析失败的旧节点时，APISIX 会在每次请求里解析全部节点，DNS 失败会把这次请求拖到客户端超时。

---

## 4. `traffic_binding` 字段（建议修订）

```go
type TrafficBinding struct {
    Provider            TRAFFIC_PROVIDER
    GatewayFacilityRef  string // 钉某套网关设施；空则 Pick 环境内唯一 shared gateway
    GatewayRef          string // 可选；APISIX route/upstream id，默认 lane_id
    BackendRef          string // 本槽节点 host:port 或逗号分隔；禁止 http(s) URL
    IsActive            bool
    Policy              *TrafficPolicy
}
```

泳道内 `Provider`、`GatewayFacilityRef` 应一致（以第一个非空为准）。

**废弃**：把 `https://hook` 写进 `backend_ref`。Webhook 只走 `mdeploy_traffic.webhook_url`。

创建向导：选 `apisix` 时校验节点 `backend_ref`；网关下拉来自该环境 `kind=gateway` 设施（独占网关仅当前应用可见）。

---

## 5. 配置

生产凭据与 Admin 地址 **在网关设施上**，不在 yaml 里写死一套集群。

```yaml
mdeploy_traffic:
  timeout_sec: 30
  webhook_url: ""
  apisix:
    # 仅本地/CI：环境还没有 Facility 时的 fallback；生产有设施则忽略
    base_url: ""
    api_key: ""
    timeout_sec: 10
    # 旧默认。产品身份改到网关白名单三种模式（gateway §9），不再把这两个头当作平台用户。
    gray_uid_header: "X-Gray-Uid"
    gray_account_header: "X-Gray-Account"
    gray_route_priority: 10
    node_weight_total: 100
```

Adapter：`gateway_facility_ref` → Facility.address + Secret → `apisix.New`。Admin Key 禁止写入 TrafficOp / 日志。

---

## 6. Adapter 行为

接口保持现有三项，**补 Observe**（实现时加上，供会话 UI 展示「网关当前权重」）：

```go
type Adapter interface {
    SwitchBlueGreen(ctx, route *RouteContext, from, to SLOT_ROLE) error
    SetWeights(ctx, route *RouteContext, weights map[string]int) error
    ApplyWhitelist(ctx, route *RouteContext, policy *TrafficPolicy) error
    Observe(ctx, route *RouteContext) (map[string]int, error) // slot_role → 合计 weight
}
```

### 6.1 Ensure（首次动作隐式）

`Switch` / `SetWeights` 前：

1. 解析 `route_id`、各槽 nodes。缺 `backend_ref` → 400。
2. `GetUpstream`；404 则 `PutUpstream`（按当前账本权重初始化）；已存在则检查 label。
3. `GetRoute`；404 则 `PutRoute`。已存在且 label 匹配则不覆盖 uri/hosts（避免每次切流改入口）。

`ApplyWhitelist`：Ensure serving 之后再 Ensure/Patch gray route。

### 6.2 权重算法

输入：`BuildWeightSplit` 已有（金丝雀：`stable`=100-w，`canary`=w；灰度滚动：候选槽=w，另一对等槽=100-w；蓝绿：inactive=w 的旧逻辑 **不再用于 APISIX 蓝绿**）。

APISIX 蓝绿 `SwitchBlueGreen`：**忽略 w**，to 槽所有节点=100（或 1），其余槽=0。  
金丝雀只用 `SetWeights` + `BuildWeightSplit`。

槽内多节点：该槽总权重按比例拆到各 node，余数给第一个 node。全 0 的槽每个 node weight=0（节点仍留在 upstream，便于再切回来）。

### 6.3 事务顺序（相对现状）

```text
1. 校验会话 / 泳道 / provider
2. Ensure + Admin API PATCH/PUT
3. 成功：更新 is_active（仅 switch）或仅记 TrafficOp
4. 失败：不改 is_active；TrafficOp 可记 kind + message=error，或整笔返回错误不落成功态
```

建议：失败 **不写成功 TrafficOp**，API 直接 500/502；需要审计失败时再加 `TrafficOp.status`（第一期可不加，靠操作记录/日志）。

### 6.4 Observe

`GetUpstream` → 按 `backend_ref` 反查 slot，把同槽 node weight 相加。对不上的 node 进 Message/日志，不进 map。

---

## 7. API 与会话（产品面）

生产路径不变：`POST /release_session/{id}/action`。

直调（Debug，已有）建议补齐，与会话同一 Service：

| 方法 | 路径 | 说明 |
|------|------|------|
| POST | `/traffic/switch` | 已有 |
| POST | `/traffic/promote` | 补：调权 |
| POST | `/traffic/whitelist` | 补：白名单 |
| GET | `/traffic/observe?lane_id=` | 补：读 APISIX 当前 split |

Catalog：`GET /traffic/catalog` 或继续挂在 deploy_unit 的 `traffic_providers`（已有）。新增 `apisix` 选项后前端只刷新 catalog，不写死 OPTIONS。

UI：发布会话在切流按钮旁展示 Observe 结果（网关权重 vs 账本）。第一期可只做后端。

---

## 8. 包与文件（实施时）

| 包 | 职责 | 禁止 |
|----|------|------|
| `cmdb/facility` | 网关登记（kind=gateway，公共/独占） | 调 Admin 改路由 |
| `mdeploy/gateway` | 网关列表/详情/路由总览 | 切流、改权重 |
| `server/pkg/apisix` | Admin REST（含 List） | 引用 mdeploy |
| `server/mdeploy/traffic` | Adapter 映射、Ensure、账本 | 手写 http；写死全局 URL 当生产默认 |
| `release_session` | 何时调用 traffic.Service | 认识 Route/Upstream |

建议新增（评审通过后）：

```text
cmdb/facility          KIND_GATEWAY + share_mode
mdeploy/gateway/       管理 API 与页面
pkg/apisix             ListRoutes / ListUpstreams
traffic/adapter_apisix.go
traffic/ensure.go
traffic/observe.go
traffic/route.go       GatewayFacilityRef；backend_ref 不再当 webhook
deploy_unit            TrafficBinding.GatewayFacilityRef；catalog apisix
```

Webhook Adapter 保留，不再注册到 `ingress`（或 ingress 显式 noop）。

---

## 9. 测试

| 层 | 怎么测 | 依赖 |
|----|--------|------|
| `pkg/apisix` | 已有 httptest + `make test-apisix` | 无 |
| `APISIXAdapter` | fake `pkg/apisix` 或接口，断言 nodes/vars | 无 Docker |
| 集成 | `make apisix-up` + `make test-traffic-integration`（切 0/100、20%、白名单不冲权重） | 本地容器 |
| 会话 | 现有 release_session 单测 mock traffic.Service | 不启 APISIX |

禁止用真实 Admin API 测 `traffic/impl` 的默认 CI（`go test -short`）。

---

## 10. 迁移与兼容

- 已有单元 `provider=lb` + 无 webhook：行为与现在相同（仅账本）。
- `backend_ref=https://...`：实施时视为非法节点；读时若仍是 URL，记 warning 并 **不**当 APISIX node（可保留一版兼容：URL 继续当 webhook，与新字段 `gateway_ref` 并存）。评审若选「硬切」，创建/更新直接拒绝 URL。
- 默认值从 `lb` 改为 `apisix` 只影响 **新建**；存量不回写。

---

## 11. 明确不做（本方案）

- mdeploy 直连 APISIX Dashboard / 改 etcd
- 同一 APISIX 实例上再写 Gateway API HTTPRoute
- 按就绪副本自动注册 node（第一期）
- 把 APISIX 当发布编排器（无自动爬坡、无按健康自动把发布切回上一档）
- 未配置探测路径时，不给 Upstream 加主动健康检查。服务 `health_check` 或单元已开启的 HTTP 探针路径存在时，创建或补写 `checks.active.http_path`（打到节点，200 为健康）。这只摘除失败节点，不回滚发布
- 部署单元「测试连通」从数据面打本单元已发布路由（见 deploy_unit README）。全链路不在一次点击里串联下游
- 四层端口转发以外的 TCP/UDP Route（第一期只 HTTP）

---

## 12. 实施分期（评审通过后）

| 步 | 内容 | 验收 |
|----|------|------|
| A | Facility `kind=gateway` + 管理列表/probe（见 gateway 方案 G1–G3） | 环境能登记 1 套公共网关，详情能列出 Admin 路由 |
| B | `GatewayFacilityRef` + Pick + catalog `apisix` | 未登记网关时切流失败并提示 |
| C | `APISIXAdapter` Ensure + Switch + SetWeights | 本地：设施指向 compose :9180，切流后 :9080 落到对应 web |
| D | ApplyWhitelist + gray route 生命周期 | Header 命中灰度槽 |
| E | Observe + 失败不改 is_active | 单测覆盖顺序 |
| F | 会话 UI / 网关路由 Tab 链到泳道；部署单元流量绑定卡片 | 网关→泳道→会话 / 部署单元两端一致；Observe 可刷新 |

Webhook / 云 LB 不在本分期删除。

**全链路染色（东西向）**：见 [discovery/DESIGN.md](../discovery/DESIGN.md) — 环境 `service_registry` + 部署注入 `release_tag`；与 APISIX 边缘切流正交。

---

## 13. 变更记录

| 日期 | 说明 |
|------|------|
| 2026-08 | 初稿：APISIX 独立边缘 + Admin API |
| 2026-08 | 网关升为环境 Facility；独立 gateway 管理视图；Client 从设施解析 |
| 2026-08 | 实施 A–E：catalog `apisix`、APISIXAdapter、fail-closed、Observe、灰度 Route 生命周期 |
| 2026-08 | 实施 F：网关↔泳道↔部署单元互链；Ensure 不覆盖 canary 权重；创建时节点/网关校验 |
| 2026-09 | 收口：设施空地址禁 yaml fallback；TrafficOp.Executed；promote 0%；会话页网关联；traffic smoke |
| 2026-09 | P2：legacy backend_ref URL warning；Webhook Observe 不标 executed；文档与 pkg/apisix README 同步 |
| 2026-09 | 显式探测路径才写 Upstream 主动检查（默认 `/healthz` 只展示，不摘节点） |
| 2026-09 | §14 入口准入插件：先判定再盖 `x-release-tag`；第一种是用户白名单 |
| 2026-09 | 入口身份在网关进程内缓存 token→uid，请求路径不访问用户系统 |
| 2026-09 | 入口染色策略目录定稿（DYE_STRATEGY.md）：未选择不盖标；用户/IP/UA/租户等只决定是否盖 `x-release-tag` |
| 2026-09 | 染色计划 mode + `user_id` 落地：未选择不盖标；摘要卡 + 独立编辑页；其余策略在目录中禁用 |
| 2026-10-01 | 白名单改到 gateway §9：三种模式、规则清单、盖一个标签、按标签选槽。本节旁路描述保留为现行代码 |

## 14. 入口染色

头名、一次请求一个值、先丢掉客户端自带的标签，见 [DYE_STRATEGY.md](DYE_STRATEGY.md)。谁能盖标、规则落在哪条路由、灰度与全链路的生命周期，见 [gateway/DESIGN.md](../gateway/DESIGN.md) §9。

现行代码里的 DyePlan 和 `sync_gateway_tag` 仍可能无条件盖标。按 §9.8 第 1 步起不再接受新写入。
