# 制品运行时暴露面详细设计

版本：v1.0（对应 proposal v2.1）
状态：可进入实施计划
相关：[README.md](README.md)、[review.md](review.md)

## 1. 设计约束

- 只读聚合；不建持久 artifact↔instance 关系表，不修改现有实例分页/类型语义。
- 规范关联键：`artifact.digest`（`sha256:<hex>`，大小写归一为小写）。
- 观测事实只来自 kubelet `containerStatuses`；Pod spec / WorkloadSpec / ServiceDeploy 只作期望态。
- `artifact.type != image`、`ServiceInstance.kind != pod`、artifact digest 为空：显式返回不支持/参数错误，不返回空成功。
- 所有跨表访问用请求内批量查询，不逐实例/逐单元 Describe；读接口不写业务数据（审计事件除外）。
- 业务错误用 `exception.NewBadRequest/NotFound`；不新增错误码。接口返回专用权限要求。

## 2. 观测模型

### 2.1 新表 `mdeploy_service_instance_images`

| 字段 | 类型 | 说明 |
|---|---|---|
| id | varchar(64) PK | 新行 ID |
| create_at/update_at | datetime | 现有 gorm 约定 |
| namespace | varchar(100) index | 与实例同空间 |
| service_instance_id | varchar(64) index | 指向 ServiceInstance，不依赖 DB FK |
| container_name | varchar(256) | containerStatuses[].name |
| container_type | varchar(16) | app / init / ephemeral |
| image | varchar(1024) | `containerStatuses[].image` 原值 |
| image_id | varchar(1024) | `containerStatuses[].imageID` 原值 |
| observed_digest | varchar(128) NULL | 规范化的 `sha256:<hex>`，解析不了为 NULL |
| observed_at | datetime | 本次 kubelet 状态观测时间 |

唯一索引：`(service_instance_id, container_name, container_type)`。
查询索引：`(namespace, observed_digest)`，另建 `(service_instance_id)`。

### 2.2 `ServiceInstanceStatus` 增加 `ObservedAt *time.Time`

- k8s sync 每次 upsert 成功时设为 `now`；stale/coverage 用它。
- **不依赖** 现有 `HeartbeatAt`（目前只有 setter，k8s sync 从未写入）。
- old rows `ObservedAt == nil` -> `unknown`，不能算 fresh。

### 2.3 观测采集（`server/pkg/kube/client.go`）

- `Pod` 增加 `ContainerImages []PodContainerImage`，每项：`Name, Kind (app/init/ephemeral), Image, ImageID, Ready`。
- `mapPod` 从 `item.Status.ContainerStatuses`、`InitContainerStatuses`、`EphemeralContainerStatuses` 取上述字段。
- 保留旧 `Pod.Image`（目前是 spec 第一个容器）以兼容现有 UI，但新暴露面逻辑**不再使用它**作为观测；可在后续把旧字段标为 desired。
- `image` 的 digest 解析：取 `@sha256:<64hex>`；`imageID` 支持 `docker-pullable://repo@sha256:...`、`docker://...`、`containerd://...`、裸 `sha256:<hex>`。规范化小写；不明确的多个候选/非法格式返回 NULL。
- `imageID` 的哈希可能是 config/image ID 而非 manifest digest：只有规范化结果与某个 artifact.digest 完全相等才算 exact；不得用猜测算法把非 sha256 值硬转换。

## 3. 同步写入（`server/mdeploy/service_instance`）

### 3.1 `SyncServiceInstances` / `syncK8sPods`

- 对每个 pod 的观测先 upsert `ServiceInstance`，再以同一事务替换该实例的 `service_instance_images` 行：
  1. `DELETE ... WHERE service_instance_id = ?`
  2. 对每个 `PodContainerImage` insert 一行（observed_digest 由 `observed_digest(image,imageID)` 生成）
  3. 设置 `ServiceInstanceStatus.ObservedAt = now`
