# 制品运行时暴露面关联设计（v2，Review 后修订）

状态：设计 v2.1（Review 2/3 通过），**已实施并完成本地验收（2026-12-31）**。
review 记录：[review.md](review.md)

延伸：CVE / SBOM 组件 → 暴露面联动查询见 [artifact-security-impact](../artifact-security-impact/01-overview-design.md)。
详细设计：[detailed-design.md](detailed-design.md)
实施计划：[implementation-plan.md](implementation-plan.md)

## 1. 目标与边界

安全事件（CVE / 恶意包 / 供应链风险）发生时，从制品记录或 digest 立即回答：

- 哪些环境、服务、部署单元正在运行该制品？
- 有多少实例在运行、ready、最后一次观测是什么时候？
- 哪些入口是配置的、哪些流量绑定是 active 的？
- 哪些实例归属不确定或缺少观测，不能给出确定答案？

**只读聚合查询**，不新建「制品-实例」持久关联表；不把期望部署当作实际运行。
「参考当前代码模型的合理最优」：不引入图数据库/额外搜索引擎，使用规范观测字段 + 索引 + 批量 IN。

**v1 适用范围**：`artifact.type=image` 且 `ServiceInstance.kind=pod` 的容器实例。

- `package` / `binary` / `chart` / `other` 制品、VM / process / cloud_resource 实例：不套用本关联规则；接口应显式返回 `unsupported`，不能返回空数组伪装成「无暴露」。
- `artifact.digest` 为空时返回 400/422（无法按内容定位）；不退回只按 tag 查询。
- tag-only 镜像只能进入 suspected / unresolved，不可被当作 exact。
- 多容器中的 init/ephemeral 容器：子表保存 `container_type`，默认 running/app 摘要只统计当前容器状态；如未来要覆盖其生命周期，另行扩展语义。

非目标：端口扫描、实时外网可达性探测、全量 CMDB 拓扑、历史时间点完整快照（后续可从部署记录扩展）。

## 1.1 制品 ID 和 digest 各自承担什么（回应“用制品 ID 关联不好吗”）

**没有不用制品概念。** 系统里的 `AppArtifact`（`mflow_app_artifacts`）就是制品版本记录，`artifact_id` 是它的主键；
本设计的单制品接口路径、期望态绑定、详情跳转都用 `artifact_id`。但“当前运行”的关联还需要 `digest`：

- `AppArtifact` 带 `service_id` 与 `environment_id`，是**环境内的制品版本记录**。跨环境晋升不重新构建，同一 Digest
  会存在多条 artifact 记录、多个 artifact_id。本地数据 135 条 artifact 记录只有 86 个 distinct digest，
  多条 digest 分别出现在 3 个环境记录中。
- 只用 `WHERE artifact_id = :id` 查暴露面，只能找到“这条环境记录”的部署；安全事件的输入通常是一个受影响
  digest，会漏掉其他环境的同内容副本。
- 实例观测只知道运行镜像/镜像 digest，不可能天然带有平台的 artifact_id；同一 digest 还可能对应多个 artifact_id。

因此设计分工是：

| 用途 | 键 |
|---|---|
| 制品页面、接口路径、期望态 `workload_spec.artifact_id` | **artifact_id** |
| 跨环境/跨记录识别“同一份内容”及实例观测关联 | **digest** |
| 查询结果的制品链接 | 每个 deployment 返回 `matched_artifact_ids` / `related_artifact_ids`，保留各环境版本链接 |
| exact 的判定 | 观测 digest == artifact.digest；再据此解析/回填对应 artifact_id（可多个） |

结论：**artifact_id 是主展示与期望态引用，digest 是跨环境内容同一性及实际观测的关联键**；两者并存，不是替代关系。
如果只按 artifact_id 关联，会把同一 Digest 的多条环境记录拆成互不相关的制品，暴露面会漏报。

## 2. 前提：什么是真正的运行观测（Review 1 P0 修正）

v1 曾把 `ServiceInstance.runtime.image` 当观测；复核代码后无效：

