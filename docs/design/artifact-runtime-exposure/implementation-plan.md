# 制品运行时暴露面实施计划

基线：proposal v2.1 + [detailed-design.md](detailed-design.md)
状态：待实施；文档评审已通过
原则：先补真实观测源，再做读模型和 API，最后接 UI；每阶段可独立验证，不能跳过观测源。

## 实施总览（顺序不可颠倒）

| 阶段 | 目标 | 主要文件 | 退出条件 |
|---|---|---|---|
| P0 | kube 真实容器镜像观测 | `server/pkg/kube/client.go` + 新测试 | containerStatuses 的 image/imageID 进入 Pod |
| P1 | 实例镜像观测持久化 | `service_instance/model.go`, `impl/*` | 新表 + observed_at；sync 幂等写入 |
| P2 | 读模型/匹配/批量查询 | `server/mdeploy/artifact_exposure/**` | 单 digest + batch 查询，exact/unresolved 口径正确 |
| P3 | API 与权限审计 | `flow/artifact/api/**`, `mcenter/permission/**` | 接口可用、权限生效、审计落库 |
| P4 | 前端暴露面 Tab | `web/src/api/flow.js`, `AppArtifactDetailPage.vue` + 子组件 | 深链/懒加载、摘要/实例分组展示 |
| P5 | 真机 E2E 与查询性能验证 | local MySQL + docker-desktop kube | 接受标准 §9 全部打勾 |

## P0 — kubelet 真实观测（必做，阻断后续）

1. `server/pkg/kube/client.go`
   - `Pod` 增加 `ContainerImages []PodContainerImage`（Name/Kind/Image/ImageID/Ready）。
   - `mapPod` 从 `item.Status.ContainerStatuses`、`InitContainerStatuses`、`EphemeralContainerStatuses` 填。
   - 保留原 `Pod.Image` 仅为兼容旧展示，**标注为 spec 期望，不用于 exposure**。
   - 不要改 Pod 同步之外的行为。
2. 新测试 `server/pkg/kube/pod_images_test.go`:
   - 用 fake corev1.Pod，断言每个 container 的 `image`/`imageID` 与 `spec` 不同时取 status 值；
   - 无 status、多容器、init/ephemeral、imageID 缺失。
3. 验证命令：
   ```bash
   go test ./server/pkg/kube -run 'Pod|Image' -count=1
   go test ./server/pkg/kube
   ```
   退出条件：上述用例红→绿；暂无 DB/API 变更。

## P1 — 数据模型与实例同步

### P1.1 模型（`server/mdeploy/service_instance/model.go`）

- 新增：
  - `ServiceInstanceImage`（`TableName() = "mdeploy_service_instance_images"`）字段按详细设计 §2.1；
  - `ServiceInstanceStatus.ObservedAt *time.Time`（json `observed_at`）；
  - 可能的枚举 `CONTAINER_TYPE`（app/init/ephemeral）以及 `NormalizeObservedDigest(image, imageID string) string`（纯函数）。
- 模型校验：container name 非空、kind为合法值；digest 只写合法 `sha256:<64hex>` 或空。

### P1.2 迁移（`server/mdeploy/service_instance/impl/impl.go`）

- `AutoMigrate` 列表加入 `&serviceinstance.ServiceInstanceImage{}`。
- 本地启动服务即可迁移；确认索引存在（`SHOW INDEX FROM mdeploy_service_instance_images`）。
- 不自动回填 observed_digest；旧实例保持 observed_at null（unknown）。

### P1.3 sync 写入（`server/mdeploy/service_instance/impl/k8s_sync.go` + `service_instance.go`）

- 新增私有 helper `syncPodInstance(ctx, unit, pod)`（或同义）：
  - 在一个 `db.Transaction` 内，`datasource.WithTransactionCtx` 调 `UpsertServiceInstance`；
  - 成功后调用 `replaceInstanceImages(txCtx, instance.Id, pod.ContainerImages)`（先 DELETE 后 INSERT）；
  - 写 `ServiceInstanceStatus.ObservedAt = now`；
  - 失败整个事务回滚。
- `syncK8sPods` 不再自己循环 `UpsertServiceInstance`，改为调用该 helper。
- `observed_at` 只由 k8s sync 设置；`UpdateServiceInstanceStatus`/`UpsertServiceInstance` 的通用调用不改它（或显式覆盖需谨慎）。
- 删除路径（`DeleteServiceInstance` + `syncK8sPods` 失联清理 + `ensureReplicaPlaceholders` 删除）同时删子表行；无 FK 全靠应用层。
- placeholder 不写 image 行；旧 `runtime.image` 仍保持现状，绝不能用它做 exact。
- 测试（新 `service_instance/impl/instance_images_test.go`，SQLite 事务 fixture；如现有测试体系使用 gorm sqlite 则复用）：
  - 同 pod 两容器 -> 两行；重 sync 替换旧行；image 变空 -> digest null；
  - 删除实例 -> 子表无孤儿；
  - `observed_at` 写入；placeholder 无 image 行；
  - `NormalizeObservedDigest` 表驱动测试覆盖 docker-pullable/docker/containerd/裸 sha/tag-only/非法。
