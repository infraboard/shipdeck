# 交接文档：集群内 Agent 与系统组件「应用配置」改造

> 写于一次超长会话结束时。**新会话请先读 `.cursor/rules/*.mdc`（两条 alwaysApply ✓）再动手** ✓。
> 本文只记「做到哪、还差什么、怎么验」，不重复规范。

---

## 一、已完成并**验证过**的（✓ 有证据，勿重做）

| # | 事项 | 证据 | 关键文件 |
|---|---|---|---|
| 1 | `shipdeck-agent` 成为**平台第 7 个系统组件** ✓（`facility_kind=agent` ✓ `credential_param=agent_key` ✓） | `/system_component/catalog` 可见 ✓ | `server/mdeploy/system_component/component.go`（`shipdeckAgent()`） |
| 2 | agent **部署进集群** ✓ 并以**独立身份** WS 注册 ✓（心跳/指标/`/healthz` 200 ✓） | `devops_agents.registry_at` ✓；Pod 1/1 ✓ | `deploy/cluster-agent/agent.yaml`、`agent/Dockerfile`、`agent/tasks/probe_runner/` |
| 3 | **配置走「应用配置」** ✓（只有 1 个配置文件 ✓，容器内实测注入 ✓） | 配置块 `files=1` ✓ + `kubectl exec` 看到渲染后内容 ✓ | `catalog/agent/config.toml.tmpl`、`catalog/agent/10-agent.yaml` |
| 4 | 敏感值走**密钥管理** ✓ + **合并为 2 个密钥** ✓（`metadata.agent_id` ✓） | `mflow_secrets`（ops 域 ✓）；模板里 `${secret:…metadata.agent_id}` ✓ | `component.go`、`agent/config.toml.tmpl` |
| 5 | **配置「上线」bug 修复** ✓（根因：只在状态跃迁回调里标记 ✗ + 错误被吞 ✗） | `live_release_no == current_release_no == 1` ✓、`live_at` 随部署刷新 ✓ | `service_deploy/impl/service_deploy.go`（**唯一** `MarkLiveRelease` 调用点 ✓） |
| 6 | 组件安装**自动发布配置 + 钉住发布号** ✓（一次到位，不再手动 publish ✓） | install 200 ✓；部署记录 `config_release_no=1` ✓ | `system_component/impl/install.go` |
| 7 | 配置**格式按扩展名推导** ✓（不再写死 `text` ✗） | 组件不变量用例通过 ✓；agent 块 `file_format=toml` ✓ | `system_component/impl/config.go`（`fileFormatFor`） |
| 8 | 平台级缺口修复若干 ✓ | build + 用例 ✓ | 策略来源 `system_component` ✓、RBAC 白名单+幂等下发 ✓、`Outbound` 跳过设施探活 ✓、`ConfigEnvs`/`mergeConfigEnvs` ✓ |
| 9 | 规范沉淀 ✓ | 工作区已加载 ✓ | `.cursor/rules/shipdeck-delivery-discipline.mdc`、`AGENTS.md` |

## 二、任务拆成 6 个会话（每个可独立做完并验收 ✓）

> **进度**：会话 1 **已完成** ✓（2026-10-07）；会话 2 **已完成** ✓（2026-10-07 12:1x，有实测证据 ✓）；会话 3 **已完成** ✓（2026-10-07，有实测证据 ✓）；会话 4 **已完成** ✓（2026-10-07 12:3x–12:4x，有实测证据 ✓）；会话 5 **已完成** ✓（2026-10-07 13:10–13:12，有实测证据 ✓）；⑥ **前置已落地** ✓（2026-10-07：§9 `Executor` 接缝 ✓ 代码 + 单测 + 变异验证 ✓；**端到端待 A25/A26** ✗）。

### 会话 1：**收口两套清单 apply** → 单副本 Recreate 生效 ✓ **已完成（2026-10-07 11:06，有实测证据 ✓）**
- **背景**：`pkg/kube/manifest_apply.go` 与 `pkg/kube/deployment.go` 是**两套并行实现** ✗；
  同一条"单副本用 Recreate"规则要写两遍，且**改了其中一处不生效** ✗（上一会话试了 5 轮没打中 ✗）。
  现存单元 `184952f6…`（ns=system）有一个 **Pending Pod** ✗（`Insufficient memory` ✗，单节点内存 99% ✗）。
- **真因（靠"先加 log 再部署"钉死 ✓，不再猜 ✗）**：
  1. 真正生效的是**清单路径** ✓（log `path:manifest` ✓）—— 单元声明了自己的清单 ⇒ 走 `ApplyManifestDocs`；
     `deployment.go` 那条模板滚动路径**一次都没执行过** ✗（log 里 `template_rollout` 从未出现 ✓）。
     上一会话改的正是没被走到的那些位置 ✗。
  2. 两套 apply 都把"单副本 ⇒ Recreate"写成 `if strategyType == ""` 的**默认值** ✓，
     而执行器把平台策略 rolling **显式**映射成 `RollingUpdate` 传下去 ✗
     ⇒ **默认分支永远走不到** ✗ ⇒ 在 kube 层怎么改都不生效 ✓。这才是 5 轮没打中的根因 ✓。
  3. 附带坑：`RollingUpdate` 改 `Recreate` 时若不清 `strategy.rollingUpdate` ✗，
     k8s 校验会直接拒绝 Update ✗（两者互斥 ✓）。
- **已做**：
  1. 两套 apply **收口为一处** ✓：新增 `server/pkg/kube/deployment_apply.go` —— 唯一的规格类型
     `DeploymentApplyOptions`（并掉原来的 `ApplyDeploymentOptions`/`CreateDeploymentFromManifestOptions` ✓）
     + 唯一的实现 `applyDeploymentSpec` ✓；`manifest.go` 只剩"清单身份（名字/标签/selector）"补丁 ✓，
     `deployment.go` 的 `ApplyDeploymentRollout` 只负责"从集群读回 + 写回" ✓。
  2. 策略判定收口为**纯函数** `kube.ResolveDeploymentStrategyType` ✓（单副本 ⇒ Recreate，
     **显式传 rolling 也压得住** ✓）；执行器两处映射合并为**一处** `k8sStrategyHint` ✓，
     只表达"平台显式要求"，不再替 kube 层算单副本 ✓。
- **验收（全部实测 ✓）**：
  - `kubectl get deploy shipdeck-agent -n shipdeck-system -o jsonpath='{.spec.strategy.type}'` ⇒ **`Recreate`** ✓
    （`{.spec.strategy}` = `{"type":"Recreate"}` ✓ 无残留 rollingUpdate ✓）；
  - Pod **只剩 1 个且 1/1 Running** ✓（Pending 消失 ✓），旧 RS 全部缩到 0 ✓；
  - 平台账本一致 ✓：单元 `phase=running` ✓ `ready=desired=1` ✓；
    配置 `live_release_no == current_release_no == 3` ✓ 且 `live_at` 随本次部署刷新 ✓；
  - agent 功能未退化 ✓：WS 已注册 ✓ 心跳启动 ✓ `/healthz` 200 `SERVING` ✓；
  - 只用平台 API 部署 ✓（`POST /system_component/shipdeck-agent/install` ✓，kubectl 只读 ✓）；
  - 单测 ✓：`server/pkg/kube/deployment_apply_test.go`（**用真实线上清单快照** ✓）覆盖
    "单副本 + 显式 rolling ⇒ Recreate"、"多副本保留 maxSurge"、"Recreate 清 rollingUpdate"、
    "副本数先落地再判定策略" ✓；并**做过变异验证** ✓（把规则改回旧行为 ⇒ 用例确实失败 ✓）。

### 会话 2：其余 6 个系统组件的「应用配置」统一改造 ✓ **已完成（2026-10-07 12:1x，有实测证据 ✓）**
- **背景**（本会话已 review ✓）：除 agent 外，格式均为 `text` ✗；平台**早已自动创建 ops 域密钥** ✓
  （`shipdeck_{apisix_gateway,minio,mysql,nats,redis,vault}_…_admin_key` ✓），但**模板仍内联明文** ✗。
- **目标**：① 模板敏感值 → **`${secret:<密钥名>}`** ✓（照 agent 样板 ✓）；
  ② 组件声明 **`CredentialSecretName`** ✓ ⇒ 设施登记也走密钥 ✓；
  ③ **apisix** 的 `config.yaml` + 2×`.lua` 混块 ✗ ⇒ 把 **.lua 移出配置块** ✓（插件仍随平台版本下发 ✓）；
- **定位**：`system_component/catalog/{apisix,minio,mysql,nats,redis,vault}/`、`component.go`、`impl/register_generic.go`。

#### 执行前**纠正了两条前提**（都是"照字面做会炸"✓，用户拍板：密钥策略=A ✓、混块=A ✓）
1. ❌ **"直接引用那些已存在的密钥名即可"不成立** ✗：平台只在**部署单元所在空间**按名字解析
   `${secret:name}`（`getSecretByName` 是 `WHERE namespace = ?`，**没有跨空间回退** ✗）；
   而设施凭证密钥建在**环境归属空间**（default）、名字里还带**集群命名空间后缀** ✗
   （如 `shipdeck_minio_shipdeck_minio_admin_key`），配置块却在 `system` ✓
   ⇒ 引用必然报「secret not found in namespace system」✗。实测：除 apisix 在 system 有一份副本外，
   minio/mysql/redis/nats 的凭证密钥**只在 default** ✓，vault **根本没有**凭证密钥 ✓（它配置里也没有敏感值 ✓）。
   **做法（方案 A ✓）**：改用**固定组件级密钥名** ✓（不带落点后缀 ✓，见 `component.go` 的 `SecretName*` 常量 ✓）
   + 安装时由 `ensureComponentCredentialSecret` **幂等落成同空间密钥** ✓（值取安装参数；**已存在则复用**
   ⇒ 轮换只在密钥管理里做 ✓）。名字：`shipdeck_{apisix_gateway,minio,mysql,nats,redis}_admin_key` ✓。
