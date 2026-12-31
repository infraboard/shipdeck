# 制品运行时暴露面关联设计（Proposal）

状态：设计提案 v1，未实施。

> **Review 1 结论：方向正确，但当前版本不是最优、不能直接实施。** 关键原因是 v1 把 `runtime.image` 当观测镜像，而现有 kube sync 取的是 Pod spec 第一个容器镜像；详细修正项见 [review.md](review.md)，实施前必须先修 P0/P1。

## 1. 目标与场景

安全事件（CVE / 恶意包 / 供应链风险）发生时，需要从一条制品记录或一个 digest 立即回答：

- 这个制品当前在哪些环境、哪些服务、哪些部署单元使用？
- 还有多少实例在运行？是否 ready、心跳是否新鲜？
- 哪些部署有外部入口（网关 / Host / 端口）？是否是活跃流量？
- 无法确定归属的实例有哪些？

对外提供只读「运行暴露面」查询；不把「上次部署记录」当成「当前运行实例」。

## 2. 当前数据现状（本地 MySQL 实测，2026-12-31）

- `mdeploy_service_instances` 169 行，其中 81 个 `running`。
- 81 个 running 实例的 `runtime.image` 只有 35 个带 `@sha256:`，46 个仅为 tag。
- 81 个 running 实例的 `service_deploy_id` 全部为空；`runtime.image_id` 全部为空。
- `mdeploy_deploy_units.workload_spec.artifact_id` 是**期望态**，不等于实例观测态。
- `mflow_app_artifacts.digest` 有索引；`ServiceInstance.runtime` 是 JSON，不能再作为按 digest 高频查询的索引入口。

结论：**不能默默假设每个实例都能精确归属到某条 artifact 记录**；设计必须把「精确匹配 / 标签推断 / 仅有期望 / 无法归属」分开呈现。

## 3. 核心决策

1. **规范关联键是制品 digest，不是 artifact_id，也不是 tag。**
   - 同一个 digest 可能对应多条 artifact 记录（不同环境/服务）。
   - artifact_id 用于 UI/路由，digest 用于跨源、跨环境关联。
2. **观测态优先，期望态只作低置信度补充。**
   - 当前运行的依据：`ServiceInstance.runtime.image` 里的 digest / tag 观测。
   - `deploy_unit.workload_spec.artifact_id` 和 `service_deploy.artifact_id` 不能单独证明实例当前运行该制品。
3. **第一版不建持久「artifact-instance 关联表」**，做只读聚合查询（read model）。
   - 运行态每分钟都可能变化，独立关联表容易过期；安全查询不能给过期答案。
   - 只增加**可从观测事实重算的规范字段与索引**，不复制另一份状态机。
4. 响应必须带 `confidence` / `match_basis` / `stale`，对 `unresolved` 显式计数，不能只返回“精确命中”的乐观数字。

## 4. 关联模型

```
Artifact (digest)
      │  精确：observed digest == artifact.digest
      ▼
ServiceInstance (deploy_unit_id, runtime.image, status, ready, heartbeat)
      │  deploy_unit_id
      ▼
DeployUnit (service, environment, lane, slot, exposure, traffic_binding)
      │  active traffic / exposure
      ▼
入口面（Gateway / Host / Path / Port)
```

补充：

- `ServiceDeploy.artifact_id` 可用于「最近部署历史 / 期望」；实例 `service_deploy_id` 当前数据为空，不能作为主关联路径。
- `runtime.artifact_ref` / `artifact_tag` 是同步时从 `deploy_unit.workload_spec` 抄来的期望字段，不是运行时观测，不能当作精确证据。

### 匹配等级

| confidence | 条件 | 安全展示 |
|---|---|---|
| exact | instance 运行镜像 digest == artifact.digest | 精确命中：计入当前暴露 |
| suspected | 只有 tag + service/environment 可唯一解析到该 artifact（或仓库+tag 唯一） | 疑似命中：提醒核查，不计入 exact 摘要 |
| desired_only | 只有 DeployUnit/ServiceDeploy 期望为 artifact，实例无 digest 证据 | 仅期望：不能当作运行事实证明 |
| unresolved | 实例存在但无法解析 image digest 或 tag 不唯一 | 必须单独显示「无法归属实例」，通常用镜像仓库确认 |

## 5. 查询口径

- `current running`：`status in (running, unhealthy)` 且有新鲜心跳；`ready` 单独展示，不因「未就绪」就排除在暴露面之外。
- `stale`：`heartbeat_at` 超过配置阈值（建议 5 分钟；具体常量放后端配置，响应回显 threshold）。
- 默认返回当前（不含 stopped/failed）；`include_inactive=true` 才带历史实例，用 `last_seen` 标注。
- `external entrypoint`：`DeployUnit.Exposure + TrafficBinding` 的有效网关入口，展示 host/path/ports，并区分 `active` 与 `configured but inactive`。这是「平台记录/声明」的暴露面，不宣称做了外网端口扫描。
- `summary` 同时给 `exact_deployments`、`exact_running_instances`、`ready_instances`、`live_entrypoints`、`stale_instances`、`unresolved_instances`。

