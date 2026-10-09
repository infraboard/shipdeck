# 全链路染色（discovery）— 服务注册中心 + 部署注入

> **状态：D1–D7 + ReleaseProgram P0–P5 已实施**  
> **动机**：K8s / VM 混部、无 Istio 时，全链路灰度靠 **注册中心元数据 + 客户端路由**；平台不替应用选 Nacos / Consul / Eureka，只登记设施并在部署时 **注入连接与染色 tag**。  
> **与现有能力关系**：边缘切流仍归 [traffic/DESIGN.md](../traffic/DESIGN.md)（APISIX）；本方案管 **东西向染色**，两轴正交。  
> **设施登记**：复用 [cmdb/facility](../../cmdb/facility/README.md)，新增 `kind=service_registry`（**≠** 镜像仓库 `kind=registry`）。

---

## 0. 评审时请先拍板的事

| # | 议题 | 方案建议 | 备选 |
|---|------|----------|------|
| 1 | 设施类型名 | `kind=service_registry` | `discovery` |
| 2 | 谁选注册中心 | **应用 / DeployUnit 显式 `registry_facility_ref`**；环境可挂多套，平台不默认 | 环境强制唯一 Pick |
| 3 | 染色值来源 | **正式 / 金丝雀 / 灰度**：会话或 Program `release_tag`。**预发**：环境阶段 `chain_tag_pre`（本单本环境预发共用，带 `-pre` 语义，不与灰度/正式混用）。stable 槽为 `stable` | 每 DeployUnit 手填；预发各会话各自生成 |
| 4 | 注入方式 | 部署时合并 **平台标准 env** + **按 provider 展开的连接 env** | 仅文档约定，平台不注入 |
| 5 | 多服务联动 | 第二期 `DyeGroup`（多 lane 共享 tag） | 人工对齐多个会话 |
| 6 | 平台是否调注册中心 API | **第一期不调**（只注入）；第二期可选 health / 实例数只读 | 平台改 Nacos 权重 |
| 7 | 与 APISIX | 可选：网关插件注入 `x-release-tag` 与 `release_tag` 同源 | 完全不用网关 |

---

## 1. 目标与边界

### 1.1 一句话

**discovery** 回答：这次发布用的 **染色 tag** 是什么、实例连哪个 **注册中心**、部署进程里 **环境变量 / 元数据** 怎么带上 tag。  
**请求在链路上怎么路由** 归应用框架（Spring Cloud / Dubbo / 自研客户端），平台不实现。

### 1.2 平台做 / 不做

| 做 | 不做 |
|----|------|
| 环境登记 Nacos / Consul / Eureka 公共设施 | 替应用决定用哪种注册中心 |
| DeployUnit 可选 `registry_facility_ref` 指向某套设施 | 调用注册中心做全链路权重调度 |
| ReleaseSession 生成并持有 `release_tag` | 实现 LoadBalancer / Router 插件 |
| `deploy.roll` 时注入 env（连接 + tag + 槽位角色） | 从 Pod/VM 自动反写 `backend_ref`（仍属 traffic 第一期不做） |
| 可选：同一 `release_tag` 绑定多 lane（染色组） | 替代 Mesh / Istio |
| Catalog 文档化各 provider 推荐 metadata 键名 | 绑定单一云厂商 SDK |

### 1.3 与 traffic（APISIX）分工

```text
用户请求
  ├─ 南北向（可选）gateway + APISIX
  │     · 金丝雀 % / 白名单 Header（已有）
  │     · 可选：入口注入 x-release-tag = release_tag
  └─ 东西向（本方案）
        · 实例注册时 metadata 带 release_tag
        · 出站 RPC 透传 tag（应用 Middleware）
        · 消费端按 tag 选实例（框架）
```

同一 ReleaseSession / Program 内 **`release_tag` 为唯一染色主键**；预发阶段改用环境阶段 `chain_tag_pre`（apprelease §4.6.11.3）。APISIX 若注入 Header，值必须与当次注入实例的 tag 一致。

预发：南北向独立 Host，东西向必须带预发 tag，否则入口进预发、下游仍是正式。预发 **不** 创建 ReleaseProgram。

---

## 2. 公共设施：`kind=service_registry`

### 2.1 与 `kind=registry` 区分

| kind | 含义 | 示例 |
|------|------|------|
| `registry` | **镜像仓库**（artifact） | Harbor |
| `service_registry` | **服务注册 / 发现** | Nacos、Consul、Eureka |

### 2.2 Catalog

设施类型增加（**推荐组**，计入建设完整度）：

| value | 展示 | provider 示例 |
|-------|------|----------------|
| `service_registry` | 服务注册中心 | `nacos` / `consul` / `eureka` |