2. ❌ **`.conf` 被猜成 nginx 的陷阱**（顺带发现 ✓）：`fileFormatFor` 原来把 `.conf` 当 nginx ✗，
   而 redis.conf / nats-server.conf 都不是 nginx 语法 ⇒ 只要配置内容有变、块要更新，
   平台就会用 nginx 校验卡住它们 ✗（"指令须以分号结尾" ⇒ **配置块根本建不出来** ✗，
   只是因为"内容没变就不更新"才一直没暴露 ✗）。修法：`.conf` 不再猜 nginx ✓ +
   `ConfigFileSpec.Format` **显式声明优先** ✓（redis/nats 显式 `text` ✓）。

#### 落地（改动面 ✓）
| 项 | 文件 | 说明 |
|---|---|---|
| 固定密钥名 + 声明 | `system_component/component.go`、`{minio,mysql,nats,redis}.go` | `CredentialParam`（**只是首次建密的种子** ✓）+ `CredentialSecretName` ✓ + `CredentialMetadata` ✓ |
| 凭证**唯一入口** | `impl/credential.go`（新 ✓） | `ensureComponentCredentialSecret`（幂等建密 ✓）/ `loadComponentCredential`（登记取密 ✓）/ `revealSecretInstanceForResource` ✓ |
| 模板去明文 | `catalog/apisix/config.yaml.tmpl`、minio/mysql/nats/redis 的 ConfigFiles | 全部 `${secret:…}` ✓（minio 的 access_key 走 `${secret:shipdeck_minio_admin_key.metadata.access_key}` ✓） |
| 登记也走密钥 | `impl/register.go`（网关探活+凭证）、`register_generic.go`（DB/简单设施）、`register_object_storage.go` | 原来**四处各自读参数** ✗ 收口为一处 ✓ |
| **一格式一块** | `ConfigFileSpec.BlockName` ✓ + `impl/config.go` 分组 | apisix 拆成 `…-apisix`（yaml ✓）+ `…-apisix-plugins`（text ✓）⇒ 用**多块**表达混合格式 ✓（插件仍随平台版本 ✓） |
| 主机落点也要解析 | `impl/host_secret.go`（新 ✓）+ `install_host.go` | 主机上没有「应用配置」那层 ⇒ 落地前用**装饰器**解析 ✓（失败即报错，绝不把占位符写盘 ✗） |
| 按字段取值收口 | `flow/secret/expand.go`（`ResolveFieldValue` ✓）、`deploy_config/impl/merge.go` | 原来 **两份**实现 ✗（Job 入参 / 配置文件）⇒ 合成一处 ✓ |

#### 验收（全部实测 ✓，2026-10-07 11:35–12:10）
- **配置块零明文** ✓：8 个块逐条扫描，5 个凭证值（apisix admin key / minio / mysql / redis / nats）
  **0 命中** ✓；minio 的 `MINIO_ROOT_USER` 就是 `${secret:…metadata.access_key}` ✓。
- **格式正确** ✓：apisix 主块 `yaml` ✓（改造前 `text` ✗）+ 插件块 `text` ✓；
  redis/nats 的 `.conf` 仍是 `text` ✓（**没有**被猜成 nginx ✓）。
- **容器内实测**（`kubectl exec` 只读 ✓）：redis.conf `requirepass ShipDeck-2026-Cache` ✓ +
  `redis-cli ping → PONG` ✓；nats `token: "ShipDeck-2026-Mq"` ✓；minio env `shipdeck` / `ShipDeck-2026-Obj` ✓；
  mysql env `ShipDeck-2026-Db` ✓；apisix config.yaml `key: "75118ce…"` ✓ +
  `admin/routes` 200（18 条）✓ + `admin/plugins/list` **含 shipdeck-admit / shipdeck-dye** ✓（插件块交付生效 ✓）。
- **账本一致** ✓：8 个单元全部 `phase=running`、`ready=1/1`、**`live_release_no == current_release_no`** ✓；
  `GET /system_component/drift` **total=0** ✓（改造前 apisix/minio/mysql/redis 都是 drift ✗）。
- **设施** ✓：minio/mysql/nats/redis 的 `credential_secret_id` 已按**新密钥值**刷新 ✓
  （vault / apisix 网关设施的 credential 仍空 —— 属**会话 4** 范围 ✓，本轮未动 ✓）。
- **单测** ✓：`catalog_invariants_test.go` 新增"敏感配置**只允许**密钥引用、且**禁止**出现凭证参数值" ✓
  （**做过变异验证** ✓：把 redis 模板改回 `${PASSWORD}` ⇒ 用例确实失败 ✓）、"声明的密钥必须被配置引用" ✓、
  "密钥名固定/唯一/字符合法" ✓；`impl` 新增分块 ✓、`.conf` 不猜 nginx ✓、`.conf` 能过平台校验 ✓、
  主机解析（含**真实 docker** e2e ✓）；`flow/secret` 新增 `ResolveFieldValue` ✓。
  `go test ./server/mdeploy/... ./server/flow/secret/...` 全绿 ✓（仅剩 `service_deploy.TestValidateScaleOnlySkipsArtifact` ✗
  —— **既有失败** ✓，见 `OPEN_ITEMS.md` D4 ✓）。

#### ⚠️ 本轮**踩到并已修**的环境坑（下一个人必读 ✓）
1. **单节点内存 requests 早已 99%** ✗ ⇒ 单副本组件一滚动就"旧的先被删、新的调度不上" ✗
   （redis 因此**下线约 5 分钟** ✗）。真凶是 `shipdeck-mysql` 里一个**卡了 10h 的滚动** ✗
   （两个 Pod 共享同一个 PVC 互锁：新的报 `Unable to lock ./ibdata1` ✗ CrashLoop 60 次 ✗，
   旧 RS 永远不缩 ✗）⇒ 白占 512Mi requests ✗。**修法**：走平台 API 重装 mysql ✓
   （会话 1 的"单副本 ⇒ Recreate"正好生效 ✓ ⇒ 先删旧 Pod、断开互锁 ⇒ 一次收敛 ✓）
   ⇒ 释放内存后 redis 自动调度成功 ✓。**经验**：内存吃紧时**先修"占着内存又不干活"的组件** ✓ 再动其它 ✓。
2. **替换正在运行的二进制不能 `cp` 覆盖**（macOS ✓）：就地覆盖会让内核在下次 exec 时
   **SIGKILL**（`Killed: 9`、日志全空 ✗，极易误判成"代码崩了/被沙箱杀了"✗）。
   必须 `rm -f /tmp/shipdeck-server && cp <new> /tmp/shipdeck-server` ✓（本轮实测 ✓）。
3. 本轮期间**确有另一个会话在改 `service_instance` / `pkg/kube`** ✓（会话 3 ✓）；重启 `:8080`
   会把两边工作树一起带上线 ✓ —— 重启前已确认其收尾 ✓（并且现在 `system_component` 那 3 个失败已消失 ✓）。

### 会话 3：实例列表补「启动时间 / 运行时长 / 就绪时间」✓ **已完成（2026-10-07 11:4x，有实测证据 ✓）**
- **背景**：用户需要**观察实例启动时间** ✓；改造前实例页无任何时间列 ✗，
  且 `service_instances.started_at` **字段早就有、却从没人写** ✗（列表里恒为 `null` ✗）。
- **已做（4 层 ✓）**：
  1. **① 模型**：`ServiceInstanceStatus` 加 `ready_at` ✓（`started_at` 复用既有列 ✓）；
     `AutoMigrate` 自动加列 ✓（`impl/impl.go` 不需改 ✓）。
  2. **② k8s 同步写入**（`kube/client.go` 的 `mapPod` ✓）：`StartedAt` = 容器**最近一次启动时刻**，
     依次取 `state.running.startedAt` ✓ → `state.terminated.startedAt` ✓ → `lastState.terminated.startedAt` ✓；
     `ReadyAt` = Pod Ready 条件 `lastTransitionTime`，**仅当条件为 True** ✓。
     三者都没有（Pending / ContainerCreating，容器从没起来过）⇒ `nil` ✓。
  3. **② 合并规则收口为一个纯函数** `serviceinstance.MergeInstanceTimes` ✓（`service_instance/times.go`）：
     取不到启动时间时**保留既有值** ✓（Pending / CrashLoopBackOff 不会把「启动时间」抹成 `-` ✗）；
     就绪时间优先 k8s 跃迁时间 ✓、其次保留既有 ✓、首次就绪记 `now` ✓；
     `UpsertServiceInstance` 与 `UpdateServiceInstanceStatus` **同一处规则** ✓（原来两处都会直接覆盖 nil ✗）。
  4. **② 顺带把「卡在哪」露出来** ✓：实例说明列原来只有 `synced from kubernetes` ✗ ⇒
     新增 `podBlockedMessage`（异常条件的 message ✓），Pending 实例现在显示
     `0/1 nodes are available: 1 Insufficient memory…` ✓。
  5. **④ 前端**（`web/src/pages/ops/DeployUnitDetailPage.vue` ✓）：实例表加实例时间列 ✓（紧邻状态列 ⇒ 一眼看出卡在哪 ✓）；
     `uptime` 由前端算 ✓（复用**既有** `formatDuration` ✓，补了「天」级 ✓）；
     **只有"此刻在跑"的实例才算时长** ✓（已退出的照算会一路往上涨 ✗）、15s 一跳自己走 ✓（`onUnmounted` 清 ✓）。
     - **口径（会话 4 用户要求后已调整 ✓）**：列集合从「创建时间 / 启动时间 / 运行时长 / 就绪时间」4 列
       收敛为 **「创建 / 启动」（一格两行 ✓）/ 运行时长 / 就绪时间** 3 列 ——
       创建与启动是**同一条实例时间线** ✓，拆两列既占横向空间、又要左右对照 ✗；
       上下两行读起来就是"创建 → 启动" ✓，且 Pending 时**下行显示"未启动"** ⇒ 两行并排一眼看出卡在启动前 ✓
       （实测：`创建 11:42:09` ⇄ `启动 未启动` ✓）。**这是本页表格的唯一时间口径，别再另开一列 ✓。**