- 事务使用 `datasource.WithTransactionCtx(ctx, tx)` + `UpsertServiceInstance`；失败回滚，不留下只有半套 images 的实例。
- 实例被删除（用户删除、sync 失联清理、placeholder 缩容）时同时删 `service_instance_images` 行。没有外键依赖，应用层负责。
- `ensureReplicaPlaceholders` 创建 placeholder 时不写 image 行（它们是期望占位，observed_digest 为空）。绝不能用 placeholder 的 `runtime.image` 做 exact。
- 不把 `ObservedAt` 仅仅因为人工 `UpdateServiceInstanceStatus` 就更新；仅 `k8s sync` 的观测写它。
- 历史数据：不做从 spec 的假回填；上线后由现有 `POST /service_instance/sync` 对部署单元做一次全量刷新。刷新前旧实例显示 `unknown`。

### 3.2 归一化函数（纯函数）

新增在 `serviceinstance` 包（不引入新依赖，可用 std regexp）：

- `observed_digest(image, imageID) string`：返回 `sha256:<64hex>` 或 `""`。
- 单测样例：`docker-pullable://repo/X@sha256:...`、`repo:tag`（无 digest -> empty）、
  `docker://sha256:...`、`containerd://sha256:...`、大写/空格、多个候选分隔符、非法长度。
- 失败时只留 `observed_digest = NULL`；保留 raw image/imageID 留证据。

## 4. 读模型：`server/mdeploy/artifact_exposure`

### 4.1 包边界

- 新 domain：`artifact_exposure`，提供只读 Service（IOC controller）和 `Query` 方法；实现可以用 `datasource` 拼接跨表 read query（类似 `deploy_stats`），只读，不 import 其他 impl，不写领域表。
- 处理器仍然挂在 `server/artifact/artifact/api`（已有 artifact 路由与 `PermFlowArtifactRead`）：
  在 handler 增加 `exposureService` 字段；`Init` 里 `artifact_exposure.GetService()`。
  新增 `runtime_exposure.go`，把 HTTP 参数转为 `QueryRequest`，不带 SQL 细节。
- 结构：`interface.go`（Service/Query/Response 类型）、`model.go`（视图 DTO）、`impl/impl.go`（IOC 注册）、`impl/query.go`。

### 4.2 输入（Service 层）

```go
type QueryRequest struct {
    Namespace        string
    ArtifactId       string     // 单接口：先由 artifact 服务解析 digest
    Digests          []string   // batch 必填；匹配后统一归组
    EnvironmentIds   []string
    IncludeInstances bool
    IncludeInactive  bool
    Page             *request.PageRequest
}
```

- 单接口：路径 artifact id -> `artifact.GetService().DescribeArtifact` + namespace 验证 -> digest；若 digest 空返回 BadRequest；若不存在 NotFound。
- Batch：校验 `digests` 去重、上限 200；和 artifact_ids 二选一或并集；namespace 来自 token，不允许 body 任意覆盖。
- 顺序：按 exposure 风险排序（active external > exact running > suspected > stale/unresolved），再按 env/service/unit id 稳定排序。
- 返回的 artifact 关联字段固定口径：
  - 顶层 `artifact.related_artifact_ids`：同 namespace 下与查询 digest 相同的所有 artifact 记录；
  - 每个 deployment 的 `matched_artifact_ids`：同 digest 且 `service_id + environment_id` 与该 deployment 一致的记录；这是一个
    展示链接集合（可能多条），不是 exact 判定依据；exact 仍由 observed_digest 判断。
  - `desired_artifact_id`：来自 `DeployUnit.WorkloadSpec.ArtifactId`（期望态；
    用 artifact_id 表示这里本身就是正确用法，不是 digest 替代品）。

### 4.3 查询算法（读模型）

1. 用 digest 查同 namespace 所有 `mflow_app_artifacts`（得到 related_artifact_ids、service/env 候选、type 校验）。
   - 非 image → `unsupported`；digest 为空 → 400。
