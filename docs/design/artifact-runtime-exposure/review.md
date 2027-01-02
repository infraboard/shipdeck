# 制品运行时暴露面设计 Review（1）

日期：2026-12-31

## 结论

**方向正确，但当前版本不能算“整体最优”，也不应直接实施。**

「以 digest 为规范键、只读聚合、区分期望/观测、置信度分层、不建静态关联表」是对的；
但我复核代码和本地数据后发现，v1 设计在最关键的一步——**什么算运行时观测**——用了不可靠的数据源。
建议先把下面 P0/P1 修正完，再开始实现；修正后的方案在现有代码基础上已足够好，不需要引入图数据库或额外索引服务。

## P0：不能把现有 runtime.image 当“观测镜像”

- `server/pkg/kube/client.go:269` 的 `mapPod` 取的是 **`item.Spec.Containers[0].Image`**，即 Pod 期望声明的第一个容器镜像，而不是 kubelet 实际上报的 `containerStatuses[].image` / `imageID`。它只能证明「希望跑什么」，不是「实际拉起了什么」。
- `server/mdeploy/service_instance/impl/k8s_sync.go:56-57` 把 `pod.Image` 写进 `runtime.image`，并把 `unit.WorkloadSpec.ArtifactRef/Tag` 抄进 `runtime.artifact_ref/tag`。后者直接来自期望态，更不可能充当运行时证据。
- `ServiceInstance.runtime.image_id` 字段存在（model.go:114），但 kube 的 Pod DTO 没有 imageID，本地 81 个 running 实例的 `image_id` 全为 null。
- `ServiceInstance.HeartbeatAt`（model.go:133）只有 setter（service_instance.go:293），k8s sync 从不写；本地 81 个 running 实例 `heartbeat_at` 全为 null。**按 v1 设计的 stale 规则，所有实例都会 stale。**

本地数据（2026-12-31）：169 个实例、81 个 running；81 个 running 中只有 35 个 `runtime.image` 带 `@sha256:`，`service_deploy_id` 全为空。

### 修正

1. 先补「运行时观测」来源：k8s 同步改取 `containerStatuses[].image` 和 `containerStatuses[].imageID`（`docker-pullable://repo@sha256:...` 要规范化为 digest）；`spec.containers[].image` 只能归入期望态。
2. 增加显式 `observed_at`（每次 sync 写入）；freshness 用它，不能用当前未填充的 `heartbeat_at`，也不建议拿 `update_at` 冒充 heartbeat。
3. 在上述完成前，不能推出「精确命中率 35/81」的宣传口径；要显示观测覆盖率/未知覆盖率。

## P1：单实例单 digest 会漏掉多容器/ sidecar

当前 `ServiceInstance` 是 Pod 级，`mapPod` 只取第一个容器。一个 Pod 的 sidecar 镜像同样可能被 CVE 命中；v1 把实例缩成单个 `observed_digest` 会漏报。

### 修正（推荐）

新增只读-可重建的观测子表（概念边界不同，不能用单个字段硬塞）：

```
mdeploy_service_instance_images
  instance_id, namespace, container_name, image,
  image_id, observed_digest, observed_at
  index (namespace, observed_digest)
```

同步时按 `containerStatuses` 每个容器写一行；查询 digest 时 join `instance_id`。如果不做这一层，必须在响应/文档明确「只覆盖主容器，sidecar 不透明」的盲区，并列为阻断项；安全暴露面不应默默漏掉。

## P1：外部入口的「活跃/可达」不能由声明推断

- `DeployUnit.Exposure` 是期望声明；`TrafficBinding.IsActive` 是平台控制的流量绑定，不等于网关路由真的存在/可外部访问。
- 响应中的 `live_entrypoints` / `exposed` 用词会让人以为是验证过的可达性。

### 修正