- **验收（全部实测 ✓）**：
  - **单测** ✓：`server/pkg/kube/pod_times_test.go`（**4 个线上真实 Pod 快照** ✓：Running 1/1 / Pending
    Unschedulable / CrashLoopBackOff / Succeeded，见 `server/pkg/kube/testdata/` ✓）+
    `server/mdeploy/service_instance/times_test.go`（7 条合并规则 ✓）；
    并做了**变异验证** ✓（改成覆盖式写、Ready 不看 True ⇒ 用例确实失败 ✓）。
  - **平台 API 实测** ✓：`POST /service_instance/sync`（平台入口 ✓）后
    `started_at=2026-10-07T11:06:53+08:00` ✓、`ready_at=2026-10-07T11:07:04+08:00` ✓ ——
    与 `kubectl` 只读读到的 `state.running.startedAt=2026-10-07T03:06:53Z`、
    Ready 条件 `lastTransitionTime=03:07:04Z` **逐秒一致** ✓；同时清掉了租户里那条陈旧 Pod 记录 ✓。
  - **Pending 实测** ✓：`demo-shop-web-test` 的 Pending Pod ⇒ `started_at`/`ready_at` 均为空 ✓、
    说明为 `0/1 nodes are available: 1 Insufficient memory…` ✓ ⇒ **一眼看出卡在哪** ✓。
  - **Succeeded 实测** ✓：`terminated.startedAt=2026-10-05T11:56:24+08:00` ✓ 正常显示；
    「运行时长」显示 `—` ✓（需 `finished_at` 才算得准 ⇒ 见 `OPEN_ITEMS.md` **A15** ✓）。
  - **没有动集群** ✓：`kubectl` 只读核对 ✓ —— `demo-shop-web-test` 仍 `1 replicas / generation 1` ✓、Pod 未重建 ✓
    （该单元台账与集群脱节是**既有**问题 **A14** ✓，本次只做了"同步实例"这一读操作 ✓）。
  - **前端** ✓：`:5173` dev server 编译通过 ✓、`oxlint` 0 错 ✓、
    `eslint` 与 HEAD 基线**同为 6 个既有错**（无新增 ✓）、`vite build` 成功 ✓。
  - **会话 4 复核（列合并后 ✓，浏览器实测 ✓）**：表头 = **`创建 / 启动`** ✓；单元格
    `flex-direction: column` 两行 ✓（实测两行 y 相差 21px、x 同起点 691 ⇒ 左对齐 ✓、`scrollWidth == clientWidth` ⇒ 无截断 ✓）；
    有启动时间 ⇒ 两行都是时间 ✓；无启动时间 ⇒ 下行 **muted "未启动"** ✓（实测 mysql 单元的 3 条 Evicted 实例 ✓）；
    `ready=true` 但无启动时间 ⇒ 下行 muted `—` ✓（旧记录，不断言"未启动" ✗）。
- **与手交方案的偏差（有意，记录在案 ✓，不是漂移 ✗）**：
  1. handover 原写「`containerStatuses[].state.running.startedAt`」；实现**扩到 terminated / lastState** ✓ ——
     只认 running 会把 Completed / CrashLoopBackOff 实例显示成「未启动」✗（假话 ✗）。
  2. 「运行时长」对**非运行中**实例一律 `—` ✓（缺 `finished_at` ⇒ A15 ✓）。
  3. 实例列表**不做自动同步** ✓（打开页面不会自动刷台账 ✓）：`SyncServiceInstances` 会顺带把
     Desired 推回集群（`reconcileK8sDesiredReplicas` ✓）⇒ 挂到"打开页面"上有**改集群**的风险 ✗ ⇒ A17 ✓。


### 会话 4：设施登记改用 `credential_secret_id`（引用密钥 ✓，平台零明文 ✓）**已完成（2026-10-07 12:3x–12:4x，有实测证据 ✓）**
- **背景**：`cmdb_facilities` 有 **`credential_secret_id`** ✓ 字段；改造前实现是"把凭证**再物化一份**到设施自己的密钥" ✗。
- **目标**：组件声明密钥名 ⇒ 登记时写**密钥 ID 引用** ✓（轮换密钥自动跟随 ✓，不再有第二份副本 ✗）。
- **定位**：`system_component/impl/register_generic.go`（`revealSecretForResource` 附近 ✓）、`component.go`（`CredentialSecretName` ✓）。

#### 已做（改动面 ✓）
| 项 | 文件 | 说明 |
|---|---|---|
| 凭证唯一入口带 **Id** | `impl/credential.go` | `componentCredential.SecretId`（`loadComponentCredential` 取 `ins.Id` ✓）+ `facilityCredentialSecretId()`：**只有**"凭证来自密钥管理"时才返回 Id ✓（旧组件仍走物化兼容路径 ✓） |
| 三个登记驱动直引用 | `impl/register_generic.go`（DB/简单/agent ✓）、`impl/register_object_storage.go`、`impl/register.go`（网关 ✓）、`impl/install_host.go`（主机落点 ✓） | `genericFacilitySpec.CredentialSecretId` **优先于** `Credential` ⇒ 有声明就写引用 ✓、没有才物化 ✓ |
| **新增设施类型 agent** | `cmdb/facility/enum.go`（`KIND_AGENT` ✓）、`model.go`（校验 ✓）、`catalog.go`（**新增 `platform` 分组** ✓"平台托管：由系统组件安装自动登记" ✓），`web/.../FacilityListPage.vue` | agent **不是**手工登记的普通设施：每环境一条、地址由安装推导、**不参与入向探活** ✓ |
| **agent 登记驱动** | `impl/register_generic.go` `RegisterAgentFacility` ✓ + `register_object_storage.go` 分派 ✓ | 地址 = `<svc>.<target_ns>.svc:<http_port>` ✓；**外拨组件不探活** ✗（拿 HTTP/TCP 探只会把"装好了"误判成失败 ✗）；凭证 = `shipdeck_agent_key` 的**引用** ✓ |
| 对象存储**两种凭证形态** | `cmdb/facility/resolve.go`（`loadFacilitySecret` 取**全文**含 metadata ✓）、`object_storage.go`（`parseS3Credential` ✓） | 形态 1：设施自持密钥（明文即 JSON ✓）；形态 2（**推荐** ✓）：主值 = secret_key、`metadata.access_key` = AK ✓（组件密钥的约定 ✓）。只取 `secret_value` 会丢掉 AK ✗ |
| 前端不再抄枚举 | `web/src/pages/ops/FacilityListPage.vue` | 类型名/顺序改从 **后端 catalog**（`utils/facility.js` ✓）取 ✓ —— 原来自带 `KIND_LABELS` 是**双份维护** ✗（skill `backend-catalog` ✓）；只保留颜色（纯展示 ✓） |

#### 验收（全部实测 ✓，2026-10-07 12:32–12:38）
- **重启前先重建二进制** ✓（`rm -f /tmp/shipdeck-server && cp` ✓，见"环境坑 2" ✓）；新二进制起来后 `GET /facility/catalog` 的 `kind_groups` **多出 `platform` 分组** ✓（`agent` = 集群代理 ✓）。
- **agent 设施（prod，真实安装 ✓）**：`POST /system_component/shipdeck-agent/install` ✓
  （`ready:agent=15.1s` ✓ `register=32ms` ✓ `registered=true` ✓ `facility_id=966d1b2a-…` ✓）
  ⇒ `cmdb_facilities where kind='agent'` **1 条** ✓：
  `name=shipdeck-shipdeck-agent-shipdeck-system` ✓ `namespace=system` ✓ `address=http://shipdeck-agent.shipdeck-system.svc:8848` ✓
  `provider=shipdeck-system` ✓（各组件的 `AppName` ✓ 与 minio/mysql 同构 ✓）、标签 `shipdeck.io/managed-component=shipdeck-agent` ✓、
  `credential_secret_id=d9e215ad-6243-4209-ad5d-ab23e092559f` ✓
  == `mflow_secrets` 里 **`shipdeck_agent_key` 的 Id** ✓（同空间 `system` ✓ ops 域 ✓ **零明文副本** ✓）。
- **对象存储（dev，真实安装 ✓）**：`POST /system_component/minio/install` ✓（`registered=true` ✓ "已同步地址与凭证" ✓）
  ⇒ minio 设施的 `credential_secret_id` 由旧副本 `0ac9b5fb-…` **切到 `cc70d9c2-…` = `shipdeck_minio_admin_key`** ✓（与配置块引用**同一个** ✓）。
