# 网关管理（gateway）

> **状态：G1–G6 已实施。业务白名单（§9）第 1–5 步已落地。introspect、IP、UA、Cookie、按用户比例不在本轮。切流 / 调权仍归 [traffic/DESIGN.md](../traffic/DESIGN.md)。**  
> **动机**：流量切流发生在泳道上，但运维还需要 **网关视角**：这一套入口上现在挂了哪些路由、哪些应用、健康与后期统计。业务白名单的生效清单也在这套网关上（§9）。  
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
3. **切流 / 调权仍在发布会话**。路由表不改权重。网关决定白名单用哪一种身份、有哪些 key；会话和全链路把这次的名单写入网关规则清单。命中只盖 `x-release-tag`，不把用户直接送进临时槽。
4. **整体路由以网关为准**：详情「路由」Tab 调 Admin API 列出 Route/Upstream，再 **左连** mdeploy 泳道（label `mdeploy.lane-id`）。预发验证泳道的 Route 与正式 serving Route 并列展示，标签带 `mdeploy.slot=pre_release`。未纳管路由也展示（只读），方便发现手工配置。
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
- 详情 Tab（`?tab=` 锚定）：`overview`（默认）/ `admit` / `routes` / `upstreams` / `bindings` / `metrics` / `events`。
- `routes`：表格 Host、URI、Upstream、是否纳管、泳道链接、优先级。未纳管行可只读。
- `admit`（Tab 标题「灰度名单」）就在详情里，地址是 `?tab=admit`。上面选择怎么识别用户，下面隔开一块才是已经写上的名单。清单支持来源、状态和关键字过滤，并分页。单条规则的只读详情是独立页 `/resource/gateways/{id}/admit/{ruleId}`，不另开 Tab，也不在这里改值。旧路径 `/gateways/{id}/admit` 回到这个 Tab。基础信息只留一句跳转。详情 Tab 标题统一四个字：基础信息、灰度名单、路由清单、上游节点、部署绑定、网关指标、操作记录。
- **不要**在路由表上提供「改权重」——去该泳道的发布会话。

环境详情「公共设施」Tab 仍能看到 kind=gateway 的行，并链到网关详情。

---

## 4. 和 traffic 的交接

| 动作 | 模块 |
|------|------|
| 登记地址、密钥、公共/独占 | gateway（写 Facility） |
| Pick 用哪套网关 | `PickGateway` + share_mode 规则 |
| 白名单模式、key、生效规则清单、同步世代 | gateway（§9） |
| 把这次名单写入 / 标记删除 | 发布会话、全链路。写入网关清单，不各自留一份运行时名单 |
| 插件内存加载与盖标 | 网关插件按世代和 hash 同步。命中只写 `x-release-tag` |
| 切流 / 调权 | traffic Adapter → `pkg/apisix`。不读业务白名单 |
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

---

## 9. 业务白名单（2026-10-01 定稿）

业务白名单的生效清单在网关上。平台只提供一个插件。业务服务遵守协议即可，不提交 Lua，安装网关时也不加载业务脚本。

名单里的值是业务服务自己的用户（用户 id、租户等），不是 DevOps 平台用户。部署窗口和谁可以发版仍归 `deploy_control`。按百分比分到槽位仍是发布会话的调权，不看用户是谁。

盖 `x-release-tag` 只有这一条规则清单。染色策略页、`sync_gateway_tag`、会话内 `apply_whitelist` 不再另写一份名单，也不再无条件盖标。标签约束见 [traffic/DYE_STRATEGY.md](../traffic/DYE_STRATEGY.md)。

### 9.1 三层边界