- 响应拆成 `declared_entrypoints`（声明）与 `active_entrypoints`（平台流量绑定 active）；
  每项带 `evidence: declared|traffic_binding|gateway_route`，未做外部探测就明确 `reachability: unverified`。
- 摘要不要用 `live_entrypoints`，改名 `active_entrypoints`；并加 `environments_without_recent_observation` 等覆盖缺口。

## P1：权限与观测范围

- 只写“artifact read + deploy read”不够明确；入口 host/Pod IP/node 属于运行敏感数据，建议新增专用权限（如 `mdeploy.artifact_exposure:read`），或在路由层明确组合两个权限并只返回可见环境。
- 记录审计事件 `artifact_exposure_queried`（digest/id、过滤范围、命中数量、操作者）；不要把实例列表写日志。

## P2：其他应改进点

- `GET /artifact/{id}/runtime-exposures` 应按 **digest** 找所有同 digest 的 artifact 记录（不只当前记录），并返回 `related_artifact_ids`；摘要按 deployment 去重，避免同一 unit 重复计数。
- 批量接口的 `digests` 数量设上限；单接口默认分页，`truncated` 明示；不做长期缓存（安全查询需新鲜）。
- 新增读模型必须放独立聚合层（只依赖各领域接口），不能在 artifact API handler 里拼多个 impl 查询；禁止跨领域 import impl。
- v1 的 `observed_digest` 标量字段在改为 `service_instance_images` 后就不必再加；继续用 `digest` 关联，避免“字段 + 子表”双份事实。

## 总体判断

| 维度 | 判断 |
|---|---|
| 关联键选择（digest） | 正确 |
| 只读聚合 / 不建静态关联表 | 正确 |
| 期望态 vs 观测态 | 概念对，但当前数据源实现不成立，需 P0 |
| 多容器完整性 | 缺失，P1 |
| 入口暴露判定 | 用词过强，需区分 declared/active |
| 性能方案（索引 + 批量 IN + 避免 N+1） | 方向正确 |
| 权限/审计 | 建议补专用权限与事件 |
| 整体是否最优 | **修正 P0/P1 后接近最优；当前版本不是** |

参考文献：`server/pkg/kube/client.go:269`（spec image）、`server/mdeploy/service_instance/impl/k8s_sync.go:56`（抄期望字段）、`server/mdeploy/service_instance/model.go:114`（image_id）、`server/mdeploy/service_instance/model.go:133`（heartbeat）、本地 MySQL 数据 2026-12-31。

---

# Review 2：v2 修订后的设计复核

日期：2026-12-31

## 复核范围

逐项检查 Review 1 的 P0/P1 是否真正进入 v2，而不是只在文字上补充。对照现有代码：

- `server/pkg/kube/client.go` 的 Pod 映射、`server/mdeploy/service_instance/impl/k8s_sync.go`、
  `server/mdeploy/service_instance/model.go` 的 ImageID/HeartbeatAt；
- 现有 `DeployUnit.Exposure`、`TrafficBinding`、`ServiceInstance` 实例/容器 kind；
- 本地 MySQL：81 个 running 实例中 `image_id`/`heartbeat_at` 均为空，`service_deploy_id` 为空。

## 逐项结论

| Review 1 问题 | v2 是否解决 | 结论 |
|---|---|---|
| runtime.image 实际来自 Pod spec 第一容器 | 明确改用 `containerStatuses[].image/imageID`；spec 仅作期望 | P0 已修 |
| heartbeat 全空导致 stale 全部成立 | 新增显式 `observed_at`，sync 写入；不使用 heartbeat | P0 已修 |
| 单实例单 digest 漏 sidecar | `service_instance_images` 子表，每容器一行 | P1 已修 |
| 入口「live」词过强 | 拆为 declared / active，带 evidence 与 `reachability: unverified` | P1 已修 |
| 权限不明确 | 新增专用权限建议，按 namespace/可见环境；审计 | P1 已修 |
| 同 digest 多 artifact / 重复计数 | 按 digest 查所有 related_artifact_ids；按 deployment 去重 | P2 已补充 |
| 性能 N+1 | 规范 digest 索引、批量 instance/deploy_unit 取数、默认不展开实例、分页 | P2 已补充 |

