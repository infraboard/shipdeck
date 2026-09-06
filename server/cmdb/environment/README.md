# 环境管理

CMDB 环境（Environment）是部署与发布的**逻辑上下文**（治理：可见性、审批、生命周期）。

**不直接绑定运行面**：K8s / 跳板 / 监控等登记为 [公共设施](../facility/README.md)；凭证走 Secret。

**生命周期状态机（必读）**：[LIFECYCLE.md](./LIFECYCLE.md)

## 核心概念

| 字段 | 说明 |
|------|------|
| `description` | **环境公告**（Markdown） |
| `type` | `dev` / `test` / `staging` / `pre` / `prod` / `dr`（生命周期阶段） |
| `purpose` | 类型下的用途细分；空视为 `general`。例：`test` → `business`（业务测试）/ `loadtest`（压测）；选项见 `GET /catalog` 的 `purposes`（`group` 对齐 type） |
| `provider` | 运行平台概括（≠ 单集群） |
| `status` | `setup` → `active` → `sunsetting` → `retired` → `archived` |
| `visibility` / `visible_namespaces` | 公共 / 私有白名单 |
| `is_production` / `require_approval` | 发布治理；生产环境 Kubernetes 设施 ≥2 同 pool 为**建议**（页面提示，不阻断） |
| `account_id` | 云账号 / 项目明文标识 |
| `cloud_account_secret_id` | 云商账号凭证 → Secret（`secret_kind=cloud_account`） |
| `cluster_refs` | kubernetes 设施 Id **派生索引**（只读展示） |
| `api_endpoint` / `credential_secret_id` | **已废弃且写路径清空**（旧 K8s 入口）；勿使用 |

凭证约定：

- **云商账号** → 环境「运行平台」关联 Secret（`cloud_account_secret_id`）
- **K8s 等运行凭证** → 挂在公共设施的 `credential_secret_id`

资产同步入口：环境详情「资产同步」Tab——经通道拉取 **资源**（EC2/RDS/SaaS/Workload），通道本身不是同步产物。

## HTTP API

前缀：`/api/devops-server/v1/environment`

鉴权：读接口（列表/详情）`RequiredAPI(ROLE_USER)`，对 **API Token** 开放（同步插件解析环境编码）；写接口仍仅会话/PAT + `ROLE_ADMIN`。

| 方法 | 路径 | 说明 |
|------|------|------|
| GET | `/` | 列表（开放 API Token） |
| GET | `/{id}` | 详情 / 按编码查询（开放 API Token） |
| POST | `/` | 创建（初始 `setup`） |
| PUT | `/{id}` | 更新（状态转移受 LIFECYCLE 约束） |
| DELETE | `/{id}` | 删除 |