| | 网关 | 发布会话 / 全链路 | 插件 |
|--|------|-------------------|------|
| 管什么 | 启用三种模式里的哪一种；这种下面有哪些 key、说明、哪一个是默认 key；生效规则清单；同步世代与上次失败 | 选一个 key（不选就用默认）；填写这次放行的值；写入或标记删除网关上的规则 | 先丢掉客户端自带的 `x-release-tag`，再按模式取出身份，对照内存里的规则 |
| 不管什么 | 某一次发版放行谁 | 头名、claim 名、用户中心地址、模式切换 | 不改权重，不写第二个染色头，不把用户直接送进临时槽，不在下游再判一次名单 |

网关同一时间只启用一种模式。会话和全链路里只出现这一种。还有规则不是「已删除」时，不能切换模式。插件一直确认不了删除时，就停在删除未生效，网关摘要写明上次同步失败的时间和原因。

枚举由 `GET /gateway/catalog` 下发模式、key、同步状态。前端不自备一份。

### 9.2 三种模式

保存规则时，把当时的模式和选中的 key 记在规则上。之后修改默认 key，不改变已经保存的规则去匹配哪一个头或 claim。

值不能为空，最多 200 条。空名单拒绝保存。本轮没有「所有请求都盖标」。

**静态 Header。** 网关登记允许匹配的头，并为每个头写一句说明。`X-Gray-Uid` 若被登记，说明必须写明它是业务用户 id（由业务网关或 BFF 写入），不是平台账号。会话和全链路只能从已登记的头里选，不选则用默认头，再填写放行的值。不能另造头名。

**JWT。** 网关登记要读取的 claim（如 `sub`、`tenant`），指定默认 claim，并配置 JWKS。插件本地验签后取选中的 claim。请求路径上不拿 token 换身份。资格要进动态名单时，由业务把字段写进 JWT，下一次签发或刷新后生效。

**用户中心。** 分成两件，不要合成「每个请求拿 token 换身份」：

| 用法 | 行为 |
|------|------|
| 成员列表 | 网关配置对接地址、凭证，以及返回里哪个字段是 key。插件拉取允许的值并缓存，请求只和缓存比较。拉取失败且没有上一份成功列表时，不写染色头。详情不回显凭证，只标明已配置；留空保存表示不改。明文只留在库里，并放进给插件的快照 |
| introspect | 只用于不透明 token、本地读不出字段的时候。按 token 缓存。放在成员列表之后，不作为 JWT 的路径 |

### 9.3 命中之后

插件先丢掉客户端自己带来的 `x-release-tag`，再判定。命中只写入一个头：`x-release-tag` = 这条规则所属发版的 `release_tag`。未命中不写这个头，请求留在当前线上，也不返回 5xx。

不保留「白名单直接送到临时槽」。临时槽只接收已经带上本场标签、并且该槽入口可达的请求。槽未就绪或入口不可达时不选槽，请求留在当前线上，会话上写明原因。已生效只表示插件内存和清单一致，不表示流量已经进槽。

持久灰度槽不按权重接主流量，权重为 0 时仍可做「连通测试 · 网关入口」。会话部署单元卡上，这张卡只标「灰度 / 不接主流量 / 白名单状态」。白名单状态在已有规则时链到这条规则的只读详情，底部「配置白名单」仍打开同一次会话的白名单表单。测试里带上这次白名单的头和值；不带头的请求留在当前线上。入口地址可以改成这条路由下的实际路径，主机仍是这套网关，路径必须落在本单元路由上。路由里的 `*` 只表示匹配，默认请求会去掉它。平台只展示这次的请求和响应报文，不解读业务字段。网关返回 502/503/504，或这次探测超时，都写在弹窗的响应报文里，不跳系统异常页。头名不能是 `x-release-tag`，这个头只由插件在命中后写入。

单服务灰度的盖标和选槽都在该服务自己的网关路由上。全链路只在入口路由盖标。下游只认已经带上的标签选自己的本场版本，不再跑白名单，以免把入口盖的标签换掉。平台不在下游成员上再装白名单，也不替它们选版本。下游要自己把 `x-release-tag` 透传出去，并由注册或负载均衡按这个标签挑本场实例。没有这条，入口盖标不会改变下游版本。