## 剩余约束（非阻塞，需在实施中兑现）

1. 观测源改造和一次全量 sync 必须先于 exact 宣称；不能从旧 `runtime.image` 回填 observed_digest。
2. `imageID` 可能是 config ID 而非 manifest digest；只有与 artifact.digest 完全相等才 exact，其余走 suspected/unresolved（不猜）。
3. 本轮不做历史时间点快照与真实外网可达性探测；`active` 是平台流量绑定状态，`reachability` 必须显示未验证。
4. 旧 UI 的实例计数保持 Pod 级；新子表只用于 artifact 暴露查询，不改变既有 ServiceInstance 语义。

## Review 2 结论

**通过，无未决设计阻断项。** v2 可以作为实现基线：先做观测源（containerStatuses + observed_at + 实例镜像子表），再实现只读 aggregate/batch API，最后加前端 Tab。与「静态关联表 / 只查部署记录 / 单 digest 字段」比较，v2 是当前模型下的合理最优方案。

---

# Review 3：范围、失败语义与边界

对 v2 再做一轮边界检查，发现两类需显式定义的情况，已写回 README：

1. **非 image 制品 / 非 pod 实例**：`package`、`binary`、`chart`、`other` 制品与 VM / process / cloud_resource 实例不在 v1 范围。
   必须返回 `unsupported`，不能给空暴露数组，让人误以为没有风险。
2. **artifact 缺 digest**：必须 400/422，不能退回按 tag 匹配。
3. **init/ephemeral 容器**：scope 明确为当前 running 的 containerStatuses；init/ephemeral 保留 container_type，
   不计入默认 current 摘要。这是有意的范围约束，不是漏实现。

## 结论

Review 3：**通过**。v2.1 已无阻塞设计问题，可作为实施计划输入。实现前仍需遵守 §10 的观测源改造；
当前代码快照（kube spec image、image_id/heartbeat 为空）不是可上线的 exact 关联依据。

---

# Review 4：详细设计与实施计划确认

日期：2026-12-31

在 proposal v2.1 基础上补充：

- `detailed-design.md`：观测表精确字段/唯一索引、digest 规范化规则、事务写入、读模型查询算法、口径、API 权限与错误语义、前端与测试矩阵。
- `implementation-plan.md`：按 P0（kube 观测）→ P1（观测持久化）→ P2（读模型）→ P3（API/权限）→ P4（前端）→ P5（真机验证）的依赖顺序、逐文件任务、退出条件、风险和回滚。

复核结论：

- 实现顺序保证不能先做 exact 宣传再补观测源：P0/P1 是 P2/P3 的硬前置。
- `ObservedAt`（实例级 freshness）与 `service_instance_images.observed_at`（每镜像观测）是同一事务同源的两个事务字段；
  读模型用实例级判断 stale，镜像行给证据追溯；不是两个独立事实。
- 业务错误用既有 `exception`；路由权限使用新专用权限，并记录审计；不引入新的错误码或重复接口。
- UI 明确继承「`?tab=exposure` 深链也要主动加载」的教训（上一轮 SBOM deep-link bug）。
- 实施计划不包含直接在本轮实现；开始 P0 前无需再改设计。新增权限的角色分配在 P3 评审时确认即可。

Review 4：**详细设计/实施计划通过，可进入实施**。

---

# Review 5：artifact_id 与 digest 的关联键澄清

复核问题：「系统已经有制品/制品版本 ID，为什么不直接关联 artifact_id？」

- 当前 `AppArtifact` 是带 `service_id/environment_id` 的环境内版本记录；本地 135 条记录只有 86 个 distinct digest，
  多条 digest 分别有 3 个环境的 artifact 记录。跨环境晋升同一 Digest，不重新构建。
