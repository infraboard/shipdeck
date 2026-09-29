# 环境公共设施

登记某套环境下的**公共设施**（DNS、**Kubernetes**、**流量网关**、跳板机、监控、公共库 / 缓存 / MQ 等），独立表 `cmdb_facilities`。

## 产品契约（必读）

**公共设施 = 环境级共享接入点（可发现 + 可选用），不是资源清单。**

| 能力 | 说明 |
|------|------|
| 目录 | 公示地址、控制台、说明、建设完整度 |
| 运行 | 可被 DeployUnit **显式引用**（`facility_ref` / `facility_pool`） |
| 同步源 | kubernetes 等设施可作为通道拉回 **Workload** 等；**云资源**经带 `kind=cloud_account` 的 [Secret](../../flow/secret/README.md) 拉取 |
| 凭证 | `credential_secret_id` → Secret 管理；平台不存明文 |

> **不要把云商账号塞进 Facility。** 云账号 = 打了 `cloud_account` 标签的 Secret。

环境（Environment）只做治理边界，**永不保存** apiserver / 运行凭证。

## 产品用词

| 概念 | 产品文案 | 说明 |
|------|----------|------|
| 本模块实体 | **公共设施** | 环境共享接入点；业务自建不算 |
| 环境表单区块 | **运行平台** | provider / region / zone / VPC |
| API / 代码 | `facility` | 模块名不变 |

## Kubernetes（可多套）

```text
Environment（prod）
  ├── Facility name=prod-k8s-a  kind=kubernetes  pool=prod-default
  └── Facility name=prod-k8s-b  kind=kubernetes  pool=prod-default

DeployUnit.Target
  ├── facility_ref   钉死某一设施（可选）
  └── facility_pool  同构池内任选（生产推荐）
```

生产约束（激活生产环境 / 生产环境 K8s 部署时**仅提示**，不阻断）：

- 建议 ≥2 套可用 `kind=kubernetes` 设施
- 建议至少一个 `pool` 覆盖 ≥2 套

解析 API：`facility.PickFacility` / `ResolveFacilityAccess` / `AssessProductionKubernetes`。

## 流量网关

与 Kubernetes 同级：`kind=gateway`，凭证挂 `credential_secret_id`（APISIX Admin Key）。  
**默认每环境一套公共网关**（`share_mode=shared`）；需要隔离时可登记 `share_mode=namespace` 空间独占网关。

切流仍在发布会话；**路由总览**走独立「网关管理」：[mdeploy/gateway/DESIGN.md](../../mdeploy/gateway/DESIGN.md)。本模块只负责接入点登记，不调 Admin 改权重。

解析：`facility.PickGateway` / `ResolveGatewayAccess`。

**服务注册中心（规划）**：`kind=service_registry`（Nacos / Consul / Eureka），与镜像仓库 `kind=registry` 区分；应用自选，平台只做部署染色注入 — 见 [mdeploy/discovery/DESIGN.md](../../mdeploy/discovery/DESIGN.md)。

## 建设完整度

| 类别 | kind | 计入完整度 |
|------|------|------------|
| 推荐 | `kubernetes` / `gateway` / `dns`（平台 DNS API 接入，Zone/RR 见 [域名管理](../domain/DESIGN.md)） / `jump_server` / `monitor` / `registry` / `log` / `secret_store` | 是（≥1） |
| 可选 | `database` / `cache` / `mq` / `artifact` / `ci` / **`object_storage`** | 否 |
| 其他 | `other` | 否 |

**对象存储（MinIO / S3）**：环境级通用 blob（CI 报告、后期静态站与包分发）。定位、预签名、与制品证据衔接见 [OBJECT_STORAGE_DESIGN.md](./OBJECT_STORAGE_DESIGN.md)。镜像仍用 `kind=registry`。

## 核心字段

| 分组 | 字段 |
|------|------|
| 归属 | `environment_id` / `namespace` |
| 分类 | `kind` / `name` / `provider` / `status` / `criticality` / `enabled` / `labels` |
| 接入 | `protocol` / `host` / `port` / `address` / `console_url` / `docs_url` / `usage_guide` / `note` |
| 网络 | `region` / `zone` / `network_zone` / `vpc_id` |
| 访问 | `auth_type` / `credential_secret_id`（Secret） / `access_level` / **`pool`** |
| 责任 | `owners` / `owner_team` / `support_channel` |
| 运维 | `healthcheck_url` / `maintenance_window` / `version` / `sort_order` |

`Environment.cluster_refs` 为 kubernetes 设施 Id **派生索引**（设施 CRUD 时回写），勿手改。

## HTTP API

前缀：`/api/devops-server/v1/facility`

| 方法 | 路径 | 说明 |
|------|------|------|
| GET | `/` | 列表（`environment_id`；可按 `kind` / `pool`） |
| GET | `/{id}` | 详情 |
| POST | `/` | 创建 |
| PUT | `/{id}` | 更新 |
| DELETE | `/{id}` | 删除 |