2. **exact**：`service_instance_images.observed_digest IN (...)` join `service_instances`（namespace + status + stale filter）得到 instance/image 行；按 `deploy_unit_id` group。
3. 由命中的 `deploy_unit_ids` 批量取 `mdeploy_deploy_units`（一条 `IN` 查询）；挂 env/service/name/slot/exposure/traffic_binding。
4. `suspected`：仅当 artifact 的 `repository`/`tag`（或 `URI` 可规范化）与**观察到的** image 唯一匹配、并且 service/environment 对得上；无法唯一则 `unresolved`；不把 tag 证据当 exact。
5. `desired_only`：对 digest 对应的 artifact 的 service/env，查 deployment units 的 `workload_spec.artifact_id`（用 service/env 先缩小候选，避免全表 JSON 扫描）。有期望但无 images → desired_only；不进入 exact 摘要。
6. `unresolved`：候选服务/环境的 running 实例中，没有可用 observed image 行的，按 deploy_unit 计；给 `reason`（`no_container_status_image` / `image_tag_only` / `ambiguous_tag` / `stale` 等）。
7. 组装 summary + deployments + entrypoints；`include_instances=false` 时只返回计数/摘要不挂实例数组；`include_inactive=true` 才加入非 running 实例。
8. 所有列表查询一次批量完成；不出现 per-instance/per-unit 的 DB 循环。实现后需用 SQL count 断言。

### 4.4 计数规则

- 一个 deployment 命中即计 `exact_deployments`；同一 deploy_unit 不因多个同 digest artifact/多容器重复计。
- `exact_running_instances` 按 instance id 去重；只计 `status in (running, unhealthy)` 且 `observed_at` 未过期的。
- `ready_instances` 独立计数（未 ready 的 running 仍在暴露面里）。
- `stale_instances`、`unresolved_instances`、`coverage` 为并列维度；`coverage` 包含 observed / total candidates 与 `last_observed_at`。
- 总响应 `truncated` 与 `next_page`（或 PageRequest 等价字段）；批量每个 digest 的 summary 独立。

### 4.5 Entrypoints

- `declared_entrypoints`: 从 `DeployUnit.Exposure` 的 enabled/hosts/path_prefix/ports/external_url 直接映射；不要求任何 probe。
- `active_entrypoints`: 由 `TrafficBinding.IsActive`（以及 exposure enabled）得出；附 `evidence: "traffic_binding"`、`reachability: "unverified"`。
- 不合并/去掉 declared 与 active 的差异；前端可以两者并列展示。
- 若需要实际网关路由证据，后续通过 gateway API 加 `evidence=gateway_route`；本版不假装做到。

### 4.6 API 契约（精确）

路由注册到已有 artifact API（避免新 API 体系）：

- `GET /api/devops-server/v1/artifact/{id}/runtime-exposures`
  - Query: `environment_ids`（重复 query 或逗号数组按现有 OpenAPI 约定）、`include_instances`、`include_inactive`、`page_number/page_size`。
  - 权限：新 `PermMdeployArtifactExposureRead`（建议与 PermMdeployDeployRead 相同角色集，避免默认角色不可见；见 §7）。
- `POST /api/devops-server/v1/artifact/runtime-exposures/batch`
  - Body: `{ "artifact_ids": [], "digests": [], "environment_ids": [], "include_instances": false, "include_inactive": false, "page": {...} }`
  - `digests` 上限 200；单次最多 100 个 deployments；超过返回 400/truncated。
- 错误：
  - artifact 不存在 → 404 (`exception.NewNotFound`)
  - digest 为空 / 类型不支持 → 400 (`exception.NewBadRequest`)
  - namespace 越权 → 既有权限中间件 403
- 响应字段与 README §6 一致；实例图像数组至少包含 `container`、`image`、`image_id`、`observed_digest`、`observed_at`。
- **路由顺序**：`runtime-exposures/batch` 必须在 `/{id}/runtime-exposures` 之前注册，避免被 id 通配捕获。

## 5. 权限 / 审计