多张发版卡可以同时灰度，因为注入的标签值不同。一次请求只有一个值。

同一个 key 的同一个值：

| 谁在抢 | 结果 |
|--------|------|
| 全链路和单会话 | 以全链路为准。交集以外的值仍走会话自己的标签。保存时提示被哪一条覆盖 |
| 两张单会话，或两条全链路 | 拒绝写入。优先级相同，无法决定注入哪一个标签 |

### 9.4 规则记在哪

规则挂在该网关设施下，不另建一套网关身份。一条规则对应一张发版会话或一条全链路。

| 字段 | 含义 |
|------|------|
| 网关 | 这条服务正式槽的 `gateway_facility_ref`。为空时沿用环境内 shared 网关。会话可以没有 `lane_id`（预发按直发开）。Pick 失败则拒绝保存并写明原因 |
| 路由 | 单会话写该服务**正式入口**路由（`gateway_ref` 或 serving `lane_id`），不是预发/灰度泳道。全链路写入口路由。 |
| 来源与优先级 | 会话或全链路。全链路高于单会话 |
| 模式与 key | 保存时记下的模式和 key，不随默认 key 事后改变 |
| 值、`release_tag` | 这次放行的值，以及命中后盖上的标签 |
| hash | 只含模式、路由、key、值、标签、优先级。不含世代号 |
| 世代 | 网关级。添加、修改、标记删除时加一。物理清理不加 |

网关白名单在详情的「灰度名单」Tab。上面选择识别方式并登记字段，看默认识别字段和同步结果。下面隔开一块是已经写上的名单，可筛来源、状态、路由、字段、值和标签，并分页。点进去看只读详情。规则详情可以跳回本网关「灰度名单」看整网关四步下发。改某一次放哪些人，仍在会话或全链路里做。会话和全链路在已有规则时可以跳到这条详情，不在那边再铺一份清单。页面文案用「灰度名单、下发、网关确认」，不把插件、世代、租约写给用户。

| 入口 | 谁用 | 做什么 |
|------|------|--------|
| 规则详情「同步这条规则」 | 发版人 / 网关管理员，任务是眼前这一条 | 确认规则还在后，对本网关再开一轮快照同步。插件仍按世代确认整份清单，没有「只推一条」的协议 |
| 会话 / 全链路「立即同步」 | 发版现场 | 同一把网关锁，人还在会话里时重试 |
| 灰度名单 Tab「立即同步」 | 网关管理员看整网关结果 | 同一把锁的管理员重试，不是发版主路径 |
| 控制面定时任务 | 后台兜底 | 锁空闲且上次失败、或仍有未生效/删除未生效时，再调同一 `SyncAdmit`。不另造协议 |

已生效或已删除的规则，详情页按钮写明不用再同步。刷新只读最新结果，不开一轮。

### 9.5 生命周期

预发不写白名单。正式阶段的金丝雀和蓝绿只调权重，不写白名单。只有当前阶段是灰度时才能写入；会话类型仍留着 gray、阶段已经离开时，不再写入。

**单服务灰度**

| 时机 | 规则 | 流量 |
|------|------|------|
| 保存名单 | 写入或更新。临时槽可以尚未就绪 | 未生效，仍走当前线上 |
| 插件确认且临时槽入口可达 | 已生效。确认回写时就安装选槽路由，不必再打开会话。确认删除的那次回写会撤掉这条路由 | 命中盖本场标签并进入该临时槽。验证从这里开始 |
| 完成灰度 | 标记删除 | 插件确认已删除之后，才能进入正式。临时槽可以留到会话办结或取消再释放，但确认删除后不再接流量 |
| 取消或失败 | 标记删除，并立刻撤掉按标签选临时槽的路由 | 会话结束，不等已删除。规则停在删除未生效，直到插件确认。临时槽可以这时释放 |