## 6. API 契约（建议）

### 单制品

`GET /api/devops-server/v1/artifact/{id}/runtime-exposures?include_instances=true&include_inactive=false`

### 批量（CVE 命中多个 digest 时使用）

`POST /api/devops-server/v1/artifact/runtime-exposures/batch`

```json
{
  "artifact_ids": [],
  "digests": ["sha256:..."],
  "include_instances": true,
  "include_inactive": false,
  "environment_ids": []
}
```

`artifact_ids` 与 `digests` 二选一或取并集；范围受当前 namespace 与权限约束。避免前端逐个 artifact 调接口形成 N+1。

### 响应形状

```json
{
  "generated_at": "2026-12-31T10:00:00Z",
  "summary": {
    "exact_deployments": 3,
    "exact_running_instances": 12,
    "ready_instances": 11,
    "live_entrypoints": 2,
    "stale_instances": 1,
    "unresolved_instances": 4
  },
  "deployments": [
    {
      "service_id": "svc-1",
      "service_name": "order",
      "environment_id": "env-prod",
      "environment_name": "prod",
      "deploy_unit_id": "du-1",
      "slot_role": "stable",
      "desired_artifact_id": "art-123",
      "match": { "confidence": "exact", "basis": "observed_digest", "digest": "sha256:..." },
      "instances": [
        {
          "id": "inst-1",
          "status": "running",
          "ready": true,
          "node_name": "node-a",
          "pod_name": "order-6d5-abc",
          "address": "10.0.0.8",
          "heartbeat_at": "2026-12-31T09:59:40Z",
          "stale": false
        }
      ],
      "entrypoints": [
        {
          "scope": "external",
          "host": "order.example.com",
          "path": "/v1/orders",
          "protocol": "https",
          "active": true,
          "gateway_facility_id": "gw-1"
        }
      ]
    }
  ],
  "unresolved": [
    { "deploy_unit_id": "du-2", "reason": "image_tag_only", "instance_count": 4 }
  ],
  "truncated": false
}
```

## 7. 索引与取数（避免 N+1）

1. `ServiceInstance` 增加规范字段 `observed_digest varchar(128)`（从 `runtime.image` 解析，例：`sha256:<hex>`），建立 `(namespace, observed_digest, status)` 索引；在实例 upsert/sync 时写入，历史数据回填。无法解析就留空，不伪造 digest。
2. `QueryServiceInstanceRequest` 增加 `ObservedDigest` 过滤；主查询一条 SQL 取当前实例。
3. 用一组 `deploy_unit_ids IN (...)` 批量取部署单元（扩展已有 Query 的 ID 过滤，跟之前 `DeployUnitIds` 批量模式相同），不在循环里逐单元 Describe。
4. 以 `deploy_unit_id` 分组，挂实例；入口信息直接取部署单元的 `exposure` / `traffic_binding`（必要时批量取 gateway facility）。
5. 可选：`QueryDeployUnitRequest` 增加 `DesiredArtifactId` 用于「仅期望」候选；短时间无法加索引时，这个维度不作为主查询，只在详情扩展时补充。
6. 响应默认分页（`limit/cursor` 或 `limit/page`）；批量接口限制 digest 数量上限并返回 `truncated`。

## 8. 权限与审计

- 至少同时具备 artifact read、deploy read（如果复用了实例/部署读取范围）；按 token 的 namespace 与可见环境裁剪。
- 响应含节点、Pod IP、Host/入口，属于运行敏感信息；无部署读权限时仅返回汇总或 403，不返回明细。
- 记录审计事件 `artifact_exposure_queried`：actor、artifact/digest、范围、命中数量；不把完整实例列表写日志。

## 9. 前端落点

- 制品详情新增「运行暴露面」Tab：摘要卡（环境/部署/运行实例/外部入口/未解析数量）+ 按环境分组表。
- 展开行显示实例（状态、节点、Pod、心跳、是否 stale）；按精确/疑似/仅期望分组，未解析实例置顶提示；行内可跳转部署单元/实例详情。
- CVE 列表按 digest 批量查询（用 batch API），结果汇总为「受影响制品 → 暴露环境 → 入口」。
- 列表页默认只显示数量摘要，不默认展开所有实例（沿用惰性加载原则）。

## 10. 实施顺序（建议）

1. `observed_digest` 字段 + 解析/回填 + 索引；在本地测试数据核对 35 个 digest 实例能命中。
2. 读模型服务与查询 API（单条先做），测试 exact / suspected / desired_only / unresolved / stale；确认无 N+1。
3. 批量接口与摘要；权限、审计。
4. 前端详情 Tab 与 CVE 入口；最后做带 30 服务/多实例的本地性能验证。

> 注意：本地 81 个 running 实例中 46 个只有 tag、`service_deploy_id` 全空；这一步不做观测 digest 归一化的话，「当前运行」只能做低置信度猜测，不应展示成精确暴露面。