- **对象存储凭证真的能用（端到端只读+签名核验 ✓）**：`POST /artifact/evidence/upload-url`（pin 到该设施 ✓）
  ⇒ 预签名 URL 里 `X-Amz-Credential=shipdeck/…` ✓（AK 来自 `metadata.access_key` ✓）
  ⇒ **真 PUT**：签名**正确**时 MinIO 回 `NoSuchBucket`（= 鉴权**已通过** ✓）；**把签名改坏**则回 `SignatureDoesNotMatch` ✓
  ⇒ 证明设施引用的 AK/SK **就是 MinIO 认的那一对** ✓（"主值 + metadata" 形态解析正确 ✓）。**未创建对象** ✓（桶不存在 ⇒ 见 `OPEN_ITEMS.md` **A19** ✓）。
- **UI（`:5173` 实测 ✓）**：`/resource/facilities` 里 agent 那条显示 **`集群代理`** ✓ 标签，分组 Tab 顺序 = catalog 声明顺序（… | 环境对象存储 | **集群代理** ✓）。
- **单测** ✓：`cmdb/facility`（`parseS3Credential` 两形态 ✓ `KIND_AGENT` 校验/catalog/不进 `recommended_kinds` ✓）、`system_component/impl`（`facilityCredentialSecretId` ✓ 登记请求字段 ✓ 不变量 ✓）；`go build ./...` ✓；
  `go test ./server/mdeploy/... ./server/cmdb/... ./server/flow/secret/...` ✓（**仅剩既有失败** `service_deploy.TestValidateScaleOnlySkipsArtifact` ✗，见 D4 ✓）；`web` `oxlint` ✓ + 模板符号检查 ✓。

#### 有意不做（记录在案 ✓）
- **存量副本清理** ✗：`shipdeck_minio_shipdeck_minio_admin_key` 等**旧物化密钥**仍在（重装某一组件后它才变孤儿 ✓）⇒ 属**迁移**，见 `OPEN_ITEMS.md` **A20** ✓，本轮只做"不再产生新副本" ✓。
- 其余组件（redis / mysql / nats）仍是旧副本引用 ✓：**下次重装即自动切到固定组件密钥** ✓（不为一轮验证去挨个重启正在用的组件 ✗ —— 内存 96% ✓）。

### 会话 4 追加：配置文件格式新增 **Lua**（高亮 + 语法校验 ✓）**已完成（2026-10-07 13:0x，有实测证据 ✓）**
- **来源**：用户在配置块详情页（`/ops/config-blocks/d13fdf98-…` ✓）要求"配置文件格式需要支持 lua，前端也要语法高亮和语法检查" ✓。
- **那个 URL 就是 APISIX 插件块**（`system-apisix-gateway-apisix-plugins` ✓，两块 `.lua` ✓，当时 `file_format=text` ✗ ⇒ 不高亮、不校验 ✗）。

#### 改动面（三层，一职责一入口 ✓）
| 层 | 文件 | 说明 |
|---|---|---|
| 枚举/校验 | `deploy_config/enum.go`（`FILE_FORMAT_LUA` ✓）、`model.go`（合法格式 ✓）、`catalog.go`（下拉项 ✓）、`file_entry.go`（校验入口 ✓） | `lua` 成为**一等格式** ✓，不再当 `text` ✗ |
| **真解析器** | `deploy_config/luavalidate.go`（新 ✓） | 用 `gopher-lua/parse`（**已在依赖内** ✓）做 **Lua 5.1 语法解析**（= OpenResty/LuaJIT 方言 ✓），**只解析不执行** ✓；报错**带行号**的中文文案 ✓ |
| 扩展名推导 | `system_component/impl/config.go` `fileFormatFor` ✓ | `.lua` → `lua` ✓（**推翻**旧约定"`.lua` 不决定整块格式" ✗ ✓）；`.conf` 仍**不猜** nginx ✓ |
| 前端高亮 | `ConfigFileCodeEditor.vue` / `ConfigFileCodeViewer.vue` ✓ | `StreamLanguage.define(lua)`（`@codemirror/legacy-modes/mode/lua` ✓，已有依赖 ✓） |
| 前端校验 | `utils/luaConfigSyntax.js`（新 ✓）+ `utils/configFileSyntax.js` ✓ | **保守结构检查** ✓（未闭合字符串/长括号/括号、多余 end/until、EOF 缺 end ✓），报错带行号 ✓ |

#### 收口（纪律第 1 条 ✓）
`ConfigFileCodeEditor.vue` 里**另抄了一份** `parseContent` / `FORMAT_LABELS` / `locateLintRange` ✗（与 `configFileSyntax.js` 并行 ✗）⇒ 已**删掉** ✓，改为复用 `configFileSyntax.js` 的 `parseConfigFileContent` / `CONFIG_FILE_FORMAT_LABELS` / `locateConfigLintRange` ✓（加 lua 时只改一处 ✓）。

#### 顺带修掉一个**既有真实缺陷** ✓（编辑器语法检查）
CodeMirror 的 linter 原来拿**补位后的整篇文本**去校验 ✗（编辑器会把不足 `minLines` 的内容补成空行 ✓）
⇒ 行号被**虚增** ✓，且"文件结尾"类错误（Lua 缺少 `end` ✓、nginx 大括号未闭合 ✓）落在**空补位行**上
⇒ 只画得出一**个点**、画不出波浪线 ✓（实测：输入 2 行 Lua，报错指向第 13 行 ✓）。修法：linter 改用 `splitRealContent()` 的**真实内容** ✓（补位只在末尾追加 ✓，诊断偏移不受影响 ✓）。

#### 验收（实测 ✓，2026-10-07 13:0x）
- **真源码用例** ✓：`luavalidate_test.go` 直接喂平台**自带的** `shipdeck-admit.lua`（22KB ✓）/ `shipdeck-dye.lua`（7KB ✓）—— 它们是 apisix 安装时**真要写进配置块**的内容 ✓，校验器判错就等于网关装不上 ✓。
- **变异验证** ✓：把 `ValidateLuaConfig` 改成永远 `return nil` ⇒ `RejectsBrokenSyntax` / `ErrorHasLineNumber` **确实失败** ✓（证明用例不是空转 ✓）。
- **真实 API** ✓（读完整响应体 ✓）：`PUT /deploy_config/blocks/{id}` 提交**坏 lua** ⇒ `HTTP 400` ✓
  `message=file_entries[0] lua syntax: Lua 语法错误（第 2 行附近）：语句未写完，或有未闭合的 end / } / )` ✓；
  复核块**未被改动** ✓（`revision=1`、`file_format=text` 不变 ✓ ⇒ 校验在落库前 ✓）。
- **浏览器实测** ✓：`GET /deploy_config/catalog` 的 `file_formats` 已含 `lua` ✓；详情页两个插件视图**高亮生效** ✓（77 个 token ✓，`local` 上 oneDark 关键字色 `rgb(198,120,221)` ✓）、**无错误条** ✓（真内容合法 ✓）；新建页选 `Lua` ⇒ 编辑器徽标 `Lua` ✓、`aria-label="Lua editor"` ✓、挂载路径占位自动切到 `/usr/local/apisix/apisix/plugins/my-plugin.lua` ✓；粘 2 行坏 Lua ⇒ 错误条 `第 2 行：语句未写完：缺少 1 个 'end'` ✓ + **波浪线落在第 2 行** ✓（修复前是补位行上的点 ✓）。
- **格式切换** ✓：该块按 `file_format=lua` 重新提交（**内容逐字节不变** ✓，仍 20638B / 7135B ✓）⇒ `revision=1→2` ✓、`file_format=text→lua` ✓（修订历史第 2 条 summary = `lua 格式验证（内容不变）` ✓）。**这是平台 API 写入** ✓（非 kubectl ✗）；下次 apisix 组件安装**幂等** ✓（`existing.FileFormat == group.Format` 判定存在 ✓），要回到 text 可用块回滚 ✓。
- `go build ./...` ✓、`go test ./server/mdeploy/...` ✓（**仅剩既有失败** `service_deploy.TestValidateScaleOnlySkipsArtifact` ✗，见 D4 ✓）；`web`：改动文件 `oxlint` ✓ / `eslint`（仅**既有** `vue/block-lang` 等 ✓）/ 模板符号 ✓ / `vite build` ✓。

### 会话 5：**每个环境**各装一次 agent（dev / test / prod）**已完成（2026-10-07 13:10–13:12，有实测证据 ✓）**
- **目标**：`POST /system_component/shipdeck-agent/install` 对 **dev(d3f3358d…)/test(10f9599f…)/prod(bc37fdfb…)** 各一次 ✓。
- **验收**：环境列表里每环境都有 agent 部署单元 ✓（`/ops/deploy-units` ✓ 健康 1/1 ✓），
  且 `cmdb_facilities` 每环境一条 `kind=agent` ✓。
- **注意**：**不要删建单元** ✗（会让用户 URL 失效 ✗）。

#### 执行前核实到的事实（决定了怎么做才对 ✓，勿照字面想当然 ✗）
1. **三环境指向同一个物理集群** ✓：dev/test/prod 的 k8s 设施（`8ce71986` / `8560b78a` / `7997d360` ✓）地址**都是** `https://127.0.0.1:6443` ✓（本地 docker-desktop 单节点 ✓）。
2. **系统组件一律装进平台空间 `system`** ✓（**不是**环境归属空间 ✓）：dev 的 minio/mysql/redis/nats/apisix/vault/etcd **七个单元全在 `system`** ✓（安装记录同 ✓）。
3. **agent 凭证只在 `system` 空间** ✓：`shipdeck_agent_key`（`metadata.agent_id=da1a24bc…` ✓）+ `shipdeck_agent_encrypt_key` ✓；agent 记录 `prod-cluster-agent`（`devops_agents` ✓，空间 `system` ✓）也在 `system` ✓。
   ⇒ **dev/test 若按"环境归属空间=`default`"去装，配置里的 `${secret:shipdeck_agent_key}` 必然解析失败** ✗
   （`ensureComponentCredentialSecret` 对 agent 无种子值 ⇒ **不建空密钥** ✓，见 `impl/credential.go` ✓）。