灰度规则若留到正式阶段仍要生效，命中的人会继续进入临时槽，金丝雀权重和蓝绿切流对他们无效。所以离开灰度的门是「已删除」，不是会话办结。

**正式全链路**

另一条规则，生命周期跟 Program 走。标签用来让下游按 `release_tag` 选各成员的本场版本，不指向灰度临时槽。办结或取消时标记删除，不等已删除。规则停在删除未生效，直到插件确认。办结是清理，不再无条件盖标。

用户在会话或全链路里也可以主动删除：只标记删除并立刻发起同步，不结束会话或全链路。按标签选临时槽的路由仍等插件确认已删除后再撤。

### 9.6 同步

平台清单是来源。每个数据面实例的进程内放一份副本。

定时拉取，以及清单变更后的主动同步，走同一把锁。每个网关同一时刻只跑一次。锁被占用时，后来的请求看到「同步进行中」，不再开第二次。每个 worker 在进程内按间隔拉取，不依赖这条路由先有用户请求。APISIX 3 启动 worker 时调用插件 `init`，不调用插件的 `init_worker`，拉取定时器挂在 `init`。要确认的实例数等于 worker 数：有一个 worker 两分钟内没有心跳，规则不算已生效。进程重启后，旧进程号要等两分钟才不再计入。

保存或标记删除规则后立刻占锁并挂插件，不必再等单独点按钮。人点的重试（规则详情、会话、全链路、网关 Tab）和后台定时兜底，走同一把锁、同一份快照。规则详情的入口是 `POST /gateway/{id}/admit/rules/{rule_id}/sync`：规则不存在则拒绝，存在则 `SyncAdmit`。控制面每 2 分钟扫一遍：锁空闲，且上次失败或仍有未生效/删除未生效，就再下发。凌晨 3:30 仍只清 7 天已删除，不加世代号。

回调地址来自 `MDEPLOY_ADMIT_CALLBACK_BASE`（数据面能访问的 API 根，含 `/api/devops-server/v1`），令牌来自 `MDEPLOY_ADMIT_CALLBACK_TOKEN`（能读快照并回写确认的 PAT）。挂插件失败（没配地址、令牌、路由）时立刻记下失败并放开锁，页面用失败横幅，不要停在「正在同步」。这时点同步也过不了，要先把平台回调配给数据面。插件不写死实例名，每个 worker 用自己的进程号确认。挂插件成功不等于已生效，仍要等全部实例确认；这一段才占锁等确认。

网关规则详情：失败横幅压在卡片之上，标题写清「名单没有下发」，正文写下一步。不要把失败埋在字段格里，也不要失败了还写正在同步。

插件只接受比本实例内存里更新的世代，旧响应丢掉。世代没变就不动内存，但仍回写这一世代的确认，用来刷新心跳。两分钟内没有心跳的实例不再算已确认，规则会回到未生效或删除未生效。世代变了，再按每条规则的 hash：没变的不动，新的插入，变了的替换。

数据面确认接口对 API 凭证开放。`MDEPLOY_ADMIT_CALLBACK_TOKEN` 须同时能读快照和写确认。

快照里只有两种条目：要生效的规则，以及删除未生效的墓碑（只带 id 和「删除」）。实例见到墓碑就从内存去掉该 id；内存里本来没有，确认删除也算去掉。确认之后状态改为已删除。已删除的记录再留 7 天，不再放进快照，也不参与匹配。定时任务只清理这些过期记录，且不加世代号。删除未生效的不能物理清理。

已生效或已删除的前提，是该网关当前每个数据面实例都确认了这一世代。有实例未确认时，停在未生效、更新未生效或删除未生效，摘要写明缺哪些实例。确认带回的世代已经旧了就忽略。拉取失败时各实例继续用自己上一份成功载入的内存；内存还是空的，就谁都不染色。失败记在网关上（时间、原因、世代），不另设第六种规则状态。