同一环境 **可登记多套**（例如一套 Nacos + 一套 Consul）；**互不排斥**。应用通过 DeployUnit 或 deploy_config 选择其一。

### 2.3 接入字段（Facility）

| 字段 | Nacos | Consul | Eureka |
|------|-------|--------|--------|
| `address` | `http://nacos:8848` | `http://consul:8500` | `http://eureka:8761/eureka/` |
| `provider` | `nacos` | `consul` | `eureka` |
| `credential_secret_id` | 用户名密码 / token | ACL token | 基本认证（如有） |
| `labels` / 扩展 | 见下 | 见下 | 见下 |

建议用 **`labels` 或 Facility 扩展 JSON** 存 provider 差异（第一期不扩表也可）：

```yaml
# Nacos（labels 或 usage_guide JSON）
nacos_namespace: prod
nacos_group: DEFAULT_GROUP
nacos_cluster: DEFAULT

# Consul
consul_datacenter: dc1
consul_service_namespace: ""   # Enterprise 可选

# Eureka
eureka_zone: defaultZone
eureka_app_name: ""            # 通常由应用决定，设施层可空
```

**禁止**：平台根据 `service_id` 自动帮应用选 registry；**禁止**环境内「恰好一套就强制 Pick」（与 gateway 不同，注册中心无全局 Pick 语义）。

### 2.4 解析 API（facility 包）

```go
// ResolveServiceRegistryAccess(ctx, facilityID) → address, provider, labels, secret
// 无 PickServiceRegistryForEnvironment — 必须 DeployUnit.registry_facility_ref 或 deploy 参数显式指定
```

---

## 3. DeployUnit：注册中心绑定

### 3.1 字段（建议）

```go
type RegistryBinding struct {
    // 指向 kind=service_registry 的 Facility；空表示本单元不通过平台注入注册中心（应用自配）
    FacilityRef string `json:"registry_facility_ref,omitempty"`
    // 应用侧服务名；平台只注入，不参与路由
    ServiceName string `json:"registry_service_name,omitempty"`
    // 可选：覆盖设施默认 namespace / datacenter（仍由应用填）
    NamespaceOverride string `json:"registry_namespace_override,omitempty"`
}
```

挂在 `DeployUnit` 或 `TrafficBinding` 同级（**推荐** `DeployUnit.RegistryBinding`，与流量轴解耦）。

校验：

- `registry_facility_ref` 非空时：设施须 `kind=service_registry` 且 `environment_id` 与单元一致  
- 同泳道各槽 **可** 共用同一 `registry_facility_ref`（建议一致，非强制）  
- 不校验 provider 类型与应用框架是否匹配（应用负责）

### 3.2 与 deploy_config 的关系

应用也可完全通过 **ConfigBlock(env)** 自配 `NACOS_*` / `CONSUL_*`，不填 `registry_facility_ref`。  
平台注入与 ConfigBlock **合并**；冲突时 **平台染色 env 优先级低于应用显式 ConfigBlock**（避免覆盖业务密钥），但 **`MDEPLOY_RELEASE_TAG` 以发布会话为准**（见 §5.3）。

---

## 4. 平台标准染色契约（provider 无关）

### 4.1 发布会话写入（ReleaseSession）

```go
type SessionProgress struct {
    // ... 已有字段
    ReleaseTag string `json:"release_tag,omitempty"` // 会话级染色主键
}

// 创建 canary / gray / blue_green 等需要染色的会话时自动生成，例如：
// rs-{session_id 前 8 位}-{unix 秒}
```

规则：

| 槽位 / 场景 | `MDEPLOY_RELEASE_TAG` |
|-------------|------------------------|
| stable / 主槽接流 | `""` 或 `stable`（catalog 可配置默认） |
| canary 验证槽 / slot_rollout 候选槽 / gray 临时槽 | `session.release_tag` |
| 办结 / cancel 后 | 灰度实例缩容或 tag 清空（deploy 时不再注入 tag） |

### 4.2 部署注入 env（所有 provider 共有）

| 变量 | 含义 |
|------|------|
| `MDEPLOY_RELEASE_TAG` | 染色 tag；框架 Middleware 读此透传 |
| `MDEPLOY_SLOT_ROLE` | `slot_a` / `slot_b` / `gray` / … |
| `MDEPLOY_LANE_ID` | 泳道 |
| `MDEPLOY_SERVICE_ID` | 服务 |
| `MDEPLOY_REGISTRY_FACILITY_ID` | 使用的注册中心设施 id |
| `MDEPLOY_REGISTRY_PROVIDER` | `nacos` / `consul` / `eureka` |