- 验证：`go test ./server/mdeploy/service_instance/...`；本地 `POST /service_instance/sync` 后查表/实例响应。

**退出条件**：本地 K8s 真实运行实例（read-only 观察）同步后，`service_instance_images` 的每容器一行、
`observed_digest` 与 `kubectl get pod -o json` 的 imageID digest 对得上；`observed_at` 非空。

## P2 — artifact_exposure 读模型

### P2.1 新包

```
server/mdeploy/artifact_exposure/
  interface.go      # Service, QueryRequest/Response 类型
  model.go          # API DTO: Summary, DeploymentExposure, InstanceExposure, Entrypoint, Match...
  impl/impl.go      # ioc Controller().Registry + Name()
  impl/query.go     # Query / batch 实现（只读 SQL）
  impl/query_test.go
```

- `Service` 提供 `Query(ctx, *QueryRequest) (*Report, error)`；批量可以同方法接收 digests 数组或单独 `BatchQuery`。
- 只读，不 import 其他 impl；使用 `datasource.DBFromCtx(ctx)` 的 SELECT 与索引，不写业务表。
- 采用与 `deploy_stats` 相同的只读聚合模式；列表查询必须 IN 批量，禁止循环内 Describe。

### P2.2 查询实现（按 detailed-design §4.3）

- Digest 校验：lowercase，格式 `sha256:[0-9a-f]{64}`；空返回 BadRequest。
- 先 `mflow_app_artifacts` where namespace+digest -> related artifacts + type 校验 (非 image -> 400)。
- exact：`service_instance_images.observed_digest` in digests JOIN `service_instances`（namespace/status/stale）；
  按 deploy_unit 分组；加载实例行时 include image list。
- 批量取 `mdeploy_deploy_units`（IN deploy_unit_ids；若现有 Query 无此 filter，补 `DeployUnitIds []string` 到 `QueryDeployUnitRequest`，复用上一轮 ServiceDeploy 批量模式）。
- suspected：observed image 的 repo+tag 与 artifact repo/tag/URI 的唯一映射；无法唯一 -> unresolved。
- desired_only：候选 service/env 上 `units.workload_spec.artifact_id` 匹配；不作为 exact。
- unresolved：候选 running 实例无 image 行 / digest 为空 / tag 歧义 / stale；分开 reason。
- 计数：distinct deploy_unit / instance_id；same digest 多 artifact 不重复；summary 口径见 detailed-design §4.4。
- entrypoints：declared + active 两组，全部带 evidence/reachability。
- 分页：`request.PageRequest`（page_number/page_size，默认 50，最大 200）；`truncated` / next page。
- 单测用 SQLite fixture（或同项目测试DB模式）构造：exact/suspected/desired_only/unresolved/stale、
  同 digest 多 artifact、非 image、digest 空、重复实例去重、include_instances false。
- **性能测试**：30 服务/多实例 fixture；断言一次请求查询次数是常数（可加 query hook 计数或 MySQL general log），
  index 命中 `EXPLAIN`；不要循环写 I/O。

**退出条件**：单 digest 与 batch 的响应与设计一致；有测试覆盖；读请求无 N+1。

## P3 — API、权限与审计

1. `server/artifact/artifact/api/api.go` 的 `ArtifactRestfulApiHandler` 增加 `exposure artifact_exposure.Service` 字段，
   `Init` 里取服务；新增 `runtime_exposure.go` handler（GET 单路径 + POST batch）。
2. 路由（**batch 注册在 `/{id}` 同名路径前**）：
   - `GET /api/devops-server/v1/artifact/{id}/runtime-exposures`
   - `POST /api/devops-server/v1/artifact/runtime-exposures/batch`
   按现有 OpenAPI doc/`Reads`/`Writes` 约定登记。
3. `server/mcenter/permission/enum.go` 加 `PermMdeployArtifactExposureRead = "mdeploy.artifact_exposure:read"`；
   `catalog.go` 注册（说明、图标/选项继承与 PermMdeployDeployRead 相同的角色集——至少别让 UI 权限不一致）。
4. Handler 使用 `RequiredPerm(PermMdeployArtifactExposureRead)`；namespace 从 token 来；环境可见性过滤。
5. 新增审计事件类型并 `event.Record`（digest/artifact、namespace、命中 summary、耗时/operator；不含实例列表）。
6. 测试：handler 参数校验（id/digest/empty/unsupported）、权限允许/拒绝、batch 上限、namespace 隔离；API smoke by curl。
7. `server/artifact/artifact/api` 的导入：`flow/artifact/api -> mdeploy/artifact_exposure -> flow/artifact` 是合法方向
   （`flow/artifact` 不 import `flow/artifact/api`）；如编译出现 cycle，改为在 mdeploy 侧 application API 保持一致，记录偏差。