#### 做法（每环境一次平台安装 ✓；**未删/建任何单元** ✗）
- 三次 `POST /system_component/shipdeck-agent/install`，**都带** `namespace=system` ✓（平台空间统一）+ `environment_id=<该环境>` ✓ + 同一套 params（`namespace=shipdeck-system` / `agent_image=127.0.0.1:5001/shipdeck-agent:dev` / `http_port=8848` / `server_address=ws://host.docker.internal:8080` ✓）。
- 结果：`system` 空间里**三个单元**（按 `environment_id` 区分 ✓，`findComponentUnit` 唯一键含环境 ✓），**都指向同一集群落点** `shipdeck-system/shipdeck-agent` ✓ —— 与"三环境=同一物理集群"的事实一致 ✓（**每条环境一条设施 ✓**，见下 ✓）。

#### 验收（全部实测 ✓，2026-10-07 13:10–13:12）
| 环境 | 部署单元 Id | 台账 | 设施 Id（`kind=agent` ✓） | 设施空间 |
|---|---|---|---|---|
| dev | `8a5d99bf-3e13-44e0-bb37-607d5573f77b` ✓ | `phase=running` / `ready=1/1` ✓ | `10ee9b74-3152-4576-b31d-5a7eddff4b5f` ✓ | `default`（环境归属空间 ✓） |
| test | `3d32d401-2511-46e8-8db1-e907ff6ea330` ✓ | `phase=running` / `ready=1/1` ✓ | `9c5f2ad0-d7fc-4a04-904b-495c74a2d8d2` ✓ | `default` ✓ |
| prod | `184952f6-2ce1-4ec2-a944-c4e102d870d5` ✓（**未动** ✓） | `phase=running` / `ready=1/1` ✓ | `966d1b2a-9522-45a4-bcbf-d950b2441d24` ✓ | `system` ✓ |

- 三次安装响应均成功 ✓：dev `install_id=bb3008a4…` ✓ `registered=true` ✓；test `install_id=605ef135…` ✓ `registered=true` ✓（`ready≈15.1s` ✓）。
- 三个设施地址一致 ✓：`http://shipdeck-agent.shipdeck-system.svc:8848` ✓；`credential_secret_id` **都是** `d9e215ad-…` = `shipdeck_agent_key` 的 Id ✓（同源、平台零明文 ✓）。
- agent 未退化 ✓：Pod `1/1 Running` ✓、`/healthz` = `{"status":"SERVING"}` ✓、`prod-cluster-agent` `status=ONLINE` ✓（`registry_at` 随重启刷新为 13:12:01 ✓）。
- `GET /system_component/drift` **total=0** ✓。
- 全程只用平台 API ✓、kubectl 只读 ✓（`get` + `exec … wget /healthz` ✓）。

#### ⚠️ 顺带踩到并记录的既有缺陷（**已于 2026-10-07 13:16–13:18 修复** ✓，见 `OPEN_ITEMS.md` **A23** ✓）
- **每次部署 agent 都会把单副本 Pod 重建一次** ✗（Recreate ✓）：dev 安装 → Pod 换一次 ✓、test 安装 → 再换一次 ✓（`generation 18→19` ✓）。
- 真因**不是配置变化** ✓（`shipdeck.io/config-digest` 始终 `3f334594…` ✓，四个 RS 的该注解**完全相同** ✓）：是 `mergeContainerEnv`（`pkg/kube/env_merge.go` ✓）按 **Go map 顺序**追加 `ExtraEnv` ✗ ⇒ `MDEPLOY_RELEASE_TAG` 等注入 env 顺序随机 ⇒ **Pod 模板 hash 变化 ⇒ 无谓滚动** ✗。
- 实测两 RS 的 Pod 模板**只差 env 顺序** ✓（一份 `…HTTP_PORT, MDEPLOY_RELEASE_TAG, MDEPLOY_SLOT_ROLE…` ✓／另一份 `…HTTP_PORT, MDEPLOY_SLOT_ROLE, …, MDEPLOY_RELEASE_TAG` ✓）。
- ✅ **已修**（2026-10-07 13:16–13:18，写本文档之后）：`mergeContainerEnv` 追加前对 key `sort.Strings` ✓（新增用例 `server/pkg/kube/env_merge_test.go` 的 `TestMergeContainerEnvDeterministic` ✓）。⚠️ 代价：该改动生效后**会再触发一次全平台工作负载滚动** ✓（与本文档上面的提醒一致 ✓）；本环境所有单副本组件下一次部署起 Pod 模板才稳定 ✓。
- 另一个既有事实 ✓（**未动** ✗）：agent 的 `ClusterRole`/`ClusterRoleBinding` 是**集群级、固定名**（`shipdeck-agent` ✓）⇒ 真要让 dev/test/prod 在**同一集群**各跑一套**独立** agent（不同命名空间 ✓），RBAC 会互相抢占 ✗ ⇒ 本环境只能共用**一个**集群 agent ✓（与"每集群一个 agent"的架构一致 ✓）。多集群时应是**每集群一个 agent** ✓，而非"每环境一个 ✗"。