HTTP 透传建议（应用实现，平台文档约定）：

| Header | 值 |
|--------|-----|
| `x-release-tag` | 与 `MDEPLOY_RELEASE_TAG` 相同 |
| `x-mdeploy-lane-id` | 可选，排障用 |

### 4.3 按 provider 展开的连接 env（由设施解析生成）

平台根据 `registry_facility_ref` + `provider` 注入 **连接信息**，不注入路由规则。

**Nacos**

```text
NACOS_SERVER_ADDR=<host:8848>           # 由 address 解析
NACOS_NAMESPACE=<labels.nacos_namespace>
NACOS_USERNAME / NACOS_PASSWORD         # 来自 Secret（如有）
MDEPLOY_REGISTRY_METADATA_RELEASE_TAG=<release_tag>  # 建议应用注册时写入 metadata
```

**Consul**

```text
CONSUL_HTTP_ADDR=<host:8500>
CONSUL_HTTP_TOKEN=<secret>
CONSUL_DATACENTER=<labels.consul_datacenter>
```

**Eureka**

```text
EUREKA_CLIENT_SERVICEURL_DEFAULTZONE=<address>
EUREKA_INSTANCE_METADATA_MAP_RELEASE_TAG=<release_tag>  # 键名由应用框架约定，平台只提供 tag 值
```

各框架最终 metadata 键名 **允许应用在 deploy_config 里做映射**；平台保证 tag 值与会话一致。

### 4.4 注入时机

| 时机 | 行为 |
|------|------|
| `deploy.roll`（ReleaseSession 动作） | Executor 合并 registry env + release_tag |
| 预发直发（`release_phase=pre` + 预发槽） | 注入阶段 `chain_tag_pre`（与 session_type=direct 无关） |
| 直发 `ServiceDeploy`（无会话 / 非预发槽） | 不注入 `release_tag`（或 stable） |
| K8s | 写入 Deployment/Pod template env |
| VM | 写入启动 env / unit 文件（与现有 executor 一致） |

---

## 5. ReleaseSession 与全链路发布（ReleaseProgram）

### 5.1 单服务（第一期）

现有 `ReleaseSession` + `lane_id` 不变；创建 `canary` / `gray` 会话时生成 `release_tag`，该 lane 下所有 deploy 动作携带同一 tag。

### 5.2 多服务全链路（ReleaseProgram）

> 详细设计见 [RELEASE_PROGRAM.md](./RELEASE_PROGRAM.md)。

**层级关系**：

```text
ReleaseProgram（1 环境 × N 服务，共享 release_tag）
    └── ReleaseSession × N（各：1 服务 × 1 泳道，人工 deploy/切流/验证）
            └── ServiceDeploy / TrafficOp
```

**已落地（P0–P7）**：`POST/GET /release_program`、列表/详情工作台、Program complete/cancel、`sync_entry_gateway`、order/phase、Pipeline `release_program_open` 插件、租户链路模板 CRUD；**P7 已移除** `/dye_groups` 与 `dye_group_id` API 别名（见 [release_program/MIGRATION.md](../release_program/MIGRATION.md)）。

```go
// 目标模型（摘要；字段见 RELEASE_PROGRAM.md）
type ReleaseProgram struct {
    Id, EnvironmentId, ReleaseTag, SessionType, Status
    Members []ProgramMember // service_id + lane_id + session_id + order
    EntryServiceId, EntryLaneId string // 可选入口网关染色
}
```

产品流：

1. 创建全链路发布 → 生成 `release_tag` + 成员清单  
2. 为每个成员创建 ReleaseSession（共享 tag，`release_program_id`）  
3. 用户在 **各 Session 工作台** 内 deploy.roll / 切流 / 验证（与单服务相同）  
4. 在 **Program 工作台** 看整体矩阵；入口服务可选一次 `sync_entry_gateway`  
5. Program 办结 → 入口会话仍进行时自动 `sync_entry_gateway` → 各 Session complete + 清 tag  

**平台仍不调注册中心路由 API**；联动靠 **同一 tag + 应用透传**。

---

## 6. 应用侧约定（文档化，非平台代码）

平台在设施 `usage_guide` 与 DeployUnit 表单 extra 中链接以下约定：

| 框架 | 注册 metadata | 消费路由 |
|------|---------------|----------|
| Spring Cloud + Nacos | `spring.cloud.nacos.discovery.metadata.release-tag=${MDEPLOY_RELEASE_TAG}` | `@LoadBalancerClients` + 自定义 `RequestContext` / `Hint` |
| Dubbo | `dubbo.provider.parameters.release.tag` | `TagRouter` / `ConditionRouter` |
| 自研 | 注册时带 `release_tag` | 客户端 Filter 读 `x-release-tag` |