- `server/pkg/kube/client.go:269` 的 `mapPod` 取 `item.Spec.Containers[0].Image` —— 这是 **Pod spec 期望**。
- `k8s_sync.go:56-57` 把 `pod.Image` 写入 `runtime.image`，并把 `unit.WorkloadSpec.ArtifactRef/Tag` 抄进 runtime 字段，都是期望态。
- 本地 81 个 running 实例只有 35 个 `runtime.image` 带 digest；`image_id` 全 null；`heartbeat_at` 全 null（HeartbeatAt 只有 setter，k8s sync 从未写入）。
- `service_deploy_id` 全空，不能用 ServiceDeploy 作为主关联。

### 观测层改造

1. 扩展 `kube.Pod` 的映射：从 `status.containerStatuses`（含 sidecar；可选 `initContainerStatuses`）读 **`image` + `imageID`**，不再用 spec 第一个容器作为观测。
2. 每次 `SyncServiceInstances` 为实例写入 `observed_at`（新的字段，例如 `ServiceInstanceStatus.ObservedAt`）。
    freshness 使用 `observed_at`；没有观测值就标 `unknown/stale`，**不能把 `heartbeat_at` 当作已填充字段**。
3. 观测镜像以 `service_instance_images` 子表保存（见 §3）；一个 Pod 多个容器时各自一行。

## 3. 数据模型（推荐落地）

### 3.1 新增 `service_instance_images` 观测子表

```
mdeploy_service_instance_images
  id
  namespace
  service_instance_id
  container_name
  container_type          # app | init | ephemeral
  image                   # containerStatuses[].image 原值
  image_id                # containerStatuses[].imageID 原值
  observed_digest         # 规范化的 sha256:<hex>；解析不了为 NULL
  observed_at
  UNIQUE(service_instance_id, container_name, container_type)
  INDEX(namespace, observed_digest)
  INDEX(service_instance_id)
```

- 为什么用子表而不是给 ServiceInstance 加一个 `observed_digest`：一个 Pod 可以有多个 container（含 sidecar）；单字段会漏报。现有 `ServiceInstance` 是 Pod 级，`INSTANCE_KIND_CONTAINER` 语义没有用于 k8s 同步，不应靠新增 container 级 instance 改变既有实例计数。
- 每次同步以 `containerStatuses` 为准做 upsert；消失的容器行删除或标记 `observed_at` 旧值（推荐同事务替换该 instance 的观测行）。raw `image/image_id` 保留用于审计与重新归一化。
- 规范化只做可证明的解析：解析 `@sha256:<64hex>`、`docker-pullable://repo@sha256:...`、合法的 `sha256:` 字符串；不是 `sha256` 的格式留 NULL，不猜测哈希算法。
- `imageID` 可能是 config/image ID 而非 manifest digest：**只有与 `artifact.digest` 完全相等才算 exact**；否则留 unresolved/suspected。

### 3.2 `ServiceInstanceStatus` 增加 `observed_at`

- 由 k8s sync 每次 upsert 写入；不依赖 `HeartbeatAt`、不依赖 GORM `update_at` 当心跳。
- 回填历史：**不从 spec image 回填 observed_digest**。上线后需一次全量 sync 才能获得观测覆盖；在 sync 前显示「未观测」，允许用旧的 `runtime.image` 做低置信度 `desired_only` 候选，不冒充 exact。

### 3.3 入口面

- `DeployUnit.Exposure` 是**声明**；`TrafficBinding.IsActive` 是平台流量绑定状态；平台尚未对外部真实可达性做探测。
- 响应分两组：`declared_entrypoints`（ExposureSpec 的 host/path/ports/url）与 `active_entrypoints`（TrafficBinding active 且 exposure enabled 的记录），每项附 `evidence` 和 `reachability: "unverified"`。
- 不使用 `live_entrypoints` 这种暗示实时验证的词。

## 4. 匹配置信度

| confidence | 条件 | 处理 |
|---|---|---|
| exact | 任一 observed container 的 normalized digest == artifact.digest | 计入当前暴露 |
| suspected | observed image 的 repository+tag + 服务/环境可唯一映射 artifact；或 tag-only 且没有 digest | 单列，不混入 exact 计数 |
| desired_only | 只有 DeployUnit/ServiceDeploy/spec image 期望该 artifact，无 observed digest | 仅期望，不能宣称运行事实 |
| unresolved | 实例在运行但没有可用的观测镜像/无法解析/匹配不唯一 | 必须计数并展示 |