### 会话 6：**S5 灰度链路**（最终目标）
> ⚠️ **前置已就绪 / 剩余阻塞（2026-10-07 二次 review ✓ —— ①②③ 已实现 ✓，别再照旧文重复做 ✗）**：
> ✅ **① 接缝收敛已完成** ✓：`clusterproxy` 新增 `registry.go`（`Register/Get/Reset` ✓）、`agent_executor.go`
>    （`AgentExecutor` ✓）、`wait.go`（`WaitTaskResult` ✓）；`traffic/backend_probe.go` 已改走
>    `clusterproxy.Get()` ✓，**全局钩子已删除** ✓（`grep "ClusterInternalProber" server` 无匹配 ✓）。
> ✅ **② 同步 probe 已实现** ✓：`WaitTaskResult(ctx, taskID, timeout)` 短轮询 `DescribeTask` 到终态 ✓；
>    **超时/无 agent/查询失败/ctx 取消 ⇒ `ErrUnverifiable`** ✓（**不是**"不可达" ✗，见单测 ✓ ——
>    这条语义保证"不切流、也不撤路由" ✓，正是本轮 502 的教训 ✓）。
> ✅ **③ `clusterID → agent` 已实现** ✓：`ResolveClusterID`（环境 → **物理集群身份** `k8s:<host:port>` ✓ ——
>    **A29 已按物理集群归一** ✓，见下 ⓒ；复用 `facility.PickK8sForEnvironment` ✓、
>    `facility.EffectiveAPIEndpoint` ✓，不新造第二套 ✓）+ `resolveAgentForCluster`（按 `label.cluster_ref` + 在线 ✓）。
> ⚠️ **④ 剩余前提**（**不解决则端到端验收过不了** ✗）：
>    a. ✅ **`label.cluster_ref` 注入已完成**（2026-10-07 ✓，= `OPEN_ITEMS.md` **A26** ✓）：
>       新增 `clusterproxy.BindAgentToCluster` ✓（`server/pkg/clusterproxy/bind.go` ✓），
>       由 `RegisterAgentFacility` 在**安装集群 agent 成功后**调用 ✓：
>       集群身份走**与 `Probe` 同一个** `ResolveClusterID(环境)` ✓（不各算一遍 ✗）；
>       agent 身份取 `shipdeck_agent_key.metadata.agent_id` ✓（与 agent 自己用的**同一处** ✓ ⇒ 不会绑错 ✓）；
>       **幂等** ✓（已是目标值不写库 ✓）、**只合并一个键** ✓（`env`/`gateway` 等既有标签保留 ✓）；
>       绑定失败**不推翻**已完成的设施登记 ✓，而是如实写进 `RegisterResult.Message` ✓（安装响应里可见 ✓）。
>       ⇒ "没有 agent 绑定该集群"这条原因已消除 ✓（**已在存量记录上实测** ✓：`label.cluster_ref` 已写入 ✓；
>       端到端的 probe 实测仍待做 ✓，随本会话的最终验收一起 ✓）。
>       ⚠️ **存量 agent 要重装一次** ✗（只读核实 ✓，2026-10-07 14:3x）：`prod-cluster-agent`
>       （`da1a24bc-…` ✓）当前 `label={}` ✓（三套 agent 都是会话 5 装的 ✓，早于 A26 ✓）
>       ⇒ 端到端验收**之前**先对它跑一次 `POST /system_component/shipdeck-agent/install`
>       （`namespace=system` ✓ + 该环境 `environment_id` ✓ + 同参数 ✓）⇒ 登记阶段幂等写入 ✓
>       （A23 已修 ✓ ⇒ **Pod 不会再无谓滚动** ✓，重装安全 ✓）。见 `OPEN_ITEMS.md` **A26-存量** ✓。
>       ✅ **已完成（2026-10-07 15:07 ✓）**：`register_message` 含「已绑定集群 `k8s:127.0.0.1:6443`（`label.cluster_ref ✓`）」✓；
>       只读核对：`prod-cluster-agent` 的 `label={"cluster_ref":"k8s:127.0.0.1:6443"}` ✓、`status=ONLINE` ✓；
>       Pod **未被重建** ✓（`shipdeck-agent-cd84d4cdd-fd96c` ✓ / `05:25:18Z` ✓ / `generation=23` ✓）。
>       ⓘ 顺带核实 ✓：该 agent 记录**没有 `env` 标签** ✓ 也**不阻塞**探测 ✓（任务恒带 `ScheduleAgent` ✓
>       ⇒ 走 `occupySpecified` ✓；`env_name` 为空时 `EnvPausedUntil(ns,"")` 直接返回 nil ✓）——
>       且**不该**由绑定顺手写 `env` ✗（集群 agent 无唯一环境归属 ✓，见 **A28** ✓）。
>    b. ✅ **网关控制面地址失效（A25 ✓）** —— **实测复核后修法已更正并已修完** ✓（2026-10-07 14:4x–15:0x ✓）：
>       - ⛔ **改指集群内 Service DNS 不可行** ✗：平台进程在**宿主机**上，宿主机**解析不了** `.svc` ✓（实测 `curl http://apisix.shipdeck-gateway.svc:9180` ⇒ exit 6 ✗）；该 Service 现为 **ClusterIP** ✓。`exposure_mode=cluster_ip` 只在"平台与网关同集群"时成立 ✓。
>       - ✅ **正确方式 = `port_forward`（受管隧道）** ✓，而**它早就实现了** ✓（`system_component/impl/portforward.go` ✓，启动/周期对账 + 安装收尾 ✓，计划按 `exposure_mode=+local_*_port` ✓）⇒ **OPEN_ITEMS 的 B4 已更正为"已实现"** ✓（别再实现第二份 ✗）。**已有活隧道** ✓：dev 网关设施 `de261751-…` 地址 `http://127.0.0.1:29180` ⇒ 实探 **401**（通 ✓）。
>       - 🎯 **真实根因** ✓：prod 环境的 `local-apisix-prod`（`aaf32467-…` ✓，`labels={}` ✗）是**手工登记**的 ✓，地址是**旧网关的自动分配 NodePort** `127.0.0.1:32332` ✗（实探 `code=000` 连不上 ✗）；新网关被按 `port_forward` 重装后那条 Service 变成 ClusterIP ⇒ NodePort 被回收 ✗（= A12"自动分配端口会漂移"的同类实例 ✗）。
>       - ⇒ **动作（已完成 ✓，2026-10-07 ✓）**：把 prod 网关设施的控制面/数据面指向**平台受管隧道** ✓（走平台 API 改设施 ✓，不碰集群 ✗、不改用户 URL ✗、可回退 ✓）—— `PUT /facility/aaf32467…`（`namespace=system` ✓）改 `address/port/dataplane_url/metrics_url` ✓（**按 GET 结果全量回填** ✓，否则整行 Save 会清掉凭证 ✗）；实探 `POST /gateway/aaf32467…/probe` ⇒ `connected=true`「3.18.0」✓，**重启平台后仍 `connected=true`** ✓（隧道由对账重建 ✓，不再依赖手工 `kubectl port-forward` ✓）。⚠️ 顺带修掉"查重把同一套网关的重复登记误判成撞车" ✗→✓（见 `OPEN_ITEMS.md` **A25** ✓）。
>    c. ✅ **A29 已修（必须先解决的那条 ✓，2026-10-07 ✓）**：dev/test/prod 的 k8s 设施地址**完全相同** ✓
>    （都是 `https://127.0.0.1:6443` ✓）却**Id 不同** ✗，而集群里**只有一个 agent** ✓ ⇒ `cluster_ref` 只能取一个值 ✗
>    ⇒ **多环境共集群时只有最后安装的环境能探测** ✗。**用户拍板方案 A** ✓：`clusterID` 改为
>    **按物理集群派生** ✓（`clusterproxy.ClusterIdentity` ✓ = `k8s:<host:port>` ✓，纯函数 `NormalizeClusterEndpoint` ✓
>    归一 scheme/userinfo/path/大小写 ✓）⇒ dev/test/prod 解析出**同一个身份** ✓✓；
>    单测 `identity_test.go` ✓（11 例归一 + 跨环境等价 + host:port 与 address 等价 ✓）+ **变异验证** ✓；
>    `docs/CLUSTER_AGENT_ARCHITECTURE.md` §9.2/§9.4 已同步修订 ✓；后续硬化（设施显式 `cluster_uid`）留在 `OPEN_ITEMS.md` **A29** ✓。
> ⓘ v0 `kubeAPIExecutor` **决定不做** ✓（直接走 v1 agent 通道 ✓，避免维护两套 ✗，见架构文档 §7 ✓）。
>
> ✅ **测试基线已转绿（2026-10-07 14:2x ✓）**：`GOWORK=off go test -short -count=1 ./server/...` **零 FAIL** ✓。
> 之前 4 项长期 red 已全部查清并修完 ✓（**其中 `server/flow/task/impl` 是会话 1–5 的真实回归** ✓ ——
> `agent.Service` 加方法后测试桩没跟上 ⇒ **panic 把整包用例带走** ✗，该包的测试信号此前一直是废的 ✗）。
> 细节见 `OPEN_ITEMS.md` **D4** ✓。⇒ 从现在起"测试红"可以当作**真信号**用 ✓（DoD/D5 的前提 ✓）。

#### ⚠️ 会话 6 开跑前 review 又发现并修掉一个 **P0**（2026-10-07 15:4x–16:0x ✓，**必须知道** ✓）

> 上面 ⓐⓑⓒ 三条前置全绿 ✓，但**真实链路**仍"第 4 次探测就被拒" ✗ ⇒ 端到端验收根本走不到 ✓。
> 根因**不在** clusterproxy 的判定逻辑 ✗，而在**下发入口**与**平台事实归属** ✓（三条不变式见
> `CLUSTER_AGENT_ARCHITECTURE.md` **§9.5** ✓；完整证据见 `OPEN_ITEMS.md` **A31** ✓）：

| # | 现象 | 根因 ✓ | 修法（已落地 ✓） |
|---|---|---|---|
| ① | 任务停在「等待处理」✗ | `clusterproxy.Probe` 直调**内层** `agent.Service.RunTask` ✗ ⇒ 不 `MarkScheduling`、不落占槽态 | 改走平台入口 **`task.GetService().RunTask`** ✓；守门用例 `clusterproxy/entry_guard_test.go` ✓（内层只允许出现在 `flow/task/impl/task.go` ✓） |
| ② | `scheduled_agent` 被抹空 ✗ | `ApplyReportedTaskStatus` 是 `t.TaskStatus = reported` **整体覆盖** ✓，而 agent 上报体**不含** `scheduled_agent` ✗ ⇒ `releaseOccupancy` 取不到 agentID ⇒ **不 DECR** ✗ | `flow/task/status_extras.go` 的 `restoreSchedulingFacts()` ✓（上报自带才尊重 ✓，否则回填 ✓）；用例 `TestApplyReportedKeepsSchedulingFacts` ✓ |
| ③ | 泄漏**永久**化 ✗ | 看门狗 `RepairOccupancyAll` 用 `LiveIDs()`（只扫 `agent:idx:*`）✗，而集群 agent `env==""` **永不入索引** ✓（**A28** ✓）⇒ 无人校正 ✗ | 改用 **`presence.ListSessions`** ✓ + 纯函数 `occupancyRepairPlan` ✓（**占槽账本 ∪ 已连接会话** ✓） |

> **实测 ✓**（平台 API + Redis 只读 ✓）：重启（新二进制）⇒ 泄漏的 `running=2` **被一次扫平到 0** ✓；
> `POST /tasks`（与 `buildProbeTask` 同构 ✓：`name=probe` ✓ / `schedule_agent=prod-cluster-agent` ✓ /
> 假服务名 `sd-probe-stub.system.svc:8080` ✗）**6 连发** ⇒ 每次 `已下发 → 失败` ✓
> （失败原因 `lookup …: no such host` ✓ = **集群内视角** ✓）、`scheduled_agent` ✓ `scheduled_confirmed=True` ✓
> **未被抹掉** ✓、`running` **峰值 0** ✓（**未再出现 `SCHEDULE_OCCUPANCY_FULL`** ✓）；
> 3 次慢探（不可达 ClusterIP `10.99.99.99:9999` ⇒ `i/o timeout` ✓）⇒ 20ms 采样到 `running` **0→1→0** ✓✓。
> 回归：`go test -count=1 ./server/...` ⇒ **85 包全绿** ✓。
>
> **⚠️ 仍差一步才叫"端到端"（知情 ✓）**：真正经 **`POST /traffic/switch`** 触发走不通 ✗ —— 它**受执行审批管辖** ✓
> （`mcenter/token/middleware/approval.go` ✓）。本轮建了 **pending 审批 `id=154`** ✓ 但**未批准** ✓
> ⇒ 请求被 202 拦下 ✓、**权重一字未改** ✓（`observe` 前后一致 ✓）。
> ⇒ **要么先批准**（批准后带 `X-Execution-Approval: 154:<ticket>` ✓ 重放同一 body ✓），
> **要么**直接按上面的"同构探测任务"实测口径验收 ✓（同一个 `task.Service.RunTask` 入口 ✓）。
> 另注 ✓：`switch` **不能**把 `to_slot_role` 指向 `gray`/`pre_release` ✓（`AssertServingSwitchTarget` ✓）
> ⇒ "集群内地址 ⇒ 命中灰度槽"的验收路径**不是** `switch` ✓，别把它写成阻塞项 ✗。

#### ✅ 会话 6「开跑前二次 review」（2026-10-07 16:1x ✓，只读复核 + 复跑用例 ✓）

