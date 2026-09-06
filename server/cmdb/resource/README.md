# 通用资源池（Resource）

多云资产的**统一抽象**与存储。本模块只提供资源的 **CRUD + 查询**；云厂商适配在「资源同步 Job」内完成，转换后调用本模块 API 录入。手动录入为兜底入口。

表：`cmdb_resources` / `cmdb_resource_labels` / `cmdb_resource_addresses` / `cmdb_resource_attrs` / `cmdb_resource_sync_policies`（以 GORM TableName 为准）。

## 第一原则：多云统一抽象

> 所有云厂商、各类产品，同步后都落成**同一种 Resource**；上层只认统一字段做检索与治理。  
> **不为每种云产品建独立表 / 独立 Go 类型树。**

| 统一概念 | 说明 | 示例 |
|----------|------|------|
| `vendor` | 云厂商（与 Environment Provider 对齐） | `tencent` / `aliyun` |
| `type` | **跨云资源类**（不是云产品名） | `vm` / `rds` / `redis` |
| `category` | 产品细分（仅展示与溯源，不建新表） | `lighthouse` / `cvm` / `ecs` |
| `external_id` | 云商侧实例 ID | `lhins-xxx` |
| `phase` | 运行态 | `running` / `stopped` |
| 地址 / 标签 | 可索引主路径（侧表） | 见下文 |

映射示例：

- 腾讯轻量 → `vendor=tencent, type=vm, category=lighthouse`
- 阿里 ECS → `vendor=aliyun, type=vm, category=ecs`

## 架构边界

```text
┌─ 录入入口 ─────────────────────────────────────┐
│  资源同步 Job（主流）    手动录入 API/UI（兜底）   │
└───────────┬─────────────────────┬──────────────┘
            │                     │
            ▼                     │
┌─ Job 内适配（不在 resource 包）─┐ │
│  拉云 → normalize 统一 DTO      │ │
└───────────┬─────────────────────┘ │
            │ 调用 Resource API      │
            ▼                        ▼
┌─ cmdb/resource（只做 CRUD + 查询）──────────────┐
│  API → Service → Resource + Label + Address + Attr │
└────────────────────────────────────────────────────┘
```

| 层级 | 职责 | 不负责 |
|------|------|--------|
| **cmdb/resource** | 统一模型 CRUD / 查询；Labels / Addresses / Attrs 侧表 | 云 SDK、拉云分页、厂商字段映射 |
| **资源同步 Job** | 拉云 → 适配成统一 DTO → **调 Resource API** upsert | 另建资源库、直连改库 |
| **手动录入** | 同套 API 补录 / 纠错 / 无同步源特例 | 替代同步成为主路径 |

要点：

1. 适配逻辑放在 `plugins/*_sync` 或同步 Job 步骤内，**不进** `resource` 包。
2. 同步与手动共用同一 API 契约；用 `source`：`sync` | `manual` 区分来源。
3. Upsert 建议键：`(environment_id, vendor, external_id)`，避免重复。
4. **禁止**同步 Job 绕过 API 直写库（会跳过校验与侧表双写）。

## 与 Facility / Environment 的边界

参见 [CMDB 总览](../READM.md)。

| 概念 | 是什么 | 不是什么 |
|------|--------|----------|
| **Environment** | 治理边界 | 不存实例清单细节 |
| **Facility** | 环境共享**接入点**（怎么连） | 不是 EC2/RDS 清单 |
| **Resource** | 可盘点**实例**（有什么） | 不是再登记一套设施 |

同步 Job 使用环境上的 `cloud_account_secret_id` 拉云，写入 Resource，**不写 Facility**。

## 三主路径检索

三条路径**同等一等**（不是「列主、标签辅」）：

| 主路径 | 典型问题 | 存储 |
|--------|----------|------|
| **通用列** | 环境 / 类型 / 厂商 / 状态 / 名称 | `Resource` 索引列 |
| **地址** | 按**任一** IP 反查（一资源多 IP） | `ResourceAddress` 侧表 |
| **标签** | 业务或云标签组合筛选 | `ResourceLabel` 侧表 |

厂商差异进 **Attrs**，只用于详情展示，**不作为列表筛选**。要筛的字段必须进通用列、Label 或 Address。  
Attrs **不落主表**（避免 JSON 膨胀与主行更新碰撞）：真源为 `ResourceAttr` 侧表，API 的 `attrs` 为读时装配的镜像。

### 通用列（跨云固定筛）

`environment_id`、`vendor`、`type`、`phase`、`name`（及 `namespace`、`category` 等按需）。

### 多 IP（地址主路径，对象化特化模型）

IP 是资源搜索的**特化模型**，用对象承载以便横向扩展（地址族、主地址等），而不是裸 `[]string`。

```go
type IPAddress struct {
  Address string         // 10.0.4.9 / 2402:4e00::1
  Family  ADDRESS_FAMILY // ipv4 | ipv6
  Scope   ADDRESS_SCOPE  // private | public
  Primary bool           // 列表摘要优先
}
```