- 用 artifact_id 作为**页面入口、期望态绑定、结果链接**是正确的，本设计继续这样做。
- 但实例运行时只知道镜像/digest，且同一 digest 可对应多条 artifact 记录；只用当前 artifact_id 查询会漏掉其他
  环境的同内容副本。因此 digest 作为跨环境/跨记录的关联键，解析后再回填相关 artifact_id 列表。
- 已在 README 新增 §1.1 说明：artifact_id 是主展示与期望态引用，digest 是内容同一性与观测关联键；两者并存。

Review 5：**关联键分工明确，无需把观测关联改成单一 artifact_id。**

---

# Review 6：真实 kubelet 观测可行性复核

再次用只读命令核对本地 docker-desktop 的实际 Pod（2026-12-31）：

- `kubectl get pods -n default -o json`：112 Pod，97 个 containerStatuses；其中 89 个 `imageID` 带 `sha256:<hex>`。
- 这 89 个 container 的 imageID digest 与本地 `mflow_app_artifacts.digest` **89/89 全部相等**（8 个 unique digest）。
- 对比：当前数据库 `runtime.image` 只有 35 个 running 带 digest；差异证明 v1 的“用 spec image”会严重低报。
- 少数 imageID 未带 sha256 的 container（8 个）不能硬猜 digest，仍走 unresolved/suspected；这是预期边界。

## 补充口径

- 顶层 `related_artifact_ids` = 同 namespace 同 digest 的所有 artifact 记录；
- 每个 deployment 的 `matched_artifact_ids` = 同 digest 且 service+environment 匹配的记录集合（展示链接，不作为 exact 依据）；
- `desired_artifact_id` = WorkloadSpec 中的 artifact_id（期望态，artifact_id 的正确用法）；
- exact 仍仅由 observed digest 决定。

## 结论

Review 6：**通过，且用真实 kubelet 数据验证了 P0 方案可行**：89/89 的 imageID digest 能匹配现有 artifact digest；
无需引入新的 registry 查询或猜测。设计保持 v2.1，无新增阻塞项。

---

# 实施 Review P0：kubelet containerStatuses 观测

- 完成 `server/pkg/kube/client.go`：新增 `PodContainerImage`、`Pod.ContainerImages`；`mapPod` 从
  `Status.ContainerStatuses` / `InitContainerStatuses` / `EphemeralContainerStatuses` 采集
  `name/kind/image/imageID/ready`。旧 `Pod.Image` 保留为 spec 兼容字段并注释为期望态。
- 新增 `server/pkg/kube/pod_images_test.go`：status image/imageID 优先于 spec、所有容器种类、
  无 statuses 的 Pod、真实 testdata `pod_running_ready.json` 的 imageID。
- 验证：`go test ./server/pkg/kube` PASS。
- 状态：P0 完成；下一步 P1（instance images 子表 + observed_at + 事务 sync）。

---

# 实施 Review P1：实例 image 观测持久化

- 新增 `ServiceInstanceImage` 模型（`mdeploy_service_instance_images`）与 `ObservedAt` 字段；`impl.go` AutoMigrate 注册新表。
- `syncK8sPods` 改为每 Pod 一个事务：Upsert 实例（写 `observed_at`）+ 替换 `service_instance_images` 子表；
  delete/失联/placeholder 缩容路径同步清理子表。重复 sync 幂等，无 image 时 digest 为空。
- 增加 `NormalizeObservedDigest`：仅 `sha256:<64hex>`；image/imageID 不同候选冲突时返回空，不猜。
- 测试：digest 归一化表驱动；SQLite 测试替换/级联删除/observed_at 保留。
  `go test ./server/mdeploy/service_instance/...` PASS。