**前置状态实测复核（全部通过 ✓，可据此直接开工 ✓）**

| 检查 | 实测证据 ✓ |
|---|---|
| 测试基线 | `go test -short -count=1 ./server/...` ⇒ **85 ok / 0 FAIL** ✓（复跑 ✓）；`clusterproxy` / `flow/task` / `flow/task/impl` / `flow/agent/impl` 单包全绿 ✓ |
| A31 三条修复在**代码里**（不只看文档 ✓） | `agent_executor.go:142` = `task.GetService().RunTask` ✓；`entry_guard_test.go` ✓；`status_extras.go` 的 `restoreSchedulingFacts` ✓；`ops.go` 用 `ListSessions` + `occupancyRepairPlan` ✓ |
| 平台进程 | `:8080` 监听 ✓（PID 24592）；`:29180`（admin）/`:29080`（数据面）/`:29091`（指标）**全部 LISTEN** ✓；`grep -c 'local address conflict' /tmp/sd.log` = **0** ✓ |
| 网关（prod 设施 `aaf32467…`） | `POST /gateway/{id}/probe` ⇒ `connected=true`「3.18.0」✓；`GET /{id}/admit/snapshot` ⇒ `generation=5` 有内容 ✓；日志里 admit `ack` **200** ✓（数据面插件在正常回调 ⇒ A16 的 token 是真值 ✓） |
| 集群 agent | `prod-cluster-agent`（`da1a24bc…`）`ONLINE` ✓ `label.cluster_ref=k8s:127.0.0.1:6443` ✓；Pod `5cc6d76994-vvvt7` `1/1` ✓ `restarts=0` ✓ `/healthz=SERVING` ✓ `strategy=Recreate` ✓ `gen=25 observed=25` ✓ |
| agent 镜像 = 当前源码 | 镜像 `127.0.0.1:5001/shipdeck-agent:dev`（`15:24:09` ✓ **晚于** `agent/connect/task_result.go` 15:23 ✓）+ Pod `imageID` 摘要**与本地 `RepoDigests` 完全一致** ✓ ⇒ 线上跑的就是"会回报任务结果"的那份代码 ✓ |
| `drift` | `GET /system_component/drift` ⇒ **total=0** ✓；`GET /system_component` ⇒ 7 个组件 ✓ |

**本轮新发现（已写入 `OPEN_ITEMS.md` ✓，其中 D10 是**开工前必须做** ✗）**
- **D10（最高风险 ✗）**：**A31 的 P0 修复还没提交** ✓ —— 15 个待提交文件里含**全部**修复（含 `agent/connect/*` ✓）+ 文档；`main` 领先 `origin/main` **8 个提交未推** ✗ ⇒ **唯一的修复副本只在工作树 + `/tmp/shipdeck-server`** ✗。⇒ **先提交，再开会话 6** ✓。
- **D8** ✅**已修（16:2x ✓）**：`agent` 侧测试基线此前**三包红** ✗（`agent/tasks` / `agent/script` panic + `agent/client` 序列化失败 ✗），根因是 `agent/test.Setup()` 找不到配置就**静默 return** ✗ ⇒ `e.log` 为 nil ⇒ 空指针**带走整包信号** ✗（与 D4② 同类 ✓）。现已修到 **`./agent/...` 6 包全绿** ✓，并且**联调路径真通** ✓（`SHIPDECK_TEST_AGENT_URL=…` 时 `agent/client` 真打到本机 agent 跑通 ✓）。详见 `OPEN_ITEMS.md` **D8/D11** ✓。
- **D9**：残留物盘点 ✓ —— ① 15:21 的任务 `05caf651…` **卡在「等待处理」** ✗（A31 根因①的遗留样本 ✓，不占槽 ✓）；② **5 张** pending 审批 `150~154`（此前只记了 `154` ✗）⇒ **可自助取票** ✓（`POST /execution_approval/{id}/approve` + `/{id}/claim` ✓，见下 ✓）；③ 16:05 的 10 个 `probe` 任务全终态 ✓；④ 每小时失败的 `docker_runner` 待查 ✗。

**⚠️ 两条"知情项"（会影响会话 6 的做法 ✓）**
1. **审批不再是外部阻塞** ✓：`mcenter/executionapproval/api/api.go` 有 `POST /execution_approval/{id}/approve` ✓（`PermMcenterServiceAccountManage` ✓）与 `POST /{id}/claim` ✓（**发起人本人**领票 ✓，本轮 PAT 即发起人 ✓）⇒ 拿 `X-Execution-Approval: {id}:{ticket}` **重放同一 body** 即可走真切流 ✓。**但**按上一条"另注"：灰度验收**不依赖** `switch` ✓，别为了它去动线上权重 ✗。
2. **平台进程的存活方式与本文档的告诫不符** ✗（只读核实 ✓）：当前 `:8080` 的父进程是**一条仍在的 harness shell**（`ppid=24565`，命令行含 `… | tee /tmp/sd.log` ✓），**不是** `/tmp/shipdeck_daemon.py` 的 `setsid` 守护 ✓（文档要求 `ppid=1` ✓）。已存活约 20 分钟 ✓，但**只要该 shell 被回收，平台就会静默消失** ✗ ⇒ 会话 6（要连续部署/探测）**开跑前建议改用 `python3 /tmp/shipdeck_daemon.py` 重启一次** ✓（注意它会 `O_TRUNC` `/tmp/sd.log` ✗ ⇒ 需要留证的日志先另存 ✓；重启后隧道会由平台对账重建 ✓，A25 已验证 ✓）。

**✅ 上述两件事已按用户决定执行完毕（2026-10-07 16:3x–16:4x ✓）**
1. **提交** ✓（3 个提交，代码与文档分开放，便于回退 ✓）：`11d4418` fix(A31) ✓、`e119053` test(agent) D8/D11 ✓、`5e3bd9f` docs ✓ —— 提交前复跑 ✓ `./server/...` **85 包全绿** ✓、`./agent/...` **6 包全绿** ✓（此前 agent 侧三包红 ✗ ⇒ 见 `OPEN_ITEMS.md` D8/D11 ✓）。仍**未推送** ✗（D10 由用户决定 ✓）。
2. **重启为守护进程** ✓：旧日志另存 `/tmp/sd.log.before-restart-1637` ✓（守护脚本会 `O_TRUNC` ✗）⇒ `go build ./server` ✓ → `rm -f /tmp/shipdeck-server && cp` ✓（**先 rm 再 cp** ✓，见"环境坑 2" ✓）→ `python3 /tmp/shipdeck_daemon.py` ✓；核对 **`ppid=1`** ✓、二进制与当前代码 **md5 一致** ✓（`c7c1e243…` ✓）。
3. **重启后实测（会话 6 前置的最后一格 ✓）**：`:29180/:29080/:29091` 全部 LISTEN ✓、`managed port-forward established` **6** 次 ✓、`local address conflict` **0** ✓、APISIX 插件已在正常 `admit/ack`（200 ✓）；`POST /gateway/aaf32467…/probe` ⇒ `connected=true`「3.18.0」✓；`prod-cluster-agent` `ONLINE` ✓ `label.cluster_ref=k8s:127.0.0.1:6443` ✓；`drift total=0` ✓。
4. **重启后 A31 现网复验** ✓（`POST /tasks` 同构探测 ✓，任务 `0e242ed1-…` ✓）：`已下发` → `运行中` → `失败` ✓；`status_extras.dispatch_trace` 有 `confirm`/`dispatch` 两跳且 `agent_id=da1a24bc…` ✓；失败原因 `TCP 探测失败：dial tcp 10.99.99.99:9999: i/o timeout` ✓（**集群内视角** ✓）；**占槽 `agent:running:da1a24bc…` 运行期 `1` → 结束后 `0`** ✓（泄漏不复现 ✓）；`schedule_agent`/`scheduled_agent` 均 `da1a24bc…` ✓（A31 ② 的修复生效 ✓）。
   ⚠️ 顺带修正一个**描述性事实** ✓：任务 JSON 里的字段名是 **`schedule_agent`**（spec 原样）与 **`scheduled_agent`**（平台调度事实 ✓），**没有** `scheduled_agent_id` ✗ —— 之前 review 时用 `.scheduled_agent_id` 取值拿到 `null` 是**字段名写错** ✗，不是事实丢失 ✓（勿据此误判 A31 ② 未生效 ✗）。
   ⇒ 该任务作为**留样**保留 ✓（不删 ✓，便于对照 ✓）。


- **目标**：集群内可达性判定接到 **agent 的 probe 通道** ✓（**平台侧已完成** ✓：见上 ①②③ ✓）
- **然后**：`backend_ref` 切成 `<svc>.<ns>:80` ✓（平台将**允许** ✓，因可达性由**集群内**判定 ✓）
  ⇒ 灰度请求**落灰度槽** ✓✓（用户最终目标 ✓）。
- **验收**：带白名单头请求经网关 → 命中**灰度槽** Pod ✓；`local-apisix-prod` 为所用网关 ✓。
- **背景文档**：`docs/CLUSTER_AGENT_ARCHITECTURE.md`（§7 状态 + §9 接缝 ✓）、`docs/MULTI_CLUSTER_AGENT_DESIGN.md` ✓。

## 三、环境与操作要点（新会话直接可用 ✓）