- `server/mcenter/permission/enum.go` 新增 `PermMdeployArtifactExposureRead = "mdeploy.artifact_exposure:read"`；
  `catalog.go` 注册（建议 desc: "查看制品运行时暴露面"），加入与 `PermMdeployDeployRead` 相同的角色集合；
  路由 `RequiredPerm(PermMdeployArtifactExposureRead)`。
- 仍通过 token current namespace / 可见环境；响应中 Pod IP/node/host 只在有该权限时返回，前端也查权限显示入口。
- 审计：每次成功查询发 `event.Record`（新事件类型 `artifact_exposure_queried`，具体 enum 跟随 event 包约定），
  label: artifact/digest、namespace、environment 数量、命中 summary 计数；不写实例明细。
- 注意：不要仅用 `PermFlowArtifactRead`，否则只有 artifact 读权限的账号能拿到实例 IP/节点。

## 6. 前端

- `web/src/api/flow.js`：加 `ArtifactRuntimeExposures(id, params)` 和 `ArtifactRuntimeExposuresBatch(data)`。
- `web/src/pages/develop/AppArtifactDetailPage.vue`：
  - `useTabAnchor(['basic','evidence','sbom','exposure'])`。
  - 在 `bootstrap()` 中 `activeTab.value === 'exposure'` 时调用 `loadExposure()`（记住之前深链惰性加载 bug）；
    其他情况下点击 Tab 时再请求。
  - Tab 顶部摘要卡，下面按 env/service 表；实例默认懒展开；同一时刻只加载当前 Tab。
  - 显式 “未探测”/“未观测” 图标；不要把 active entrypoint 写成“已验证公网暴露”。
- 列表页不做每条 artifact 的 N+1 曝光请求；CVE 场景调用 batch。
- 组件文件名建议 `AppArtifactRuntimeExposurePanel.vue`（新子组件，避免继续膨胀 7k 行详情页）。

## 7. 约束与并发

- 读模型不改写领域表，不存在并发写冲突；读取处于单次 SQL 快照内可以不一致，但 `generated_at` 和 `last_observed_at` 说明清楚。
- sync 写 `service_instance_images` 与 instance 同一事务；不存在裸删除后遗留引用。无跨库 CDC。
- 批量查询使用 IN 参数；对 200 digests 上限做校验，防止 SQL 过长。
- 不做强一致锁/Redis 缓存；数据 stale 是预期状态，UI 必须显示。

## 8. 测试矩阵

| 层 | 测试 |
|---|---|
| kube map | `containerStatuses` image/imageID 全容器；无 status；init/ephemeral；spec 与 observed 不同 |
| digest 归一化 | docker-pullable/docker://containerd://裸 sha；tag only；非法/多候选；大小写 |
| sync | 一个 pod 多容器 -> 多行；替换旧行；删除实例级联；placeholder 不写 image；observed_at 写入 |
| read model | exact 只算 observed；tag-only suspected；desired_only 不入 exact；unresolved/stale 计数；同 digest 多 artifact 去重；非 image 400 |
| API/权限 | 新 permission 允许/拒绝；namespace/环境过滤；include_instances=false 不返回明细；batch 上限 |
| 性能 | 30 服务/多实例 fixture：查询次数为常数级、不随实例/单元线性增长；索引 explain 路 |
| UI | 深链 `?tab=exposure` 触达、切换 Tab 才请求、实例懒展开、无权限隐藏 |

## 9. 验收标准

1. 在真实 Kubernetes（只读观察）运行 `POST /service_instance/sync` 后，`service_instance_images` 能记录每个容器的
   `containerStatuses[].imageID` 解析出的 digest；观察结果可追溯到 `observed_at`。
2. Artifact detail exposure 接口能准确返回 exact 的部署/实例/入口；没有 image 观测的实例出现在 unresolved，
   不出现 exact 误报；非 image 制品显式 unsupported。
3. 结果以 digest 聚合；同 digest 多 artifact 不重复计数；有 active/inactive 入口区分。
4. 权限测试通过，审计事件落地；读请求无 N+1（用 MySQL general log 的 query count 验证）。
5. 没有从 `runtime.image` 或 `workload_spec` 做“观测回填”。