- `GET /artifact/{id}/runtime-exposures` 先用该 artifact 的 digest，查同 namespace 下所有同 digest 的 artifact 记录，返回 `related_artifact_ids`；摘要按 deploy_unit/digest 去重，不重复计数。
- 同一个 digest 的其他记录、跨环境运行都算该 digest 的暴露；artifact_id 只是入口。

## 5. 查询口径

- `current live`：`ServiceInstance.Status ∈ (running, unhealthy)` 且 `observed_at` 在阈值内（建议默认 5 分钟，配置可调，响应回显阈值）。`ready` 单独展示；未 ready 不能自动排除。
- `stale`：有实例但 `observed_at` 超过阈值或为空。把 `stale` 和 `no_observation` 分开计数。
- 历史：`include_inactive=true` 才返回 stopped/failed，并附 `last_observed_at`。
- `summary`：`exact_deployments`、`exact_running_instances`、`ready_instances`、`active_entrypoints`、`stale_instances`、`unresolved_instances`、`coverage`（有观测的实例数 / 总实例数、最近一次同步时间）。
- include_instances 默认 false，按需展开；大结果用分页/last_cursor，`truncated`。

## 6. API（建议）

单制品：

```http
GET /api/devops-server/v1/artifact/{id}/runtime-exposures?include_instances=false&include_inactive=false
```

批量（CVE/供应链事件按多个 digest 查询）：

```http
POST /api/devops-server/v1/artifact/runtime-exposures/batch
{
  "artifact_ids": [],
  "digests": ["sha256:..."],
  "environment_ids": [],
  "include_instances": false,
  "include_inactive": false,
  "page_number": 1,
  "page_size": 50
}
```

两个输入二选一或并集；`digests` 设置上限（如 200），超过返回 400。

单条 GET 与 batch 都返回 `QueryResponse` 信封：

```json
{
  "generated_at": "2026-12-31T10:00:00Z",
  "items": [{
    "digest": "sha256:...",
    "related_artifact_ids": ["art-1", "art-2"],
    "summary": {
      "exact_deployments": 3, "exact_running_instances": 12, "ready_instances": 11,
      "active_entrypoints": 2, "stale_instances": 1, "unresolved_instances": 4,
      "coverage": {"observed_instances": 12, "total_instances": 16, "last_observed_at": "..."}
    },
    "deployments": [{
      "service_id": "svc-1", "service_name": "order",
      "environment_id": "env-prod", "environment_name": "prod",
      "deploy_unit_id": "du-1", "slot_role": "stable",
      "desired_artifact_id": "art-1",
      "matched_artifact_ids": ["art-1"],
      "match": {"confidence": "exact", "basis": "observed_digest", "digest": "sha256:..."},
      "instance_count": 1, "ready_instance_count": 1,
      "instances": [{
        "id": "inst-1", "status": "running", "ready": true,
        "node_name": "node-a", "pod_name": "order-6d5-abc", "address": "10.0.0.8",
        "observed_at": "...", "stale": false,
        "images": [{"container": "app", "image": "...", "image_id": "...", "observed_digest": "sha256:..."}]
      }],
      "entrypoints": {
        "declared": [{"scope": "external", "host": "...", "path": "...", "protocol": "https", "ports": [443]}],
        "active": [{"host": "...", "path": "...", "gateway_facility_id": "...", "evidence": "traffic_binding", "reachability": "unverified"}]
      }
    }],
    "unresolved": [{"deploy_unit_id": "du-2", "reason": "no_container_status_image", "instance_count": 4}],
    "page_number": 1, "page_size": 50, "total_deployments": 1, "truncated": false
  }]
}
```

`include_instances=false`（默认）时 `deployments[].instances` 不返回，`instance_count` 仍有值；单条 GET 的 `items` 长度为 1。
batch 的每个 digest 各自分页（`page_number/page_size`）；页内 `total_deployments` 不受当前页限制。

## 7. 取数与性能（避免 N+1）