- 真机验证：server 启动后自动迁移新表；通过平台 API 对 `demo-gateway-prod-gray` 执行 `POST /service_instance/sync`，
  running 实例 `observed_at` 写入；`service_instance_images` 一行，container_statuses imageID 规范化 digest 与 kubelet 实际一致；
  failed 实例无 container statuses 时没有伪 image 行。
- 状态：P1 完成；下一步 P2（artifact_exposure 读模型）。

---

# 实施 Review P2：artifact_exposure 读模型

- 新增 `server/mdeploy/artifact_exposure/interface.go`：QueryRequest/QueryResponse、Summary/Coverage/
  DeploymentExposure/InstanceExposure/ImageObservation/Entrypoint/UnresolvedExposure 等响应类型，digest/page 校验。
- 新增 `artifact_exposure/impl/query.go`：按 digest 批量读 artifacts、instance images、deploy units、instances；
  支持 exact / suspected (image tag match) / desired_only / unresolved，同 digest 多 artifact 去重；
  active/declared entrypoints 分离；分页和 summary。
- 全部列表读用 IN 批量；无逐实例/逐单元查询循环。SQLite 单测覆盖 exact、suspected、desired_only、unresolved、
  include_instances=false、env filter、stale、include_inactive、参数校验。
- 验证：`go test ./server/mdeploy/artifact_exposure/...` PASS；`go vet` PASS。
- 未做（下一步 P3）：API 路由、专用权限、审计事件；尚未向真实 MySQL 暴露该查询。

- 实施补充：全量 `go test ./...` 的 registry 守门用例发现 `artifact_exposure/impl` 未在 `server/mdeploy/registry.go` 注册；
  已补 blank import，`go test ./server/mdeploy ./server/mdeploy/artifact_exposure/...` PASS。

---

# 实施 Review P3：API、权限与审计

- 在 artifact API 新增：
  - `GET /api/devops-server/v1/artifact/{id}/runtime-exposures`
  - `POST /api/devops-server/v1/artifact/runtime-exposures/batch`（静态路由先于参数路由注册）
- Handler 通过 artifact Service 解析 artifact -> digest；batch 用新增 `QueryArtifactRequest.ArtifactIds` 一次批量解析，
  缺失 id 返回 404，非法 digest 400，无 token 401，类型不支持 / digest 为空 400。namespace 从 token 来。
- 新增专用权限 `mdeploy.artifact_exposure:read`（enum + catalog）；内建角色中原本有 `mdeploy.deploy:read` 的角色同步加入。
- 新增 `artifact.exposure_queried` 事件、`artifact` 资源类型以及 artifact_id/digest labels。每次成功查询用
  `event.Record` 写审计，只含 digest/数量/操作者，不含实例列表。
- 真实 MySQL/API smoke（admin、default namespace）：
  - GET → 200，返回 1 个 exact 部署/实例及其他 desired_only/unresolved 候选；
  - batch 用 artifact_ids 与 digests → 200；artifact_ids-only 也 200，related_artifact_ids=3（同 digest 多环境记录）；
  - 不存在 artifact → 404；非法 digest → 400；无 token → 401；
  - `devops_pipeline_events` 查到 `artifact.exposure_queried` 记录，label 含 digest/operator/artifact_id。
- 验证：`go test ./server/artifact/artifact/api ./server/mdeploy/artifact_exposure/... ./server/mcenter/permission ./server/flow/event` PASS。

---

# 实施 Review P4：前端运行暴露面 Tab

- `web/src/api/flow.js` 增加 `ArtifactRuntimeExposures` / `ArtifactRuntimeExposuresBatch`。
- 新组件 `AppArtifactRuntimeExposurePanel.vue`：摘要卡、置信度标签、declared/active 入口、按需实例展开、未解析列表；
  入口标注 `未探测`/`unverified`；不把 active 写成已验证可达。