链路透传：**每个服务** 必须 Middleware 将入站 tag 写入 RPC Context 并带到出站。

---

## 7. HTTP API

前缀：`/api/devops-server/v1/discovery`（discovery）· `/release_program`（全链路编排）

| 方法 | 路径 | 说明 |
|------|------|------|
| GET | `/discovery/catalog` | provider、标准 env 名、metadata 建议 |
| GET | `/discovery/environments/{env_id}/registries` | 列出该环境 `service_registry` 设施 |
| POST | `/release_program/link_templates` | 创建链路模板（P6） |
| GET | `/release_program/link_templates` | 模板列表 |
| PUT | `/release_program/link_templates/{id}` | 更新模板 |
| DELETE | `/release_program/link_templates/{id}` | 删除模板 |
| POST | `/release_program` | 创建全链路发布 |
| GET | `/release_program` | 列表 |
| GET | `/release_program/{id}` | 详情 + 成员矩阵 |
| POST | `/release_program/{id}/complete` | 办结编排 |
| POST | `/release_program/{id}/cancel` | 取消编排 |
| POST | `/release_program/{id}/sync_entry_gateway` | 入口网关染色 |

ReleaseSession 扩展：

- 详情带 `progress.release_tag`、`progress.release_program_id`（`dye_group_id` 兼容别名）  
- `GET /release_session/{id}/inject_preview?deploy_unit_id=` 预览 env 注入

---

## 8. 页面

| 页面 | 说明 |
|------|------|
| 环境公共设施 | 类型「服务注册中心」；provider Nacos / Consul / Eureka |
| DeployUnit 表单 | 可选「注册中心设施」+ `registry_service_name` |
| ReleaseSession 详情 | `release_tag`、inject 预览、所属全链路发布链接 |
| **全链路发布** | `/release-programs/*` 列表 / 创建 / 成员矩阵工作台 |
| 发布会话 | `/release-sessions/*` 单服务工作台；网关「同步染色」 |

---

## 9. 实施顺序

| 步 | 内容 |
|----|------|
| D1 | `kind=service_registry` + catalog + 环境登记 UI |
| D2 | `RegistryBinding` + 创建/更新校验 + 环境内设施列表 API |
| D3 | ReleaseSession `release_tag` 生成 + deploy executor 注入标准 env |
| D4 | 按 provider 展开 Nacos / Consul / Eureka 连接 env + inject_preview |
| D5 | 文档 / 模板：Spring & Dubbo 示例 → [APPLICATION.md](./APPLICATION.md) |
| D6 | `DyeGroup` 多 lane 联动 + ReleaseSession inject_preview |
| D7 | 现行：`sync_gateway_tag` 向 serving route 注入 `x-release-tag`。目标：只由网关白名单规则盖标，见 [gateway/DESIGN.md](../gateway/DESIGN.md) §9 |

D1–D4 即可支撑 **单服务注册染色 + 应用全链路扩展**；D6 面向多微服务编排。

---

## 10. 评审检查

- [ ] `service_registry` 与镜像 `registry` 命名是否可接受  
- [ ] 环境内多套注册中心、应用自选，是否满足各团队现状  
- [ ] `MDEPLOY_RELEASE_TAG` 与会话绑定、ConfigBlock 优先级是否合理  
- [ ] 第一期不调 Nacos/Consul API 是否足够  
- [ ] 是否与现有 `deploy_config` 的 `provider=nacos`（配置中心）共用集群、不同 namespace  

---

## 11. 变更记录

| 日期 | 说明 |
|------|------|
| 2026-08 | P7：移除 `/dye_groups`、`dye_group_id` API 别名 |
| 2026-08 | P6：租户链路模板 CRUD |
| 2026-08 | P4：链路模板 catalog、任务/Program 互链、强制办结 UI |
| 2026-08 | P3：release_program_open 插件 + Pipeline 挂起/任务 output 关联 |
| 2026-08 | P2：sync_entry_gateway、order/phase、办结 verified 校验 |
| 2026-08 | P1：ReleaseProgram 模块 + 列表/详情/办结 UI；`/dye_groups` 兼容别名 |
| 2026-08 | D7：APISIX serving route 注入 x-release-tag（sync_gateway_tag） |
| 2026-08 | D5–D6：APPLICATION.md、DyeGroup API/UI、ReleaseSession inject_preview |
| 2026-08 | 初稿：service_registry 设施 + release_tag 注入 + 三 provider 支持；平台不代选注册中心 |