1. `service_instance_images` 索引 `(namespace, observed_digest)`；一次查询拿到所有命中实例及 image 行（join `service_instances` 过滤 running/stale）。
2. 用命中的 `instance_id` 批量取 `service_instances`；用 `deploy_unit_ids IN (...)` 批量取部署单元；用 `service_ids IN` 批量取名称/环境元数据（或使用已有缓存）。
3. 部署单元的 `exposure` / `traffic_binding` 直接随批量结果返回；必要时再按唯一 gateway facility id 批量取网关摘要，绝不逐实例查。
4. 批量/单接口都不在循环里 `Describe*`；查询只做 read-only，不写关联表。
5. 不做长期缓存；同一请求内只做请求级 memo。短 TTL（≤10s）仅当将来压测证明必要再引入，并必须随响应回显 observed_at。
6. `QueryDeployUnitRequest` 增加 `DeployUnitIds` 批量过滤（同之前 ServiceDeploy 的批量模式）；`QueryServiceInstanceRequest` 增加 `InstanceIds`（或由读模型内部批量查 `service_instance_images` 后 join）。

## 8. 权限、审计与安全

- 专用权限：建议 `mdeploy.artifact_exposure:read`；或在 handler 明确组合 `PermFlowArtifactRead` + 部署/实例读权限。仅有 artifact read 不应自动看到节点、Pod IP、入口 host。
- 结果按 token 当前 namespace 与可见环境过滤；跨 namespace 查询仅在明确授权/管理员角色允许。
- 审计事件 `artifact_exposure_queried`：actor、artifact/digest、过滤条件、命中数量、耗时；不记录完整实例列表。
- 响应中的 Pod IP/节点/入口 host 属于运行敏感信息；按权限层级决定是否脱敏/省略。

## 9. 前端

- 制品详情新增「运行暴露面」Tab：
  - 摘要：环境数、部署数、运行实例数、ready 数、active 入口数、stale/unresolved 数、观测覆盖率
  - 按环境/服务分组的部署行；默认只显示部署行，实例明细点击展开（按需加载）
  - exact / suspected / desired_only / unresolved 分组；unresolved 置顶警告
  - 入口区分 declared / active，明确可见性未探测
  - 支持跳转部署单元/实例/发布单
- CVE/安全事件页：按 digest 批量查询摘要，展开「受影响服务 → 环境 → active 入口」。
- 列表页只展示摘要徽标，不默认加载实例明细。

## 10. 实施顺序与验收

1. 观测源改造：`kube.Pod` 增加 containerStatuses image/imageID 观测；`ServiceInstanceStatus.ObservedAt`；`service_instance_images` 表/索引；同步写入与容器消失清理。**异常/无法解析要留空**。
2. 读模型 API（单条）与匹配规则；单测覆盖：image digest、imageID digest、多容器、tag-only、空观测、stale、同 digest 多 artifact、权限范围。
3. 批量 API + 分页 + 降级；本地用多服务/多实例 fixture 验证查询次数不随服务数线性增长（批量 IN）。
4. 前端 Tab/CVE 入口；验收要求：精确命中可回溯到具体 container 的 observed imageID/observed_at，未观测数量可见，不能伪造 exact。

## 11. 备选方案与取舍

- ❌ 静态 `artifact_instances` 物化表：运行变化、过期会误导安全响应；只读聚合更简单。
- ❌ 只查 DeployUnit/ServiceDeploy 的 artifact_id：这是期望/历史，不是当前运行。
- ❌ ServiceInstance 单个 `observed_digest`：会漏 sidecar；改用 per-container 子表。
- ❌ 给 tag 猜 digest：只有唯一、可验证解析才标 suspected，否则 unresolved。
- ✅ digest 规范键 + 观测子表 + 请求级批量 + 证据分级。

## 12. Review 状态

- Review 1：发现 P0「runtime.image 是 spec 期望」、multi-container 盲区、heartbeat 不可用、入口词过强、权限不明确（见 review.md）。
- v2：上述均已修订；不再把 spec image 当 observed；新增子表、observed_at、declared/active、权限与覆盖口径。
- Review 2：逐项复核通过，无未决设计阻断项；见 review.md。
- 结论：**v2 结构自洽，可作为实现基线**；实施前请同步实现 §10 的观测源改造（没有这一步，exact 仍不可信）。