一资源可有多个地址：

- **真源**：`ResourceAddress` 每 IP 一行，字段与 `IPAddress` 对齐（`address` / `family` / `scope` / `primary`）  
  - `UNIQUE(resource_id, address, scope)`；`INDEX(address)`、`INDEX(family)`  
- **镜像**：`Status.addresses []IPAddress`（仅展示；`primary` 或同 scope 首条作摘要）  
- 查询：`ip=...` 精确匹配任一地址；可选 `ip_scope`、`ip_family`  
- **禁止**：用 `labels` map 存多 IP；禁止只存「主 IP」当唯一真源

同步 / 写入时：收集全部地址并探测 family → 重建 Address 行 → 回写 `addresses` 镜像。

### 标签（标签主路径）

- **读镜像**：`Resource.labels` `map[string]string`（详情 / 列表展示）  
- **查真源**：`ResourceLabel` `(resource_id, key, value)`，带索引  
- 写入双写：更新 labels 后重建该资源的 Label 行  
- 查询：多个 `key=value` 为 AND，与列条件求交  

**Label vs Attr**：

| 进 Label（要筛） | 进 Attr（不筛） |
|------------------|-----------------|
| 业务归属、成本中心、规范化云 tags | BlueprintId、BundleId、磁盘明细、锁定原文 |

Label key 约定：小写 + `_` / `.`（如 `app`、`owner`、`cloud.tag.xxx`）；单资源建议 ≤64 条。  
Attr：真源 `cmdb_resource_attrs`（`resource_id`+`key` 唯一）；写入整表替换侧表；单资源 ≤128 条；**禁止**再写主表 `attrs` JSON 列。

## 分配（Allocation）

资源先落在 **环境库存池**，再分配到 **至多一个空间**；空间管理员可做二次分配。

```text
同步/手动录入 → Environment 库存
                    ↓ 自动 / 手动分配
              单一 Namespace 归属
                    ↓ 二次分配
         shared（公用）| exclusive（应用独占）
```

| 层级 | 含义 | 字段 |
|------|------|------|
| 环境库存 | upsert 键不变 | `environment_id` |
| 空间分配 | 空=`namespace` 未分配；一资源一空间 | `namespace` + `alloc_mode` |
| 二次分配 | 空间内公用或应用独占 | `usage` + `application_id` |

### 自动分配（优先级）

1. **标准标签**：`labels.namespace=<空间编码>` → `alloc_mode=auto`
2. **空间 SyncPolicy**：每空间一组 `match_labels`（如 `product_line=a`），**组内 OR**；唯一命中 → `auto`
3. **冲突**：≥2 空间同时候选且无标准标签 → `alloc_mode=conflict`，`namespace=""`，`alloc_message` 记候选；不自动写入
4. **未命中**：`alloc_mode=none`，留在环境池

**手动优先**：`alloc_mode=manual` 时，同步 Upsert **不覆盖**归属；解除后才可 `reallocate`。

触发：Create / Upsert / Update（labels 变更后）自动重算；也可 `PUT /{id}/reallocate`。

### 手动分配与二次分配

| 操作 | API | 说明 |
|------|-----|------|
| 手动分配 | `PUT /{id}/assign` | 指定 `namespace`，`alloc_mode=manual` |
| 取消分配 | `PUT /{id}/unassign` | 回环境池 |
| 二次分配 | `PUT /{id}/usage` | `shared` 或 `exclusive`+`application_id`（应用须属本空间） |
| 同步策略 | `GET/PUT /sync_policy` | 当前空间的自动匹配标签 |

应用独占时冗余 `application_name`，并镜像标签 `app=<应用名>`。

### 分配相关枚举

- `ALLOC_MODE`：`none` / `auto` / `manual` / `conflict`
- `USAGE_MODE`：`shared` / `exclusive`
- 标准标签键：`namespace`、`app`

## 模型分层

| 分层 | 内容 |
|------|------|
| **Meta** | `id`（优先云商 UUID，否则平台生成）、`external_id`、`environment_id`、`source`、同步凭证/时间、软删 |
| **Spec** | `vendor`、`type`、`category`、地域、名称、描述、云侧创建/过期；计费/续费为统一枚举（`prepaid|postpaid` / `auto|manual|none`）；`labels` 镜像；`attrs` 仅 API 镜像 |
| **Status** | 统一状态见下「跨云状态抽象」；`message` 可含云商原文；`addresses` 展示镜像 |
| **Allocation** | `namespace`（已分配空间，空=未分配）、`alloc_mode`、二次分配 `usage`/`application_*` |
| **ResourceLabel** | 标签索引行 |
| **ResourceAddress** | IP 索引行 |
| **ResourceAttr** | 动态属性行（厂商差异真源） |
| **NamespaceSyncPolicy** | 空间自动同步标签策略（OR） |

复杂度护栏：