**退出条件**：本地 GET/batch 返回正确，无权限 403，审计有记录，错误码符合约定。

## P4 — 前端（必须继承上一轮“深链惰性加载”教训）

1. `web/src/api/flow.js` 新增：
   - `ArtifactRuntimeExposures: (id, params) => client.get(...)`
   - `ArtifactRuntimeExposuresBatch: (data) => client.post(...)`
2. `web/src/pages/develop/AppArtifactDetailPage.vue`：
   - `useTabAnchor(['basic','evidence','sbom','exposure'])`，新增 Tab。
   - `loadExposure()` 只在该 Tab 可见/切换时请求，**直接 `?tab=exposure` 深链也要在 bootstrap 主动加载**；
     页面不要每次轮询都 repeated 拉；每次查看只请求一次（除非切换/刷新）。
   - 新增子组件 `AppArtifactRuntimeExposurePanel.vue`，不要在 7k 行主文件堆 1000 行。
   - 摘要+按环境/部署表+实例懒展开；unresolved 置顶；入口分 declared/active；
     未探测字段明确展示；显示 observed_at/覆盖率。
3. 前端 type-check/build；浏览器用 headless Chrome 验证：深链 tab、切换 Tab 才请求、实例展开、权限隐藏；
   用 30 服务/多实例 fixture 看 DOM 是否只渲染默认行。
4. 不在制品列表为每行自动请求 exposure；CVE/批量入口用 batch API。

## P5 — 端到端验收

1. 重新 `POST /service_instance/sync` 对所有部署单元（平台 API）使旧实例获得 `observed_at` 与容器 image 行。
2. 在本地真实 K8s 的 Pod 上验证：
   - `kubectl get pod -o json` 的 containerStatuses.imageID digest 与 `service_instance_images.observed_digest` 对齐；
   - Artifact detail -> exposure exact 命中；同 digest 多 artifact、stale、unresolved 各类都可复现；
   - tag-only/imageID 不可得 -> 只进 suspected/unresolved，不变成 exact；
   - 非 image / digest 空 / 无权限都返回正确错误/权限。
3. 性能：记录一次单查询与 batch 的 SQL 次数、耗时；与设计预期比对。完成 review 文档（`review.md` 追加 Review 4 实施 review）。
4. 最终命令：`gofmt -w`、`go test ./...`、`go vet ./...`、web type-check/build；提交推送。

## 风险 / 回滚

| 风险 | 缓解 |
|---|---|
| 同步事务失败导致实例与 images 不一致 | per-pod transaction; 任何一步失败回滚；失败日志 + 重试 sync |
| 旧实例 observed_at 为空导致全 unresolved | 上线后立即全量 sync；UI 明确 unknown，不能悄悄 exact |
| 新表大（每容器行） | 只存必要的容器字段；索引 `(namespace,digest)`；旧行清理随实例删除 |
| 新权限导致既有角色看不到 | 权限注册时随 PermMdeployDeployRead 的角色集开放；单独变更需评审 |
| 错误 digest 归一化造成 false exact | 规范化只做严格格式；仅 `image`/`imageID` 完全等于 artifact.digest 才 exact；失败 NULL |
| 读模型 SQL 跨领域变 complex | 不 import impl；只读；先写 query_test + EXPLAIN；查询次数上限断言 |
| 回滚 | API/UI 可先关路由，DB 字段/子表保留不破坏现有路径；不做数据删除。观测源改造保留（只多字段） |

## 不做的范围

- 不建静态 artifact↔instance 表、不做图数据库/搜索集群。
- 不做真实公网端口探测、不把 active 当可达。
- 不补历史时间点快照；不处理非 image / 非 pod 实例。
- 不改现有 ServiceInstance 实例数量/语义，不改已有部署逻辑。

## Definition of Done

- [x] P0: kubelet `containerStatuses` 观测字段可用并有单测（2026-12-31 完成）
- [x] P1: `service_instance_images` 与 `observed_at` 自动迁移，sync 事务写，删除清理（2026-12-31 完成）
- [x] P2: `artifact_exposure` 读模型单/批量查询，exact/suspected/desired/unresolved，无 N+1（2026-12-31 完成）
- [x] P3: API 路由、权限、namespace 过滤、审计；错误码按约定（2026-12-31 完成）
- [x] P4: 前端 Tab 懒加载/深链/实例展开；type-check/build + Chrome 验证（2026-12-31 完成）
- [x] P5: 真实 K8s 同步与 API/DB 验证、性能 query 量化、review 文档、提交推送（2026-12-31 完成）