- `AppArtifactDetailPage.vue` 增加 `exposure` tab + `activeTab` 深链：`bootstrap()` 在 `?tab=exposure` 时主动调用
  `loadExposure()`（沿用 SBOM 深链教训）；切换 tab 才加载，实例明细点「加载实例明细」后才请求 include_instances=true，
  逐部署「查看实例」展开；切换制品时清空 exposure 状态。
- 验证：`npm run type-check` PASS、`npm run build-only` PASS。
- 头less Chrome 实测真实 API：`?tab=exposure` 深度链成功显示面板（6 个 deployments 初始、0 个实例 DOM），
  摘要「精确部署 1 / exact running 1 / active 入口 1 / 观测覆盖 1/6」；点击「加载实例明细」后仍不渲染实例，
  再点「查看实例」后 1 个实例出现，含 gateway 容器和 observed digest；无 runtime exception。
- 下一步 P5：全量验收（再次完整 sync、API 边缘、性能 SQL 计数与最终 review）。

---

# 整体 Review P5：本地验收

日期：2026-12-31

## 验证命令

- `go test ./...`：PASS
- `go vet ./...`：PASS
- `npm --prefix web run type-check`：PASS
- `npm --prefix web run build-only`：PASS

## 真实环境验收

- 通过平台 API 对 `demo-gateway-prod-gray` 执行 `POST /service_instance/sync`：
  - 9 个实例同步（1 running + 8 failed），running 实例写 `observed_at` 和一张 `service_instance_images` 行。
  - `service_instance_images.observed_digest` 与 kubelet `imageID` 中的 sha256 digest 一致。
  - failed 实例无 containerStatuses，不产生伪 image 行。
- 真实 API：
  - 对 digest `sha256:a422...` 查询：exact_deployments=1、exact_running_instances=1、active_entrypoints=1；返回 6 个候选部署。
  - `include_instances=false` 不返回 `instances` 字段，`instance_count` 保留；
  - `include_instances=true` 返回实例，展开后可看到容器 image/observed digest；
  - 无 token 401；不存在的 artifact 404；非法 digest 400；不支持的 artifact 类型 400（实现校验）。
  - batch（artifact_ids / digests）返回 items；同 digest 3 条 artifact 记录全部列在 `related_artifact_ids`。
  - `devops_pipeline_events` 中有 `artifact.exposure_queried`，带 operator/digest/artifact_id 标签。
- 性能 SQL：
  - MySQL general_log 预热后，单 digest 查询（include_instances=false/true）各约 14 条 Query/Execute；
  - batch 3 个 digest 也是约 14 条 Query/Execute；无逐实例/逐 deploy_unit 的循环查询。
- Chrome（P4 记录）：`?tab=exposure` 深链、摘要、实例按需展开验证通过，无 runtime exception。

## 整体结论

**P0–P5 完成，本地验收通过。** 已实现：
kube 真实容器镜像观测 → 事务持久化 → 按 digest 的运行时暴露面读模型 → 专用权限/审计 API → 前端 Tab。

保留边界（按设计）：未做真实公网探测、历史快照、非 image / 非 pod 实例；未做生产强制项
（如 registry digest 强校验/生产角色审批/告警）。本轮验收为本地环境，不宣称任意规模成本恒定。

整体 review：通过；进入上线前评审 / 生产加固（如有）即可。

---

# P5 追加验证：多环境真实暴露

在 `demo-gateway-prod` 同一 digest 的 3 个 running 部署单元（slot-a / pre / gray）上通过平台 API 重新
`POST /service_instance/sync` 并查询：

- `exact_deployments=3`，`exact_running_instances=4`，`ready_instances=4`，`active_entrypoints=3`；
- 仍有 3 个 desired_only（test/部署中的槽 + dev stopped 期望），unresolved=2；
- `coverage=4/6`，说明「未观测」不被当作 exact；
- 相比之前 1 个 exact 部署/1 个实例，查询只读的 Query/Execute 仍是 14 条（预热后 general_log），
  证明读模型查询量不随命中部署/实例数线性增长；