- 一张 Resource + Label / Address / Attr 侧表；不为每云产品建表  
- 不做任意 Attr 的动态 SQL 筛选  
- 不做「每个 IP 一条 label」  
- Attrs 禁止落主表 JSON，避免主行碰撞

## 跨云状态抽象

上层（列表筛选、告警、编排）**只认统一枚举**，禁止按云商原串分支。  
同步插件负责：`云商细态 → 统一枚举`；服务端 `Normalize*` 再挡一道（未识别 → `unknown`）。  
`Status.message` / `attrs` 可保留云商原文，仅供展示与排障。

权威定义：[status.go](./status.go) / [enum.go](./enum.go)；展示字典：[catalog.go](./catalog.go) → `GET /catalog`。  
前端通过 `ensureResourceCatalog()` 拉取，**勿再维护一份本地 OPTIONS 常量**。

| 维度 | 统一取值 | 说明 |
|------|----------|------|
| `phase` | pending / starting / running / stopping / stopped / rebooting / failed / terminating / deleted / freezing / rescue / unknown | 运行生命周期 |
| `restrict_state` | normal / network_restrict / unknown | 限制/封禁 |
| `charge_type` | prepaid / postpaid / unknown | 计费 |
| `renew_flag` | auto / manual / none / unknown | 续费策略 |

示例（腾讯轻量）：`RUNNING→running`，`PREPAID→prepaid`，`NOTIFY_AND_MANUAL_RENEW→manual`，`NETWORK_RESTRICT→network_restrict`。

## 枚举摘要

见 [enum.go](./enum.go) / [status.go](./status.go)：

- `VENDOR`：与环境 Provider 对齐（`tencent` / `aliyun` / …）  
- `TYPE`：跨云类（`vm` / `rds` / `redis` / …）  
- `PHASE` / `RESTRICT` / `CHARGE_TYPE` / `RENEW_FLAG`：跨云状态（上表）  
- `SOURCE`：`sync` | `manual`  
- `ALLOC_MODE` / `USAGE_MODE` / `ADDRESS_*`  
- `category`：产品细分字符串（如 `lighthouse`）  

## 查询组合约定

1. 列条件过滤 Resource  
2. `ip` / 可选 `ip_scope` / `ip_family` → Address 得 id 集  
3. `labels[k]=v` → Label 得 id 集（多组 AND）  
4. 各路径 id 集求交 → 分页加载 Resource（附带 labels / ips 镜像）

## HTTP API

前缀：`/api/devops-server/v1/resource`（鉴权：读 `ROLE_USER`，写 `ROLE_ADMIN`；`RequiredAPI` 标注的接口额外对 API Token/API Key 开放；PAT 按用户会话鉴权，无需该标记）

| 方法 | 说明 |
|------|------|
| GET `/` | 列表；默认按当前空间可见环境分页查全部；可筛 `environment_id` / `namespace` / `ip` / `labels` / `alloc_mode`/`usage` |
| GET `/catalog` | 资源字典（厂商/类型/phase/计费续费等；前端筛选项唯一数据源） |
| GET `/{id}` | 详情（默认不含 attrs；`include_attrs=true` 可附带） |
| GET `/{id}/attrs` | 动态属性（侧表独立加载，供详情 Tab 懒加载） |
| POST `/` | 创建（写入后自动分配） |
| PUT `/upsert` | upsert（同步主流；manual 分配不被覆盖） |
| PUT `/sync_policy` | 配置当前空间自动同步标签 |
| GET `/sync_policy` | 读取当前空间同步策略 |
| PUT `/{id}/assign` | 手动分配到空间 |
| PUT `/{id}/unassign` | 取消分配 |
| PUT `/{id}/usage` | 二次分配 |
| PUT `/{id}/reallocate` | 重算自动分配（跳过 manual） |
| POST `/{id}/sync` | **单资源精准同步**：调用 `plugins/tencent_sync/lighthouse/sync.Run`（与 Docker Job 同一套逻辑）；云侧不存在 → `phase=deleted`；云 API 失败不改状态 |
| PUT `/{id}` | 更新（labels / addresses 整表替换） |
| DELETE `/{id}` | 默认软删；`soft=false` 硬删并清理侧表 |

### 单资源同步约定

1. **只维护一套适配**：`server/plugins/tencent_sync/lighthouse/sync`；Docker Job 与 `POST /{id}/sync` 都走 `sync.Run`，仅 Upserter 不同（HTTP vs 进程内 Upsert）。
2. 凭证：`Resource.credential_id` 优先，否则环境 `cloud_account_secret_id`。
3. Region：资源 `region`，否则环境 `region`。
4. 仅当云 API **成功**且指定 `external_id` 未返回时标记 `deleted`；API 失败只报错。

## 相关文档

- [CMDB 总览](../READM.md)
- [环境](../environment/README.md)
- [公共设施](../facility/README.md)
- 腾讯轻量同步参考（适配侧）：[plugins/tencent_sync/lighthouse](../../plugins/tencent_sync/lighthouse/README.md)