网关管理员在「灰度名单」看这一轮同步，不另开页面，也不只靠消失的提示。指标下面一块「同步结果」固定四步：开始同步、下发网关、网关确认、名单状态。确认这一步写明原因：没有在线节点、最近一次回报是哪个节点、或哪些在线节点还没确认。节点超过两分钟不回报就不再算在线，名单也不会生效。不把租约、插件、世代原文铺在页面上。点「刷新」只看最新结果，不再开一轮；人点的同步和后台定时才发起。

| 清单 | 全部实例的内存 | 会话 / 全链路 / 网关清单上显示 |
|------|----------------|--------------------------------|
| 要生效 | 还没有这份 hash | 未生效 |
| 要生效 | hash 已一致 | 已生效 |
| 要生效，但 hash 已变 | 仍是旧 hash | 更新未生效 |
| 标记删除 | 还有实例留着 | 删除未生效 |
| 标记删除 | 都已去掉 | 已删除 |

### 9.7 不做

- 业务方上传 Lua，或安装网关时自动加载用户指定插件。
- 用平台用户目录作为白名单候选人。
- 白名单命中后直接把请求送进临时槽。
- 把「每次请求用 token 换身份」当作 JWT 或用户中心的默认路径。
- 用白名单修改金丝雀或蓝绿权重；预发写白名单。
- 用户中心故障时把全部请求放进灰度槽。
- 硬删除尚未被全部实例确认去掉的规则。
- 同一网关并发跑两次同步。
- 无条件 `sync_gateway_tag`，或办结时再盖一次标。
- IP、User-Agent、Cookie、按用户稳定比例。要做时仍然只决定盖不盖同一个标签，另开一轮。

现行代码里的 `apply_whitelist`、DyePlan 和 `sync_gateway_tag` 是旧实现。第 1 步起不再接受新写入，旧记录只读。不双写。

### 9.8 实施计划

第 1 步已落地：清单、写入和旧路径停用。第 2 步已接通同步协议和静态 Header 盖标。第 3 步已按标签选临时槽。第 4 步 JWT 已本地验签。第 5 步用户中心按成员列表拉取并缓存，失败且没有上一份列表时不盖标。introspect 不做。

| 步 | 做什么 | 做完时线上行为 | 先不做 |
|----|--------|----------------|--------|
| 1 | 模式、key、默认 key、catalog。规则表（路由、快照下的模式和 key、hash、世代、五种状态）。总览摘要卡 + 独立清单页。会话和全链路保存即写入。同级抢同一个值拒绝，与全链路重叠则提示。停掉旧写入：会话 UID 表单、染色页另存一份名单、无条件 `sync_gateway_tag` 和办结再盖标。旧记录只读 | 只落清单。状态停在未生效或删除未生效。插件仍按旧逻辑，但没有新的旧路径写入 | 盖标、选槽、JWT、用户中心 |
| 2 | 单网关同步锁、世代、内容 hash、墓碑快照、全部实例确认、网关上的失败记录、规则详情/会话/网关 Tab 重试、2 分钟定时兜底、7 天清理。盖标并入同一个插件，先丢掉客户端自带的标签。静态 Header：命中只盖 `x-release-tag` | 全部实例确认后才显示已生效。流量仍留在当前线上 | 选槽、JWT、用户中心 |
| 3 | 灰度：槽入口可达才按标签进入临时槽，否则留在线上并写明原因。完成灰度 / 取消 / 失败走标记删除，已删除后才允许进正式。废掉直送临时槽。全链路只在入口盖标，下游只认标签 | 静态 Header 的灰度可用。正式阶段不再被灰度规则送进临时槽 | JWT、用户中心 |
| 4 | JWT 本地验签，按规则上记下的 claim 匹配 | 第二种模式可用 | 用户中心 |
| 5 | 用户中心成员列表：字段映射、缓存，失败且没有上一份列表时不盖标 | 第三种模式的列表同步可用 | introspect；IP、UA、Cookie、按用户比例 |