- 这 3 个部署单元是 `demo-gateway-prod` 全部 running prod 单元；其余 global k8s 单元未全量 sync，
  未观测的部署保持 desired_only/unresolved。

结论：多环境 exact 关联与入口聚合通过；仅本地 3 个 prod 单元已同步，不是全环境覆盖率证明。

---

# P5 追加验证：19 个 running K8s 单元批量 sync

- 通过平台 API 对 `namespace=default` 的 19 个 `phase=running && desired_replicas>0` K8s 部署单元逐个
  `POST /service_instance/sync` 成功（19/19，无失败）。
- 同步后 `mdeploy_service_instance_images` 共 43 行、43 个实例；其中 38 行有 `observed_digest`（8 个不同 digest），5 行为
  tag-only（digest 空）。
- 38 个有 digest 的行全部能与现有 `mflow_app_artifacts.digest` 匹配，0 条归属于未知 digest。
- 这些观测覆盖 23 个 running/unhealthy 实例；本地当前 running/unhealthy 实例共 60 个，其余属于尚未 audit/sync 的单元，
  继续显示 desired_only / unresolved，不误报 exact。
- 该验证扩大的是本地真实覆盖；不代表生产全量观测率，也不表示所有 K8s 单元（deploying/pending/stopped 等）都同步过。

---

# 收尾修正：实际制品类型名与 API 边界测试

- 修正设计文档中旧的 `helm/file` 措辞为实际枚举：`package / binary / chart / other`。
- 增加 `TestQueryRejectsNonImageArtifact`：非 image 制品显式报错而不是返回空暴露；
- 增加 `TestQueryPaginationSetsTruncatedAndTotal`：`page_size=1` 时 `total_deployments=3`、`truncated=true`，page2 确实推进到下一部署；
- 本地测试库没有 `mflow_services` / `cmdb_environments` 时名称补全查询会打印 SQL 日志但被忽略，不影响业务断言。
- `go test ./server/mdeploy/artifact_exposure/...` PASS。

---

# 补充验证：scoped runtime token 的权限边界

- 使用平台 API 为 ServiceAccount 9 签发一个只含 `ai.assistant:read` 的 600s Runtime Token。
- 用该 token 调 `GET /artifact/{id}/runtime-exposures`：
  - HTTP 403，响应明确为 `API Key scopes 不包含 mdeploy.artifact_exposure:read`；
  - 同一 endpoint 用 admin token 为 200（P3/a P5 已验证）。
- 结论：新专用权限不仅在菜单/文档里声明，API 确实强制校验；无 token 401、有 token 缺权限 403、admin 200 三态完整。
- 该临时 runtime token 有效期 600s，未用于任何写操作。

---

# 性能回归守卫：SQL 次数不随实例数增长

- 新增 `TestQuerySQLCountDoesNotGrowWithInstances`：SQLite counting logger 统计一次 exposure 查询发出的 SQL；
  同一个部署从 1 个 exact 实例扩到 20 个 exact 实例后，`exact_running_instances=20`，但语句数相同（不增加逐实例查询）。
- `go test ./server/mdeploy/artifact_exposure/...` PASS。
- 这把「读模型无 per-instance N+1」从一次性人工测量变成自动化回归约束。

---

# 文档与实现对齐（最终）

- 响应契约对齐实际实现：GET/batch 都返回 `QueryResponse{generated_at, items:[DigestExposure]}`；
  `DigestExposure` 含 `digest/related_artifact_ids/summary/deployments/unresolved/page_number/page_size/total_deployments/truncated`；
  `include_instances=false` 时 `instances` 不返回但 `instance_count` 保留。
- batch 请求字段对齐为 `page_number/page_size`（而非早期草案的 `limit`），并补充 `matched_artifact_ids`、`instance_count` 示例。
- 已在 README §6 更新，避免“设计样例”和真实 API 形状不一致。