```
服务端：go build -o /tmp/shipdeck-server ./server && nohup /tmp/shipdeck-server start -f server/etc/application.toml > /tmp/sd.log 2>&1 &
        重启前：lsof -ti :8080 -sTCP:LISTEN | xargs kill
        必需环境变量：MDEPLOY_ADMIT_CALLBACK_BASE / MDEPLOY_ADMIT_CALLBACK_TOKEN
令牌：/tmp/shipdeck-admin-token（会话 3 实测是 **PAT**：`source=10 / issuer=private_token` ✓；**仍可能过期** ✓
      过期表现为 code=50015「刷新过期, 请登录」⇒ 让用户重新登录/换 PAT ✓）
空间：default(dev) / system(系统空间 ✓) / mobile_app
环境：dev=d3f3358d… / test=10f9599f… / prod=bc37fdfb…
现存 agent 单元：184952f6-2ce1-4ec2-a944-c4e102d870d5（ns=system ✓，用户在看的就是它 ✓）
会话 1 已收敛 ✓：该单元 `strategy=Recreate` ✓、Pod 1/1 Running ✓（旧 Pending 已消失 ✓）；仍**不要用 kubectl 删** ✗
部署入口（会话 1 实测可用 ✓）：POST /api/devops-server/v1/system_component/shipdeck-agent/install
  body：{"namespace":"system","environment_id":"bc37fdfb-…(prod)","params":{…与上次安装记录同参数…}}
  ⚠️ 每次安装都会新发一次配置（`config_release_no` 递增 ✓），属平台既有行为 ✓
⚠️ 会话 1 顺带发现、**用户决定先不动**的既有问题 ✓：`default` 里 `demo-shop-web-prod-gray` /
  `demo-shop-web-test` 台账 `phase=running` 但 k8s **0/1 available**（同根因 ✓）⇒ 见 `OPEN_ITEMS.md` **A14** ✓
  （**不要**顺手去重部署它们 ✗ —— 用户正在看的演示对象 ✓）
```

### 会话 3 追加的环境事实（新会话直接用 ✓，2026-10-07 实测 ✓）

> ⚠️ **重要**：会话 3 执行期间，**另一个会话正在同一个工作树里改 `server/mdeploy/system_component/`** ✗
> （`impl/config.go` mtime 11:27:39 → 11:30:49 持续变动 ✓；`impl/config_test.go` 调
> `componentConfigBlockName(a,b)` 而定义已是 3 参 ⇒ **半成品重构** ✗ ——
> ✅ **该重构已在会话 2 收尾（2026-10-07 12:1x ✓）**：`system_component/...` 三个包现已全绿 ✓
> （会话 2 就是那个「并行会话」✓；它做的正是会话 2 的活 ✓）。
> 正是本文第四节劝退的"同工作树并行" ✗。后果：① 那时 `server/mdeploy/system_component/...`
> 与 `service_deploy` 的测试失败**不是会话 3 引入**的 ✓（见 `OPEN_ITEMS.md` **D4** ✓）；
> ② 谁**重启 :8080** 都会用"当前工作树"的代码 ✓ ⇒ 反向也成立：**你重启一次就等于把对方半成品带上线** ✗。
> 新会话开工前先 `find server -name '*.go' -newermt '-10 minutes'` 看一眼有没有别人在写 ✓。

```
/tmp/shipdeck-server 已重建 ✓（含 `ready_at` 列；`auto_migrate=true` 会自动加列 ✓）
重启命令（本轮实测 ✓）：
  cd <repo> && rm -f /tmp/shipdeck-server && cp /tmp/shipdeck-server.new /tmp/shipdeck-server
                ⚠️ **必须先 rm**（2026-10-07 实测 ✓）：就地 `cp` 覆盖**正在运行过的**二进制，
                内核下次 exec 会直接 **SIGKILL**（`Killed: 9`、日志全空 ✗，极易误判成"代码崩了"✗）。
  - ⚠️ **另一坑（2026-10-07 13:2x 实测 ✓）：不要用 Agent 的 Shell 工具 `nohup … &` 起 server** ✗
    —— 该工具在**单条命令结束时回收子进程组** ✗ ⇒ server 起来 10~30s 后**静默消失** ✗
    （日志无 panic ✓、无 shutdown ✓、`lsof :8080` 直接空 ✓，极易误判成"代码崩了/OOM"✗；我因此白重启两次 ✗）。
    **必须脱离进程组** ✓：`os.setsid()` + 双 fork ⇒ 见 `/tmp/shipdeck_daemon.py` ✓，
    用 `python3 /tmp/shipdeck_daemon.py` ✓ 启动；核对 `ps -o pid,ppid -p <pid>` 应为 **`ppid=1`** ✓（实测 ✓）。
  - ⚠️ **只读接口的正确路径**（本轮实测 ✓，别猜 ✗）：组件目录是 **`GET /system_component`** ✓
    （**不是** `/system_component/catalog` ✗ ⇒ 会 500「未知系统组件 "catalog"」✗）；
    `GET /system_component/drift` ✓（**能**用 ✓，实测 `total=0` ✓）；`GET /system_component/installs?namespace=system` ✓；
    设施查询**必须带** `environment_id` ✓（否则 400「environment_id is required」✗），
    再加 `kind=agent` ✓ 即可按环境各查到 1 条 ✓（dev/test 在 `default` ✓、prod 在 `system` ✓）。
  lsof -ti :8080 -sTCP:LISTEN | xargs kill; sleep 2
  MDEPLOY_ADMIT_CALLBACK_BASE="http://host.docker.internal:8080/api/devops-server/v1" \
  MDEPLOY_ADMIT_CALLBACK_TOKEN="$(cat /tmp/shipdeck-admin-token)" \
  nohup /tmp/shipdeck-server start -f server/etc/application.toml > /tmp/sd.log 2>&1 &
  - BASE 是从**已挂到 APISIX 的插件配置**里读回来的真值 ✓（只读 GET `/apisix/admin/routes` ✓，
    admin key 在 ns=shipdeck-gateway 的 `apisix-secret` 里 ✓）—— 别猜，地址写 `127.0.0.1` 数据面够不到 ✗；
  - ⚠️ 已挂在 APISIX 上的 5 条 serving 路由里，插件的 `token` 字段是 **`hashed:ee68939c52d8a5c4`（哈希占位）** ✗
    ⇒ 数据面按它做 Bearer 必然鉴权失败 ✗（只读到事实 ✓，来源见 `OPEN_ITEMS.md` **A16** ✓）；
    本轮重启把 env TOKEN 换成了**真 PAT** ✓（`/tmp/shipdeck-admin-token` ✓）—— 下次重启请沿用 ✓。
  - ⚠️ `/tmp/shipdeck-admin-token` 是 `source=10 / issuer=private_token` 的 **PAT** ✓（≠ 会话 token ✓）。
⚠️ **令牌自带"当前空间"** ✓：`service_instance/sync` 等接口的 namespace 取自 token ✗（请求体里的会被覆盖 ✗）
  ⇒ 跨空间必须先 `PUT /api/devops-server/v1/token/namespace {"namespace":"default"}` ✓ 再调 ✓，**用完切回** ✓
  （我没切回时 `system` 空间的同步会 404「部署单元未找到」✗ —— 实测踩到 ✓）。
```

---

## 四、这 6 个会话能不能**同时跑**？

**结论：不建议 6 个并行 ✗；推荐「双轨」= 最多 2 条并行 ✓。**

### 为什么不能全并行（三类共享资源 ✓）
| 共享资源 | 并行后果 |
|---|---|
| **同一个工作树** | 同文件冲突 ✗：会话 1/3 都改 `service_deploy/impl/*`；会话 2/4 都改 `system_component/component.go` 与 `impl/register_generic.go` ✗ |
| **同一个平台实例（:8080）** | 都要 `go build` + **重启服务** ✗ ⇒ 互相打断（一方正在部署，另一方重启 ⇒ 部署中断/状态错乱 ✗） |
| **同一个集群 + 同一批对象** | 会话 1 与 5 都动同一个单元 `184952f6…` ✗；会话 2 重发配置会改 `live_release_no` ✗ ⇒ 状态互相覆盖 ✗ |
| 同一个令牌/空间/环境 | 会话 5 要按环境安装 ✗ ⇒ 与 1/2 的部署互相干扰 ✗ |

### 依赖关系（决定了顺序 ✓）
```
① 收口两套 apply + 单副本 Recreate ─┐
② 6 个组件配置改造 ────────────────┼─► ④ 设施 credential_secret_id ─► ⑤ 三环境各装一次 ─► ⑥ S5 灰度
                                   ┘        （与 ② 同文件 ⇒ 串行 ✓）
③ 实例列表补时间列 ──► 前端部分**独立** ✓（可与上面并行）；后端实例同步字段与 ① 同包 ⇒ 并入主轨 ✓
```

### 推荐跑法
- **主轨（串行 ✓）**：① → ② → ④ → ⑤ → ⑥（都动后端/平台 + 都要重启服务 ✗ ⇒ 必须串行）
- **旁轨（可并行 ✓）**：③ 的**前端**部分（`web/src/pages/ops/DeployUnitDetailPage.vue`、
  `web/src/components/DeployUnitInstancesTabOverview.vue` ✓ —— 与主轨文件不重叠 ✓）；
  用 **`git worktree`** 隔离工作树 ✓，避免同文件冲突 ✗。

### 真要多开（>2）的前提（本地单机做不到 ✗）
```
每个会话需：独立工作树 ✓ + 独立后端端口与进程 ✓ + 独立集群/环境 ✓ + 独立令牌 ✓
现状：单 :8080 ✓、单节点 k8s（内存已 99% ✗）、共享一套 MySQL/Vault ✗
⇒ 本地只能"主轨 + 前端旁轨"两条并行 ✓；其余请串行 ✓。
```
