# 部署单元（deploy_unit）

多态部署载体：`AppService × Environment × Platform/Kind`。

- 包名：`deployunit`
- 表：`mdeploy_deploy_units`
- 详见上级 [READMD.md](../READMD.md) 第 4 节
- **发布档案（标准/验证、蓝绿槽位、泳道）**：[DESIGN.md](../DESIGN.md) §3
- **设计完整性 Review**：[REVIEW.md](./REVIEW.md)

## 状态模型（正交双维）

| 字段 | 含义 | 取值 |
|------|------|------|
| `status` | **管理态**：是否允许运维/发布 | `active` / `disabled` / `deleting` |
| `phase` | **运行态**：对齐 K8s Deployment 统一抽象 | 见下表 |

创建默认：`status=active`，`phase=pending`（仅配置，未真正部署）。

### 运行态 `phase`

| 值 | 说明 | 行业对齐 |
|----|------|----------|
| `pending` | 待部署 | Missing / 未发布 |
| `deploying` | 部署中（升级/首次） | Progressing |
| `running` | 正常运行 | Available / Healthy |
| `rolling_back` | 回滚中 | Progressing (rollback) |
| `paused` | 发布暂停（门禁） | Paused |
| `degraded` | 降级运行（仍可服务未达期望） | Degraded |
| `failed` | 部署失败（基本不可用） | ReplicaFailure / Failed |
| `stopped` | 已停止：副本为 0，**Deployment 仍在** | Scaled to 0 |
| `released` | 已释放：**Deployment 已删除**；单元与部署记录保留 | Missing after delete |
| `suspended` | 已挂起（管理停用） | Suspended |
| `unknown` | 未知 | Unknown |

字典：`GET /deploy_unit/catalog`（`statuses` / `phases` / tooltips）。

标记已释放：`POST /deploy_unit/{id}/mark-released`（不删单元、不删部署记录）。历史别名 `scaled_down` 归一为 `stopped`。

## 操作记录（审计）

部署单元详情「操作记录」Tab：按 `label.deploy_unit_id` 聚合本单元相关变更（`GET /pipeline_events?deploy_unit_id=`）。

| 资源 | 主要事件类型 | 写入时机 |
|------|-------------|---------|
| 部署单元 | `deploy_unit.created/updated/deleted/phase_changed/released` | 创建/更新/删除/运行态回写/标记释放 |
| 应用配置 | `deploy_config.*` / `config_attachment.*` / `config_release.published` | 配置块关联、发布与回滚 |
| 部署记录 | `service_deploy.created/succeeded/failed/cancelled/rollback` | 发起/终态同步/取消/回滚 |
| 运行实例 | `service_instance.synced/updated/deleted` | 同步实例、状态更新、删除 |

事件落在业务 `namespace`（与 Job 等一致），查询时带 `deploy_unit_id` 即可，无需写 `namespace=system`。
