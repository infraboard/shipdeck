# 应用制品（App Artifact）设计

> 状态：**P0 已落地（MVP）**；设计正文见下文与分期清单。  
> 包路径：`server/flow/artifact`  
> 上级域：[flow README](../README.md)  
> 消费方：[mdeploy ServiceDeploy](../../mdeploy/READMD.md)（选制品 / 钉快照）  
> AI 语境：`git_sha`/`git_ref`/证据报告进 Context Pack — [AI_INTEGRATION_DESIGN.md](../../../docs/AI_INTEGRATION_DESIGN.md)

## 一句话

**构建完成后登记「某应用服务在某环境下可用」的制品身份**；部署时只能选择**目标环境**下的可用制品，并把 **digest + 坐标** 钉进部署记录。

---

## 1. 为什么放 flow，且与环境挂钩

### 1.1 域边界（已拍板）

| 域 | 管什么 | 不管什么 |
|----|--------|----------|
| `flow/application` | 仓库、服务元数据、构建身份 | 某次产物版本清单 |
| **`flow/artifact`（本模块）** | **构建产出登记、环境可用性、部署可选列表** | 怎么跑、发几次 |
| `mdeploy` | DeployUnit / ServiceDeploy；引用制品并快照 | 制品目录 CRUD |
| `cmdb/facility` | 环境级 **registry / artifact 仓库设施** | 应用产物元数据 |
| `flow/pipeline` | 执行构建；终态回写 `ref_artifact_id` | 制品业务规则 |

与 `mdeploy/READMD.md` 一致：**构建身份与产出归 Flow；部署中心只消费。**

### 1.2 为什么「制品 × 环境」而不是全局一张表随便选

行业常见两条路线：

| 路线 | 做法 | 适用 |
|------|------|------|
| **A. 构建一次、晋升（promote）** | 同一 digest 跨环境复用，环境只表示「已准入」 | 强一致供应链、同一 Harbor |
| **B. 环境隔离仓库** | 各环境自有 registry；制品登记带 `environment_id` | 网络隔离、权限隔离、分环境推送 |

本平台已具备：

- `DeployUnit` / `ServiceDeploy` **按环境**投放  
- 环境公共设施含 `kind=registry`（及可选 `artifact`）  
- Agent 按 `env_name` 落在对应环境  
- 生产与非生产常分仓库、分账号  

→ **MVP 采用 B 为主：制品记录强制绑定 `environment_id`。**  
部署页 Query 条件必须带 DeployUnit 的 `environment_id`，**禁止跨环境选制品**。

晋升（A）不否定，但 **不由 artifact 模块内置「一键复制」**：跨环境可用性 = 流水线里的 **推送 Job**（crane/skopeo 等）把**同一 digest** 推到目标环境 registry，再 `RegisterArtifact(目标 environment_id)`。制品表只记账，复制逻辑在 Job/编排里。

```text
build → push 到 env=test 的 registry → RegisterArtifact(environment_id=test)
deploy(test) 只能选 environment_id=test 的 available 制品

生产发布流水线：
  Job「推送到 prod registry」（同 digest）→ RegisterArtifact(environment_id=prod, promoted_from_id=test制品)
  → 后续部署步骤 / ServiceDeploy 只选 environment_id=prod 的制品
```

---

## 2. 概念模型

### 2.1 约定 vs 实例

| 概念 | 分期 | 说明 |
|------|------|------|
| **ArtifactContract（约定 / 产出矩阵）** | **P1** | 「这个服务构建应产出哪些槽位」：type × variant × platform × 是否可部署 |
| **AppArtifact（实例）** | **P0 必做** | 「某次构建实际产出的一行」：含平台、变体、digest、环境可用性 |

P0 在实例上就带上 **platform / variant**，避免以后改表；Contract 表用于声明矩阵与构建校验，不阻塞首版登记与部署选版。

`AppService.artifact_path` 仍作单产物弱约定；多槽位以 Contract 为准（P1）。

### 2.2 同一服务、同一套代码 → 多行制品（必覆盖场景）

常见不是「多个无关服务」，而是 **同一 AppService 的构建矩阵**：

| 维度 | 例子 | 行业对应 |
|------|------|----------|
| **platform（平台）** | `linux/amd64`、`linux/arm64` | OCI platform；多架构镜像 |
| **variant（变体 / profile）** | `release`（可上生产）、`debug`、`coverage`（增量覆盖率） | Cargo profile、Gradle flavor、带符号的调试包 |
| **slot（产物槽，可选）** | `main` 业务镜像、`migrate` 迁移 Job 镜像 | 一服务多镜像 |

每一格矩阵 = **一行 AppArtifact**（各自 digest）。  
同一次流水线跑出的多行用 **`build_id`（= pipeline_task_id 或显式构建批次）** 归组，UI 可展示「本次构建产物集」。

```text
service=api  git_sha=abc  pipeline=P1
├── variant=release  platform=linux/amd64   digest=sha256:a1…  ← 默认可部署
├── variant=release  platform=linux/arm64   digest=sha256:a2…
├── variant=debug    platform=linux/amd64   digest=sha256:d1…  ← 一般不进生产选择器默认列表
└── variant=coverage platform=linux/amd64   digest=sha256:c1…  ← deployable=false（Contract）
```

**两种多架构落库方式（都支持）：**

| 方式 | 登记 | 部署 |
|------|------|------|
| **分平台多行** | amd64 / arm64 各一行、各 digest | 按节点架构选一行；或部署参数指定 platform |
| **OCI Index 一行** | `platform=multi`（或空），digest = manifest list | 运行时由 CRI 按节点选子镜像；平台维度记在 labels 可选 |

### 2.3 主实体：AppArtifact

```text
AppArtifact
  ├── 归属     namespace + application_id + service_id + environment_id
  ├── 矩阵维   type + variant + platform + slot（可选）
  ├── 坐标     repository + tag + digest（image 要 available 必须有 digest）
  ├── 仓库     registry_facility_id
  ├── 批次     build_id / pipeline_task_id / git_sha / git_ref
  ├── 状态     pending | available | deprecated | yanked
  ├── 保留     pinned / storage_priority / last_selected_at
  └── 溯源     promoted_from_id / labels / create_by
```

**内容不可变，环境可用性可变：**

- **内容身份** = `digest`（image 为 OCI digest；package/binary 为 checksum，写入同一字段）  
- **矩阵身份** = `variant` + `platform` + `slot`（同一服务多产物的人读维度）  
- **环境可用性** = `environment_id` + `status`  
- **可变标签** = `tag`（展示用；部署快照钉 digest）

### 2.4 与现有字段对齐

| 现有 | 关系 |
|------|------|
| `AppService.artifact_path` | 单产物默认 repository；矩阵场景由 Contract.slot.repository_pattern 覆盖 |
| `PipelineTask.ref_artifact_id` | 单产物可回写主制品；多产物建议 labels/`ref_artifact_ids` 或只挂 `build_id`（P1 细化） |
| `WorkloadSpec.artifact_ref/tag` | 单元默认期望；可增加默认 `variant=release` |
| `ServiceDeploy.artifact_ref/tag` | 兼容；MVP 起优先 `artifact_id` |
| Facility `registry` | `registry_facility_id` |

---

## 3. 核心字段（草案）

表：`mflow_app_artifacts`  
包名：`artifact`；HTTP：`/api/devops-server/v1/artifact`

| 字段 | 类型 | 约束 | 说明 |
|------|------|------|------|
| `id` | string | PK | uuid |
| `namespace` | string | index | 与 Application 一致 |
| `application_id` | string | index | 冗余便于列表 |
| `service_id` | string | index | 必填；校验 AppService 存在 |
| `environment_id` | string | index | **必填** |
| `env_name` | string | index | 冗余，对齐 Agent / Unit |
| `type` | enum | | `image` \| `package` \| `binary` \| `chart` \| `other` |
| `slot` | string | index | 产物槽，默认 `main`；如 `migrate` |
| `variant` | string | index | 构建变体，默认 `release`；如 `debug` / `coverage` |
| `platform` | string | index | OCI 风格，如 `linux/amd64`；多架构 index 用 `multi` |
| `name` | string | | 展示名 |
| `repository` | string | | 仓库内路径（不含 tag） |
| `tag` | string | | 版本标签；可空 |
| `digest` | string | 见 §3.3 | `sha256:…`；部署钉死 |
| `registry_facility_id` | string | | 环境 registry 设施 |
| `uri` | string | | 规范化坐标，优先 `@digest` |
| `status` | enum | | 见下 |
| `build_id` | string | index | 同一次构建批次；默认可 = `pipeline_task_id` |
| `pipeline_task_id` | string | index | 产出流水线 |
| `git_sha` / `git_ref` | string | | 溯源 |
| `deployable` | bool | | 默认 true；`coverage` 等可 false（Contract/登记时写入） |
| `labels` | json | | 扩展；手工补录 `source=manual` |
| `promoted_from_id` | string | | 跨环境同源 |
| `pinned` | bool | | 钉住则 GC 跳过 |
| `storage_priority` | enum | | low/medium/high/permanent；默认 medium |
| `last_selected_at` | time | | 被部署选中时更新 |
| `create_by` / `create_at` | | | |
| `remark` | string | | |

Catalog 下发：`types` / `statuses` / **`variants`（预置 release/debug/coverage）** / **`platforms`（常见 OCI）** / 说明。自定义 variant 允许自由字符串，预置仅作推荐。

### 3.1 状态机 + digest 规则（方案 A，已拍板）

```text
pending ──(补齐 digest 等)──► available ──► deprecated
                │
                └──► yanked
```

| 状态 | 部署可选 | 说明 |
|------|----------|------|
| `pending` | **否** | 推送中、或手工补录尚无 digest |
| `available` | **是**（且须 `deployable=true`） | image：**digest 必填** 才能转入 / 保持 available |
| `deprecated` | 是（UI 降权） | 回滚仍可用 |
| `yanked` | **否** | 紧急下架 |

**方案 A 硬规则：**

1. `type=image`：`digest` 为空 → **禁止** `status=available`；可停在 `pending`。  
2. 部署选中：仅 `available|deprecated` 且 `deployable=true`，且必须有 `digest`。  
3. 生产部署：同上；手工 `source=manual` 若无 digest 只能 pending，**不能**用于生产。  
4. `package` / `binary`：checksum 写入 `digest` 字段；规则同 image（有内容指纹才能 available）。

### 3.2 唯一性 — **已拍板**

```text
(namespace, service_id, environment_id, type, digest)   # digest 非空
```

- amd64 / arm64 / debug / release **digest 不同 → 自然多行**，无需把 platform/variant 塞进唯一键。  
- 同 digest 重复 Register → **幂等 upsert**（可更新 tag、variant 标注、build_id 等元数据）。  
- `digest` 为空（仅 pending 手工草稿）：不做强唯一；补齐 digest 再按上式去重。

### 3.3 ArtifactContract（P1，模型先定）

表：`mflow_artifact_contracts`（服务级，**不按环境**——约定跨环境共享；推送目标仓库仍跟环境 Facility）。

```text
ArtifactContract
  service_id + namespace
  slots[]:
    - key: main | migrate | …
    - type: image
    - variant: release          # 或该槽允许的 variants[]
    - platforms: [linux/amd64, linux/arm64]   # 或 [multi]
    - repository_pattern: "{app}/{service}"   # 可选
    - deployable: true          # coverage 槽 false
    - required: true            # 构建结束校验是否必须 Register 到
```

用途：构建矩阵声明、流水线结束「缺产物」校验、部署选择器默认过滤（只列 `deployable` 且匹配 slot/variant）。  
**P0 不建表**：实例字段 `slot/variant/platform/deployable` 已够登记与筛选；P1 再挂 Contract CRUD 与校验。

### 3.4 保留与清理（必做，禁止无限堆叠）

构建频繁时，`(service × env × variant × platform)` 下版本会线性增长。行业常见做法（Harbor / GHCR / Artifactory / ECR lifecycle）：

| 策略 | 含义 |
|------|------|
| **Keep last N** | 每个矩阵格只保留最近 N 个 available |
| **按时间** | 超过 T 天且未被引用的标记清理 |
| **保护集** | 当前在跑、已钉住、生产最近成功部署引用的不可删 |
| **元数据 vs 仓库** | 平台先清 **登记记录**；物理层（Harbor GC）另议，默认不解耦强删 blob |

#### 清理作用域（计数键）

```text
keep_last 作用在：
  (namespace, service_id, environment_id, type, slot, variant, platform)
同一 build 矩阵的 amd64/arm64/debug 各自独立计数，互不挤掉。
```

#### 策略归属：**按环境配置**（已拍板）

不同环境保留诉求不同（测试狂构建要短、生产要长），**禁止**只靠全局一份策略。

| 实体 | 表（建议） | 唯一键 |
|------|------------|--------|
| `ArtifactRetentionPolicy` | `mflow_artifact_retention_policies` | `environment_id`（一环境一条） |

未配置时用**平台默认**（见下表）；保存后只影响该环境。GC / TrimKeepLast **必须先加载该环境策略**。

| 字段 | 默认 | 说明 |
|------|------|------|
| `enabled` | true | 关闭则该环境不自动裁剪（仍可手动 GC） |
| `keep_last` | **30** | 每矩阵格保留条数 |
| `pending_ttl_days` | 7 | pending 超期删除 |
| `deprecated_ttl_days` | 14 | deprecated 超期删除 |
| `yanked_ttl_days` | 30 | yanked 审计窗口 |
| `variant_overrides` | json | 如 `coverage:10`, `debug:15` |
| `protect_recent_deploys` | 3 | 近 K 次成功部署引用保护（0=关闭） |
| `update_by` / `update_at` | | |

全局 sysconfig 仅作「新建环境尚未保存策略时的默认模板」，**不**覆盖已保存的环境策略。

#### 保护集（永不因「超 N / 过期」自动删除）

| 保护 | 说明 |
|------|------|
| `pinned=true` | 人工钉住 |
| `storage_priority=permanent` | Permanent |
| **当前 Unit 引用** | 该环境下 DeployUnit 指向的 artifact |
| **近期成功部署** | 条数由环境策略 `protect_recent_deploys` 控制 |
| yanked 宽限期内 | 先保留再删行 |

未进保护集且超限 → 先 `deprecated`，再按 TTL **删库行**。

#### 产品入口（环境详情，已拍板）

对齐现有「部署模版 / 部署规格」：在 **环境详情** 增加 Tab，Tab 锚定 `?tab=artifacts`。

```text
EnvDetailPage
  tabs: basic | facilities | templates | specs | artifacts | asset-sync | events
                                              ↑
                                         部署制品（新）
```

| 页面 | 路由（建议） | 内容 |
|------|--------------|------|
| Tab「部署制品」 | `/ops/envs/:id?tab=artifacts` | 默认列表：**当前环境** `status=available`（可筛 deprecated）；工具栏按钮「清理策略」 |
| **清理策略**独立页 | `/ops/envs/:id/artifact-retention` | Hero + 表单（keep_last / TTL / variant 覆盖等）；**禁止 Modal**（独立表单页规约）；保存后足迹返回 Tab |
| 操作记录 | 已有 `?tab=events` | GC / 改策略写入后可在此看到 |

Tab 内列表 Query：`environment_id=<当前环境>` + 默认 `status=available`；支持按 service / variant / platform 筛选。  
「清理策略」按钮 → `router.push` 独立页，返回带 `query: { tab: 'artifacts' }`。

#### 触发方式

| 触发 | 行为 |
|------|------|
| **Register 成功后** | 按**该制品 environment_id** 的策略跑 `TrimKeepLast` |
| **定时** | 遍历启用策略的环境，TTL + keep_last 补偿 |
| **管理端** | Tab 或策略页可「立即清理」→ `POST /artifact/gc`（必带 `environment_id`；支持 dry_run） |

#### 清什么 / 不清什么

| 清 | 不清（默认） |
|----|----------------|
| 该环境下超限 / 超 TTL 的制品行 | 其他环境的制品 |
| 过期 pending | Harbor blob（默认） |
| | pinned / Permanent / Unit 与近期部署保护 |

#### 操作记录（环境 Event，已拍板）

清理与改策略都记入 **环境操作记录**（与资产同步同模式：`flow/event`，`resource_kind=environment`，`labels.environment_id`）：

| 动作 | Event 要点 |
|------|------------|
| 保存清理策略 | message 含 keep_last / TTL 变更摘要；operator |
| 自动 / 手动 GC | message 含删除条数、dry_run 否、原因汇总；labels 可带 `deleted_count`；明细可放 extras 或仅记摘要（大批量避免撑爆） |

前端「操作记录」Tab 无需新面板，沿用 `OperationLogPanel` + environment_id。

#### 制品行字段补充

| 字段 | 说明 |
|------|------|
| `pinned` | bool |
| `storage_priority` | low/medium/high/permanent |
| `last_selected_at` | 被部署选中时更新 |

GC 排序：未保护 → 旧 `create_at` 优先。

---

## 4. 生命周期与数据流

### 4.1 登记（构建完成）

```text
Pipeline(build) 成功（可能矩阵多 Job）
  → 每个产物调用 artifact.RegisterArtifact
       · service_id / environment_id
       · type, slot, variant, platform
       · repository, tag, digest, registry_facility_id
       · build_id（同批次共享）/ pipeline_task_id / git_sha
       · deployable（coverage → false）
  → image 有 digest → status=available；否则 pending
  → 同 build 多行；可选回写主产物 ref_artifact_id
```

入口：

| 入口 | 用途 |
|------|------|
| `POST /artifact` | 管理端手工补录（允许无 pipeline；`labels.source=manual`） |
| `RegisterArtifact`（内部 + 可选专用 API） | 构建 Job / 推送 Job 回调；带幂等键 |

**环境解析**：优先显式 `environment_id`；否则用 `env_name` 在 CMDB 解析，解析失败则拒绝登记（避免无环境孤儿制品）。

### 4.2 部署选用

```text
CreateServiceDeploy(deploy_unit_id, artifact_id? | artifact_tag?)
  → 加载 DeployUnit → environment_id / service_id
  → 若传 artifact_id：
        DescribeArtifact；校验
          artifact.service_id == unit.service_id
          artifact.environment_id == unit.environment_id
          status ∈ {available, deprecated}
          deployable == true
          digest 非空（方案 A）
        展开 artifact_ref / tag / digest / variant / platform 写入 SpecSnapshot
  → 若仅传 tag（兼容）：
        Resolve：按 (service, env, tag, variant 默认 release) 找；无 digest 拒绝
  → 快照钉死：artifact_id + uri + digest + tag + repository + variant + platform + slot
  → 触发 Pipeline（params 注入钉死坐标）
```

**铁律：**

1. `artifact.environment_id` **必须等于** `unit.environment_id`  
2. `artifact.service_id` **必须等于** `unit.service_id`  
3. image / 有内容类型：**无 digest 不可部署**（方案 A）  
4. 默认选择器：`variant=release` 且 `deployable=true`；再按 **§4.5 目标架构** 过滤 `platform`  
5. `CreateServiceDeploy` 校验制品 `platform` 与 `ResolveTargetArch(unit)` 匹配；**vm 解析不到 arch → 阻塞选版与创建部署**（已拍板）  
6. 快照只增不改；回滚 = 新开 ServiceDeploy

**部署页 Query / 选版：**

```http
GET /artifact?service_id=&environment_id=&status=available&deployable=true&variant=release
# 架构：见 §4.5（由 DeployUnit 目标解析出的 platform 过滤）
# 可选：slot=main；build_id=
```

### 4.3 与 mdeploy 字段演进

| 阶段 | ServiceDeploy |
|------|----------------|
| 现状 | `artifact_ref` + `artifact_tag` |
| MVP | 增加 `artifact_id`；创建时展开 ref/tag；快照含 digest + variant + **platform** |
| 之后 | UI 默认只选 `artifact_id`；手填 ref/tag 降为逃生舱 |

方向：`mdeploy → flow/artifact`（Describe / Query），**禁止** flow 依赖 mdeploy。

### 4.4 跨环境推送 = 流水线 Job（已拍板）

**不**把「promote」做成 artifact 模块的黑盒复制引擎；生产发布在编排里显式多一步：

```text
生产发布 Pipeline / Blueprint plan（示意）
  ├── [Job] mirror_or_push_image
  │     入参：source_uri@digest、目标 env registry、目标 repository/tag
  │     动作：crane/skopeo/docker 推到生产仓库（内容 digest 不变）
  │     出参：目标 uri + digest
  ├── [Job 或步骤] RegisterArtifact(environment_id=prod, …, promoted_from_id=…)
  └── [部署] CreateServiceDeploy / 部署 Job
        只选 environment_id=prod 的 artifact_id
```

| 职责 | 归属 |
|------|------|
| 拉/推镜像、凭证、重试 | **flow Job**（可复用、进 DAG） |
| 目标环境可用性记账 | **artifact.Register** |
| 选版 + 发版策略 | **mdeploy ServiceDeploy** |
| 多应用阶段门禁 | Blueprint（可选） |

`promoted_from_id` 仅溯源字段；平台可不提供 `POST /artifact/{id}/promote`（避免与 Job 双轨）。若以后要管理端快捷按钮，也应 **触发已有 Pipeline/Job**，而不是在 artifact 内执行 docker。

### 4.5 按目标架构选制品（虚拟机尤为关键）

**问题**：同一服务常有 `linux/amd64` 与 `linux/arm64` 两套产物。虚拟机 / 主机组是固定架构，**不能**把 arm 二进制或单架构镜像发到 x86 机器（反之亦然）。K8s 可用 OCI multi-arch index 由节点自选；VM 投放通常没有这层，必须在选制品时对齐。

#### 目标架构从哪来

优先从 **DeployUnit 投放目标** 解析出 `required_platforms[]`（OCI 风格，与制品 `platform` 同一套编码）：

| 部署类型 | 架构真源（建议） | 说明 |
|----------|------------------|------|
| **vm** | 主机组 / 主机池 / Facility（跳板或计算池）上的 **cpu_arch / platforms** | **已拍板**：解析不到架构 → **阻塞选版与创建部署**；禁止静默放行 |
| **k8s** | 集群 Facility 标注的默认/支持架构；或允许 `multi` | 有 multi-arch 制品时可放宽；纯单架构集群仍应按集群 arch 过滤 |
| **aws** 等 | 目标实例族 / 运行时 arch（如 Lambda x86_64 vs arm64） | 与云侧架构字段对齐 |

落地依赖（可与 artifact P0 并行，属 CMDB / DeployUnit 补强）：

- `DeployTarget` 增加显式字段，例如 `cpu_arch` 或 `platforms[]`（推荐）；或从 `HostGroup` / Facility.`labels["cpu_arch"]` / `labels["platforms"]` 读取。  
- **同构池约定**：`facility_pool` / 主机组内主机架构必须一致；混部池禁止或拆池（否则无法唯一解析 required platform）。

#### 匹配规则（artifact.platform vs required）

| 制品 `platform` | 目标 required | 结果 |
|-----------------|---------------|------|
| `linux/amd64` | `linux/amd64` | 匹配 |
| `linux/arm64` | `linux/amd64` | **不匹配** |
| `multi` | 任意单架构 | **匹配**（运行时再解析；VM 若跑容器且运行时支持 multi 才可用，见下） |
| 空（历史/未填） | 任意 | **不匹配**（方案 A 下新数据应填平台；兼容期可配置「放行空平台」开关，默认关） |

**VM 特别规则（建议默认）：**

1. 解析 `required = ResolveTargetArch(unit)`，得到单一架构（如 `linux/amd64`）。  
2. 选择器 / Resolve：**只返回** `platform == required` **或**（可选）`platform == multi`。  
3. 二进制 / 非容器包：一般 **不允许** 用 `multi` 冒充，必须精确 arch。  
4. `CreateServiceDeploy`：若传入的 `artifact_id` 与 required 不匹配 → **BadRequest**，防止绕过 UI。  
5. 快照写入 `target_platform` + `artifact.platform`，便于审计。

```text
DeployUnit (platform=vm, target.host_group → arch=linux/arm64)
  → ResolveTargetArch → linux/arm64
  → QueryArtifact(service, env, variant=release, platform=linux/arm64)
  → 用户只能选 arm 产物
  → CreateServiceDeploy 再校验一遍
```

#### API

| 能力 | 说明 |
|------|------|
| `GET /artifact?...&platform=linux/amd64` | 列表硬过滤（部署页传入解析结果） |
| mdeploy：`ResolveDeployArtifactFilter(unit)`（内部） | 从 Unit 算出 `platform` / `variant` 默认值，供前端与 Create 校验 |
| 可选 `POST /artifact/resolve-for-deploy` | 入参 `deploy_unit_id`，出参推荐列表（封装环境+服务+架构） |

架构解析失败时的产品行为（**已拍板**）：

- **vm**：**阻塞部署与选版**（必须先补主机组 / Target / Facility 的架构元数据；禁止静默放行或不按 arch 过滤）。  
- **k8s**：可降级为「不按 arch 过滤 + 警告」，或仅展示 `multi` + 与集群 labels 交集。

#### 与矩阵构建的关系

构建矩阵产出 amd64 + arm64 两行后，**同一环境**下两行都 `available`；部署时靠 **目标架构** 收窄，而不是靠环境再拆一套。环境隔离管「哪个 registry」；架构匹配管「哪一格矩阵」。

---

## 5. API 草案

前缀：`/api/devops-server/v1/artifact`

| 方法 | 路径 | 说明 |
|------|------|------|
| GET | `/catalog` | types / statuses / variants / platforms |
| GET | `/` | 列表：`service_id` + **`environment_id`**；可选 `variant`/`platform`/`slot`/`build_id`/`deployable` |
| GET | `/{id}` | 详情 |
| POST | `/` | 创建 / 登记（无 digest 的 image 只能 pending） |
| PUT | `/{id}` | 改元数据；**禁止改 digest / environment_id / service_id**；补 digest 后可转 available |
| POST | `/{id}/deprecate` | → deprecated |
| POST | `/{id}/yank` | → yanked |
| POST | `/{id}/pin` / `unpin` | 钉住 / 取消 |
| GET | `/retention` | 查询环境清理策略（`environment_id` 必填；无记录返回平台默认） |
| PUT | `/retention` | 保存环境清理策略（body 含 `environment_id`）；写环境操作记录 |
| POST | `/gc` | 清理；**`environment_id` 必填**；`dry_run` 可选；结果写环境操作记录 |
| DELETE | `/{id}` | 仅 pending/yanked 或无引用时；否则 deprecate |

> 不提供 `POST /…/promote`：跨环境推送由流水线 Job 完成，成功后走普通 Register（见 §4.4）。  
> Contract CRUD：`/artifact/contract` — **P1**。

部署选择器推荐 Query：

```http
GET /artifact?service_id=...&environment_id=...&status=available&page_size=20
```

可选：`GET /artifact/resolve?service_id=&environment_id=&tag=` → 单条，供兼容路径。

---

## 6. 权限与隔离

| 规则 | 说明 |
|------|------|
| Namespace | 与 Application 一致；Query/Describe 按 Token 空间过滤 |
| Environment | 创建/列表须环境对当前空间可见（复用 CMDB 可见性） |
| 写入 | 构建回调可用 Pipeline/Job 身份；管理端需空间写权限 |
| 跨环境 | 禁止直接改 `environment_id`；跨环境可用性靠 **推送 Job + 目标环境 Register**（见 §4.4） |
| 部署服务校验 | **`artifact.service_id` 必须等于 `DeployUnit.service_id`**（已拍板） |
| 手工补录 | **允许**无 `pipeline_task_id`；`labels.source=manual`（已拍板） |

密文不进制品表；拉镜像凭证仍走 Facility → Secret。

---

## 7. 不做（边界）

| 不做 | 归属 |
|------|------|
| Harbor/S3 本体管理 | CMDB Facility + 外部系统 |
| 镜像跨仓库复制的具体命令 | **flow Job**（crane / skopeo / docker pull+push） |
| 部署策略 / 波次 | `mdeploy/service_deploy` |
| 部署 YAML 骨架 | `mdeploy/deploy_template` |
| 流水线 DAG 定义 | `flow/template` / Blueprint |
| 扫描漏洞引擎 | 可外挂；本模块只存**扫描结果证据**与门禁结论，不内置扫描器（见 §12） |
| 默认同步删除 Harbor blob | 物理 GC 显式开关；与登记清理分离（§3.4） |
| 无限制堆叠制品行 | **禁止**；必须走保留策略 |

---

## 8. 与行业实践的对齐摘要

| 实践 | 本设计落点 |
|------|------------|
| 用 digest 部署 | **方案 A**：available / 部署强制 digest |
| 多架构 / 多 profile | `platform` + `variant` + `slot`；同 build_id 归组 |
| **按目标机架构选制品** | §4.5；vm 强制匹配；K8s 可 multi |
| 制品与流水线溯源 | `pipeline_task_id` / `build_id` + `git_sha` |
| 环境隔离 | 强制 `environment_id`；选择器过滤 |
| 构建一次、多环境复用内容 | 流水线推送 Job + Register 新环境行（同 digest） |
| 不可变审计 | 不改 digest；部署只快照 |
| 仓库即基础设施 | `registry_facility_id` → Facility |
| 安全 / 质量证据 | §12 分型证据表 + 环境质量门禁（非 labels） |
| 产出约定矩阵 | Contract（P1） |
| **版本保留 / GC** | §3.4：**按环境策略**；环境详情「部署制品」Tab + 独立清理策略页；GC 记操作记录 |

---

## 9. 分期

### P0 — MVP

- [ ] 包骨架：`model`（制品 + **ArtifactRetentionPolicy**）/ `enum` / `catalog` / `interface` / `impl` / `api`
- [ ] Register 幂等；image 无 digest 不可 available
- [ ] Query：`service_id` + `environment_id` + variant/platform/deployable 筛选
- [ ] **按目标架构选版**：`CreateServiceDeploy` 校验 platform；vm 强制；依赖 DeployTarget/主机组 arch 元数据（§4.5）
- [ ] `ServiceDeploy.artifact_id`；校验环境+service+digest+deployable+**arch**；快照含矩阵维与 target_platform
- [ ] 手工补录允许；无 digest → pending
- [ ] **环境级保留策略**：CRUD `/artifact/retention`；Register 后按该环境 `keep_last` 裁剪；`POST /gc` 必带 env；改策略/GC → **环境操作记录**
- [ ] 前端：环境详情 Tab **部署制品**（`?tab=artifacts`）+ 独立页 **清理策略**；部署选版仍按 Unit 环境拉列表
- [ ] 注册进 `flow/registry.go`

### P1

- [ ] 构建 Job 自动 Register（矩阵多行）+ build_id 归组
- [ ] 跨环境推送 Job + 目标环境 Register
- [ ] **ArtifactContract**：矩阵声明 + 构建结束缺产物校验
- [ ] 部署选择器按 Contract.deployable / slot 分组
- [ ] 保留策略增强：TTL 全开；定时扫；variant_overrides UI；近期成功 Deploy 保护调优

### P2

- [ ] Blueprint 批量选版（按 slot 选 release 产物）
- [x] **制品关联证据（§12）**：固定六项分表 + digest 挂载 + 聚合
- [x] **证据上报**：`POST /evidence/{kind}` + ROLE_API；示范 Job（gotest / trivy）+ 空间上报 Secret 指引
- [ ] 可选：联动 Harbor/S3 物理 GC（显式开关，默认关）
- [x] 长尾证据：`mflow_artifact_evidence_misc`（kind + JSON）；另含 sbom / signature / provenance / iac_plan 分表

---

## 10. 评审决策（定稿）

| # | 决策 | 结论 |
|---|------|------|
| 1 | 唯一键 `(service, env, type, digest)` 幂等 | **同意** |
| 2 | digest | **方案 A**：image 要 available/部署必须有 digest；无 digest 可 pending / 手工且不可生产部署 |
| 3 | 部署 service 一致 | **必须** |
| 4 | 跨环境 | **流水线 Job 推送** + Register；无平台内置 promote API |
| 5 | Contract | **模型纳入；表与校验 P1**。P0 用实例上的 slot/variant/platform/deployable 覆盖多平台与多变体 |
| 6 | 手工补录 | **允许**，`labels.source=manual` |
| 7 | vm 目标架构 | **解析不到 arch → 阻塞选版与创建部署**；禁止静默放行（§4.5） |
| 8 | 保留 / GC | **按环境**配置策略；环境详情 Tab「部署制品」+ 独立「清理策略」页；GC/改策略写**环境操作记录**；P0 含 keep_last + 保护集（§3.4） |
| 9 | 关联信息存哪 | **六项分表**；长尾 misc；禁止塞 AppArtifact/labels（§12） |
| 10 | 证据挂什么 | **digest 为主**；artifact_id/build_id 辅助 |
| 12 | 证据谁上报 | **Job 回调** `POST /artifact/evidence/{kind}`；**必须** PAT/API Token（空间 Secret）；禁止匿名（§12.10） |
| 13 | Job 怎么切 | **混合**：语言强相关按栈；扫描/Sonar 按工具类型；市场 category=test/security |

### 10.1 多平台 / 多变体（已纳入，对应你的场景）

| 场景 | 怎么建模 |
|------|----------|
| x86 + arm 两套镜像 | 两行，`platform=linux/amd64` / `linux/arm64`，各 digest；或一行 `platform=multi`（OCI index） |
| release / debug / coverage | `variant=` 区分；coverage 建议 `deployable=false` |
| 同一次构建多产物 | 共用 `build_id`（常= pipeline_task_id）+ 同 `git_sha` |
| 生产默认选哪个 | 选择器默认 `variant=release` + `deployable=true` |
| **部署对齐目标架构** | 从 DeployUnit 目标解析 arch；匹配 `platform`；**vm 解析失败则阻塞**（§4.5，已拍板） |

Contract（P1）用 slots 矩阵声明「应构建哪些格子」，避免 Job 写死、也便于缺产物告警。

### 10.2 跨环境推送（已拍板）

见 §4.4：Job 负责复制，artifact 只登记。

### 10.3 保留策略（已拍板）

见 §3.4：

- 一环境一条 `ArtifactRetentionPolicy`  
- UI：环境详情 `?tab=artifacts`（部署制品）→ 按钮进独立清理策略页  
- 清理 / 改策略 → `flow/event` 挂 `environment_id`，在「操作记录」可见  

---

## 11. 包结构（落地时）

```text
server/flow/artifact/
  DESIGN.md          ← 本文
  README.md          ← 对外摘要（落地时补）
  enum.go
  catalog.go
  model.go
  interface.go
  api/
  impl/
```

表前缀：`mflow_*`。跨包只引 Id；Describe 可装配 Application / Service / Environment 名称。

---

## 12. 制品关联证据与质量门禁（扩展方案）

> 背景：仅登记「坐标 + digest」的制品库偏薄。行业制品库（Harbor / GHCR / Artifactory / Nexus IQ）都会在制品旁挂 **证据（attestations / reports）**，再用 **策略（quality gate）** 决定能否晋升/部署。  
> **决策倾向（已采纳）**：一种信息一类表，便于扩展字段与按列做阈值；不与主表揉成一张大宽表 / 大 JSON。

### 12.1 问题与三种存法对比

| 方案 | 做法 | 优点 | 缺点 | 结论 |
|------|------|------|------|------|
| **A. 全塞主表 / labels** | `labels.ut_pass=…`、`labels.scan=…` | 零新表 | 无法结构化查询；阈值难写；主表膨胀 | **否决** |
| **B. 一张证据大表** | `kind` + `payload JSON` | 扩展零 DDL | 门禁 SQL 弱；类型演化靠约定；索引只能打 summary | 仅作**长尾**兜底 |
| **C. 一种证据一类表** | `unit_test` / `coverage` / `code_quality` / `sast` / `sca` / `image_scan` … | 强类型、好索引、好做阈值与独立演进 | 表会随能力增多 | **主路径采纳** |

**行业对照（为何不选 A）：**

| 实践 | 做法 |
|------|------|
| **OCI Referrers / ORAS / Cosign** | 证据是挂在 **digest** 上的独立 artifact（SBOM、签名、扫描），不是写进镜像 manifest 主字段 |
| **in-toto / SLSA** | `predicateType` 分型；statement 与 subject（digest）分离 |
| **Artifactory + Xray** | 资产元数据 vs 安全扫描结果分库/分服务；策略（watch）再读结果做门禁 |
| **GitHub Attestations** | build provenance / 扫描结果按类型附着，UI 聚合展示 |
| **Sonar / Jenkins Quality Gate** | **度量事实**与 **门禁规则**分离；规则变了可重算，不必改历史报告 |

→ 平台应对齐三层，而不是「多加几个 labels」。

### 12.2 三层模型（拍板）

```text
┌─────────────────────────────────────────────────────────┐
│ ① Identity：AppArtifact（已有）                          │
│    内容身份 digest + 环境可用性 status / deployable       │
└───────────────────────────┬─────────────────────────────┘
                            │ 挂载（见 §12.3）
┌───────────────────────────▼─────────────────────────────┐
│ ② Evidence：分型证据表（不可变事实，可多版本追加）          │
│    单测 / 覆盖率 / 代码质量 / SAST / SCA / 镜像扫描 / …   │
└───────────────────────────┬─────────────────────────────┘
                            │ 评估
┌───────────────────────────▼─────────────────────────────┐
│ ③ Policy：质量门禁策略 + 评估结论（可变规则，可重算）       │
│    阈值、必检项、按环境严宽；部署可选强制拦截               │
└─────────────────────────────────────────────────────────┘
```

| 层 | 变不变 | 谁写 | 谁读 |
|----|--------|------|------|
| Identity | 内容不可变；可用性可变 | Register / 状态机 | 选版、部署钉快照 |
| Evidence | **追加为主**（同一 digest 可多次扫描，留历史） | 流水线 Job / 外挂扫描回调 | 详情页、门禁 |
| Policy | 规则可变 | 环境/平台管理员 | CreateServiceDeploy / 晋升流水线 |

**禁止**：把「通过门禁」写成证据表里的永久真理而不留策略版本；门禁结论应能随策略重算（可缓存评估结果）。

### 12.3 挂载键：digest 为主（跨环境关键）

本平台同一 digest 可在 test / prod 各有一行 AppArtifact（Job 推送 + Register）。扫描报告描述的是**内容**，不是「某个环境里的那一行」。

| 关联键 | 用途 | 规则 |
|--------|------|------|
| **`digest`** | **主关联** | 证据必填（与方案 A 一致；无 digest 的 pending 一般不挂正式证据） |
| `artifact_id` | 辅助 | 登记时的上下文；列表反查方便；**晋升后可不改证据行** |
| `build_id` | 辅助 | 同一次构建矩阵多产物共享一份「构建级」证据（如单测跑在源码上） |
| `pipeline_task_id` | 溯源 | 哪次任务写出 |

```text
推荐写入语义：

· 内容级证据（镜像 CVE、SBOM、镜像签名）→ 必带 digest；artifact_id 可选
· 构建级证据（单测、覆盖率、代码质量）→ build_id + git_sha；并对该 build 下每个 digest 可投影，或只挂 build 由 UI 聚合到各制品

查询制品详情时：
  Evidence(digest = artifact.digest) ∪ Evidence(build_id = artifact.build_id)
```

跨环境晋升：**不复制**扫描/单测行；prod 行 Describe 时按 digest 拉同一批证据。

### 12.4 分型表约定（一种信息一类表）

每张证据表遵守同一信封字段（列名对齐，便于代码生成与列表聚合），**再加本类型专有列**：

#### 公共信封（所有证据表都有）

| 字段 | 说明 |
|------|------|
| `id` | uuid PK |
| `digest` | **必填**（内容级）；构建级证据若尚无镜像可先空，补 Register 后回填或仅靠 build_id |
| `artifact_id` | 可选 |
| `build_id` / `pipeline_task_id` / `git_sha` | 溯源 |
| `namespace` / `service_id` | 冗余索引，列表免 join |
| `tool` / `tool_version` | 如 `gotest` / `trivy` / `sonarqube` |
| `status` | `succeeded` \| `failed` \| `error` \| `skipped`（工具执行态，非门禁） |
| `summary` | 短摘要，列表用 |
| `report_uri` | 完整报告入口（**平台稳定路径**或外链）；大 JSON **不进库内** |
| `raw_ref` | 主报告的对象存储引用（`osf://`，兼容 `s3://`）。多份报告时等于排序最前的那一份 |

> **环境对象存储设施**：报告全文落环境 `kind=object_storage`（MinIO/S3），Agent 预签名上传、制品详情按权限签发查看 — 见 [OBJECT_STORAGE_DESIGN.md](../../cmdb/facility/OBJECT_STORAGE_DESIGN.md)。
| `recorded_at` / `create_by` | |
| `schema_version` | 本表专有列演进版本 |

#### 报告设计原则（已拍板）

报告和门禁数据是两件事。平台只规定门禁要哪些数；报告长什么样由业务方自己的文件决定。

| | 谁写 | 平台拿它做什么 |
|--|------|----------------|
| **门禁数据** | 插件按该 kind 的专有列上报。例如 `unit_test` 的 `failed` / `pass_rate`，`coverage` 的 `line_rate` / `diff_rate`，`sast` 的 `critical` | 质量门禁比较阈值。没有这些列，门禁无法判断 |
| **报告正文** | 业务方的 `report_file`，或插件生成的一份到多份文件（HTML / Markdown / 文本） | 每份原样放进该环境的对象存储。证据行的 `raw_ref` 指向主报告。多份时写入 `mflow_artifact_evidence_reports`。`report_path` 只用来算门禁数字，不是报告。P1b 的 SAST / SCA 报告还用于生成 Finding 快照，支持 finding baseline；不改写原证据计数 |

一份证据可以带多份报告。插件在上报 body 里给 `reports[]`：`name`（稳定键）、`title`（给人看的名字）、`sort`（小的排前面，也是优先看的那份）、`raw_ref`（须为 `osf://` 或 `s3://`）。不按证据类型加列。上报时信封 `raw_ref` 写成 `sort` 最小的那份。不传 `name` 时打开排序最前的报告行；没有报告行时才用信封 `raw_ref`。同一幂等键重报时，旧证据行和它的报告行在同一事务里换掉。

`GET /artifact/evidence/{id}/report` 打开主报告。`?name=` 打开其中一份。制品页按 `reports` 的顺序给每份一个入口，名称用 `title`，不在前端写死有哪几份。

`report_file` 有文件时只上传这一份（`name=report`），不用插件生成的文件盖住它。

查看时把对象里的字节原样流回。服务端不另画一版页面，也不从正文反推门禁数字。HTML 用浏览器打开，Markdown 按 Markdown 打开，纯文本原样打开。推荐自包含 HTML，因为浏览器能直接看；不强制是 HTML。

没有 `report_file` 时，由插件自己生成 HTML 并上传。服务端不另画一版。验证轨套件不在此列：套件没留下 `report.html` / `report.md` / `report.txt`（或契约里的 `report`）时，证据记「这次没有报告」。

**禁止：**

- 用插件生成的页面盖住业务方的 `report_file`。有该文件时只上传该文件。
- 把 `report_path`（工具 JSON / XML / coverprofile）当成给人看的报告上传。
- 用报告正文反推或覆盖原始门禁数字。数字只来自专有列。P1b 唯一的扩展是：从 SAST / SCA 正文抽出 finding 指纹，生成 `ArtifactFindingSnapshot`，用来计算「未被 baseline 接受的新增量」；它不替代 `critical` / `high` 等原始列。详见 [DevSecOps P1b 详细设计](../../../docs/design/devsecops/02-detailed-design.md)。

验证轨同样服从本原则，见 [apprelease/DESIGN.md](../../mdeploy/apprelease/DESIGN.md) §4.6.9。

#### 行业常见能力 → 做成几项（拍板）

你列的四类在行业里都常见，但 **不是做成 4 张表就完事**——其中有的要拆、有的不要和别的糊在一起：

| 口头说法 | 建议 kind | 是否独立一项 | 原因 |
|----------|-----------|--------------|------|
| Unit test | `unit_test` | **是** | 用例通过/失败计数，门禁看 failed / pass_rate |
| Coverage | `coverage` | **是（与单测拆开）** | 度量模型不同（line/branch/diff）；工具与报告格式也不同（Cobertura/LCOV vs JUnit） |
| Code quality | `code_quality` | **是** | Sonar 评级 / Quality Gate / 重复率 / Smell；**不是** CVE 列表 |
| SAST | `sast` | **是** | 源码静态安全（CodeQL / Semgrep / Checkmarx） |
| SCA | `sca` | **是** | 依赖成分漏洞（Snyk / Dependabot / Trivy fs）；与 SAST 阈值列可相似，但工具与修复路径不同 |
| 「Security scan」若指**镜像扫描** | `image_scan` | **建议另开** | 扫的是镜像层/OS 包（Trivy image / Grype）；和 SCA/SAST 都不同 |

**结论：固定做成 6 项**（`unit_test` / `coverage` / `code_quality` / `sast` / `sca` / `image_scan`）。

```text
测试族          质量族           安全族
─────────      ─────────       ──────────────────────────
unit_test      code_quality    sast
coverage                       sca
                               image_scan
```

**不要合并的：**

| 不要合成一项 | 为什么 |
|--------------|--------|
| unit_test + coverage | 门禁字段与报告完全不同；CI 也常分两步 |
| sast + sca | 源码问题 vs 依赖 CVE；治理责任不同 |
| code_quality + sast | Sonar「质量」与「安全热点」可同次分析，但门禁语义不同；且很多团队 SAST 用独立工具 |
| sca + image_scan | 应用依赖 vs 镜像基础镜像/OS 包 |

**可以同一次 Job 写出多条证据**（例如 Sonar 一次跑出 code_quality + 部分安全热点）——写多条分型记录，而不是揉成一张「综合分」表。

#### 首批分型表

| 表 | kind | 专有列（示例） | 典型阈值 |
|----|------|----------------|----------|
| `mflow_artifact_unit_tests` | `unit_test` | `total`, `passed`, `failed`, `skipped`, `pass_rate`, `duration_ms` | `failed==0`；`pass_rate>=0.95` |
| `mflow_artifact_coverage` | `coverage` | `line_rate`, `branch_rate`, `diff_rate` | `line_rate>=0.80`；可选 `min_diff_rate`（插件填 `base_ref` 后） |
| `mflow_artifact_code_qualities` | `code_quality` | `score` / `rating`（A–E）、`gate_status`、`duplication_pct`、`smell_count`、`dimensions` (json) | `gate_status=passed`；`rating` 不低于阈值 |
| `mflow_artifact_sasts` | `sast` | `critical`, `high`, `medium`, `low`, `findings_count` | `critical==0`；`high<=N` |
| `mflow_artifact_scas` | `sca` | `critical`, `high`, `medium`, `low`, `component_count` | `critical==0`；`high<=N` |
| `mflow_artifact_image_scans` | `image_scan` | `critical`, `high`, `medium`, `low`, `target_image` | 生产常 `critical==0` |
| `mflow_artifact_sboms` | `sbom` | `format` (cyclonedx/spdx), `component_count`, `report_uri` | 存在性必检（供应链，非上列四类） |
| `mflow_artifact_signatures` | `signature` | `scheme` (cosign), `identity`, `verified` | `verified==true` |
| `mflow_artifact_provenances` | `provenance` | `subject_digest`, `predicate_type`, `builder_id`, `build_type`, `materials` (json), `verified` | 存在性；`require_gate_passed` 要求 `verified==true` |
| `mflow_artifact_iac_plans` | `iac_plan` | `critical`, `high`, `medium`, `low`, `findings_count`, `plan_digest`, `target` | 显式启用 `max_critical` / `max_high`；默认不加入四档 |
| `mflow_artifact_evidence_reports` | （挂在任一证据上） | `name`, `title`, `sort_order`, `raw_ref` | 不是门禁。一份证据多份报告 |

**增量覆盖**

- `diff_rate` 仍由插件计算后写入专有列（`git diff` ∩ 行覆盖，或对接插件填同一列）。这是门禁数据。
- 给人看的文件走上面的多报告：`name=diff`、`title=增量覆盖`、`sort=0`（优先看）；`name=full`、`title=全量覆盖`、`sort=1`。不从报告正文里挖 `diff_rate`。补测清单读 `name=diff`；没有这份时才退回主报告。

> 已废弃笼统的 `security_scan`：拆成 `sast` / `sca` / `image_scan`，避免门禁和工具对不上。


**长尾兜底（B 的局部保留）：**

```text
mflow_artifact_evidence_misc
  + kind（字符串，catalog 登记）
  + title
  + payload（json，体积上限；更大走 report_uri）
```

新能力若开始要做列级阈值 / 高频筛选 → **升级为独立分型表**，misc 停写该类 kind。

验证轨（功能 / 接口 / E2E / 集成 / 压测 / 环境侧 DAST）的报告属于发版单上该环境阶段的一次运行，不写入这张 misc 表，也不参与制品质量门禁。生产要进入，只看发版单该阶段必选轨是否通过。构建期六项仍在制品上。执行与预填见 [apprelease/DESIGN.md](../../mdeploy/apprelease/DESIGN.md) §4.6.3、§4.6.9、§4.6.10。

#### kind 目录（catalog，非业务表亦可）

`GET /artifact/catalog` 增加 `evidence_kinds[]`：`value` / `label` / `table` / `summary_fields`。前端详情 Tab、门禁配置下拉都走 catalog（**禁止前端写死 OPTIONS**）。

### 12.5 质量门禁：按服务关键级分档阈值（拍板）

证据表只存事实；**阈值不写在每个服务上**，而按 **服务关键级（criticality）** 共用一套档位模板——同等级服务阈值「同步」，改一处全员生效。这与 Sonar「命名 Quality Gate + 项目选用」、CMDB「Business Criticality」、SRE「Service Tier → 更严 SLO/门禁」一致。

#### 12.5.1 术语：服务上补什么字段

| 候选词 | 行业出处 | 本平台 |
|--------|----------|--------|
| **criticality**（业务关键级） | ITIL / ServiceNow / CMDB 常见 | **采用** |
| service tier（T0/T1/T2） | Google SRE 等 | 同义；catalog 说明里可注「约等于 tier」 |
| priority / SLA level | 易与工单优先级、SLA 合同混淆 | **不用** |

**落点：`AppService.criticality`**（`flow/application`，表 `mflow_services`），**不是**写在制品行上（制品继承所属服务的等级）。

Catalog（`GET /application/...` 或 artifact catalog 透出）预置四档，**每档必须带 `description` / `help`，供服务表单选档指引**（禁止前端写死文案）：

| value | 标签 | 一句话 |
|-------|------|--------|
| `critical` | 核心 | 挂了会立刻伤及主业务/资金/合规，必须最快恢复 |
| `high` | 高 | 重要业务能力，短时中断影响大，但有降级或可短时忍受 |
| `medium` | 中 | 常规业务或支撑能力，默认档 |
| `low` | 低 | 内部工具、实验、弱依赖，挂了对主路径影响很小 |

未填写时默认 `medium`。变更 criticality 走服务编辑 + 操作审计；**不**自动改历史 Eval，下次评估用新档。

#### 12.5.1.1 四档划分标准（指导用户怎么选）

选档看的是 **业务受损程度与恢复紧迫性**，不是「代码写得好不好」或「团队觉得重要」。对齐 CMDB Business Criticality / SRE Tier 的常见维度，按下面 **5 问** 判断；命中越高档位的条件越多，取**最高**档（就高不就低）。

| 维度 | 问什么 |
|------|--------|
| **用户/收入** | 故障是否直接影响大量终端用户下单、支付、登录？ |
| **资金/合规** | 是否涉及资金正确性、监管报送、隐私/安全强合规？ |
| **有无替代** | 挂了能否降级、只读、人工兜底，还是主路径直接断？ |
| **影响半径** | 是否被很多核心服务强依赖（平台级中间件、统一网关、账号）？ |
| **可恢复窗口** | 业务能接受多久不可用？（分钟级 / 小时级 / 天级） |

**分档细则与示例：**

| 档位 | 划分标准（满足任一条「硬条件」即应选该档或更高） | 典型服务例子 | 不宜选本档 |
|------|--------------------------------------------------|--------------|------------|
| **critical** | ① 主交易/支付/账务链路；② 全站登录/账号/鉴权不可降级；③ 监管/牌照强约束系统；④ 故障目标恢复约 **15～30 分钟内**；⑤ 挂了会**直接停业或重大资损** | 支付核心、交易撮合、统一账号、核心结算 | 普通后台管理、报表、内部审批 |
| **high** | ① 重要但可短时降级的业务（如推荐、营销、非主支付渠道）；② 关键客户/大客户门户；③ 被多个业务强依赖的平台能力；④ 可接受中断大约 **数十分钟～数小时** | 订单查询（有缓存）、消息推送、库存中心（有降级）、统一配置中心（有本地缓存） | 纯内部效率工具、一次性脚本服务 |
| **medium** | ① 常规业务或一般 BFF/API；② 有明确备用或影响面有限；③ 中断 **半天内**可接受；④ **吃不准时的默认档** | 多数业务微服务、普通管理端 API、数据同步（非账务） | —（默认） |
| **low** | ① 仅内部使用；② 演示/沙箱/实验；③ 弱依赖（挂了主路径几乎无感）；④ 中断 **天级**可接受 | 内部运维小工具、文档站、试用 Demo、临时活动页后端 | 任何对客主路径、账务、统一鉴权 |

**快速决策（表单旁可展示）：**

```text
故障会不会立刻导致：不能付钱 / 不能登录 / 违规或资损？
  ├─ 是 → critical
  └─ 否 → 是否明显伤及核心业务体验，且缺少可靠降级？
        ├─ 是 → high
        └─ 否 → 是否主要给内部用、或挂了几乎无感？
              ├─ 是 → low
              └─ 否 → medium（默认）
```

**选档纪律（避免通胀）：**

| 要做 | 不要做 |
|------|--------|
| 按**对外业务后果**选，不按团队编制/口号 | 把所有服务都标成 `critical`（门禁形同虚设、发布瘫痪） |
| 平台级共用件（网关、账号）按**被依赖的最高业务**就高 | 因「领导很关注」就抬档（关注 ≠ criticality） |
| 定期回顾：业务降级能力变了就降档/升档 | 与工单优先级 P0/P1 混用（那是事件响应，不是服务固有等级） |

Catalog 字段建议：`value` / `label` / `description`（上表「划分标准」压缩版）/ `examples` / `sort_order`。

#### 12.5.2 阈值配置放哪里（决定）

| 方案 | 做法 | 评价 |
|------|------|------|
| A. 每个服务上贴一份 rules JSON | 灵活 | **否决**：上百服务漂移，无法「同等级同步」 |
| B. 只按环境一份阈值 | 实现简单 | **不够**：核心服务与工具服务同环境会一刀切 |
| C. **按 criticality 的质量档位模板** + 环境只控制「启没启用 / warn|block」 | 同等级同步；环境管松紧模式 | **采纳（主路径）** |
| D. `(criticality × environment)` 全矩阵每人一份 | 最细 | 可选增强；P2 先 C，生产环境用更严 `on_fail` |

**存放模块：`flow/artifact`**（质量门禁是制品准入策略，不是 CMDB 设施）。  
服务模块只存 **criticality 标签**；改阈值是平台治理动作，入口见下。

```text
AppService.criticality ──────────────┐
                                     │ 解析
ArtifactQualityProfile(criticality) ─┼──► 得到 rules[6]
Environment.gate_mode (warn|block|off) ──► 是否拦截部署
Artifact 六项证据 ───────────────────► Eval(pass|warn|fail)
```

#### 12.5.3 模型

**① `ArtifactQualityProfile`（档位模板）**  
表：`mflow_artifact_quality_profiles`  
唯一键：`criticality`（四档各一行；平台预置，可改不可乱删核心档）

```text
ArtifactQualityProfile
  id
  criticality          # critical|high|medium|low
  name                 # 展示名，如「核心服务质量门禁」
  enabled
  rules[]              # 六项阈值，见下
  update_by / update_at
```

`rules[]` 覆盖固定六项（缺项 = 该项不检查）：

```text
rules:
  - kind: unit_test       require / max_failed / min_pass_rate
  - kind: coverage        require / min_line_rate / min_branch_rate? / min_diff_rate?
  - kind: code_quality    require / min_rating / min_score / require_gate_passed
  - kind: sast            require / max_critical / max_high
  - kind: sca             require / max_critical / max_high
  - kind: image_scan      require / max_critical / max_high
```

**预置示例（可调，体现分档差）：**

| kind | critical | high | medium | low |
|------|----------|------|--------|-----|
| unit_test | failed=0, rate≥0.98 | failed=0, ≥0.95 | failed=0, ≥0.90 | require=false 或 ≥0.80 |
| coverage | line≥0.85 | ≥0.80 | ≥0.70 | ≥0.60 或 false |
| code_quality | rating≥A, gate pass | ≥B, gate pass | ≥B | require=false |
| sast | crit=0, high≤0 | crit=0, high≤3 | crit=0, high≤10 | crit=0 |
| sca | crit=0, high≤0 | crit=0, high≤5 | crit=0, high≤15 | crit=0, high≤30 |
| image_scan | crit=0, high≤0 | crit=0, high≤5 | crit=0, high≤10 | require=false |

**② 环境侧（轻量，不复制六项阈值）**

与保留策略一样挂在环境上，建议字段进 `ArtifactRetentionPolicy` 同页或并列「质量门禁」小节，或小表 `mflow_artifact_quality_env_settings`：

| 字段 | 说明 |
|------|------|
| `environment_id` | 唯一 |
| `gate_enabled` | 该环境是否评估门禁 |
| `on_fail` | `off` \| `warn` \| `block`（测试默认 warn；生产 critical/high 建议 block） |

**不在环境上再维护一份完整 rules**（避免与档位模板双源）。若极个别环境要对某档加严，P3 再加 `profile_overrides` JSON。

**③ 服务侧例外（可选，默认不做）**

`AppService.quality_profile_id` 覆盖 criticality 默认档——仅逃生舱；UI 默认隐藏，防止每服务定制毁掉「同步阈值」。

**④ `ArtifactQualityEval`（评估结果，可缓存）**

```text
artifact_id
service_id / criticality          # 评估时快照
profile_id / profile_version
environment_id / on_fail
result: pass | warn | fail
reasons[]: { kind, message, actual, expected }
evaluated_at
```

解析顺序（已拍板）：

```text
1. 加载 AppService.criticality（默认 medium）
2. 加载 ArtifactQualityProfile[criticality]
3. 加载环境 gate_enabled / on_fail
4. 按 artifact.digest（+ build_id）取六类最新成功证据
5. 逐项比对 → result；部署时 block 则拒绝 CreateServiceDeploy
```

#### 12.5.4 产品入口（放哪）— **已拍板**

分档阈值首先是 **平台治理基线**（改一次影响该档所有服务），不是某个制品实例的属性，也不是日常选版操作。  
空间若需要自治，走 **交付 Hub 第三卡 → 独立页 overlay（默认沿用、允许加严）**，**不**把完整阈值表单塞进项目 Tab，也**不**为质量再拆顶层 Tab。详见 `mdeploy/SPACE_DELIVERY_SETTINGS.md`、`.cursor/skills/space-delivery-ia`。

| 候选 | 结论 | 原因 |
|------|------|------|
| **系统设置** | **平台基线主入口 ✅** | 与「发布管控」「数据保留」同属平台治理；受众是平台/质量管理员 |
| **空间 · 交付配置 Hub** | **空间覆盖入口 ✅（按需）** | 与构建/发版同 Hub 多卡；编辑走 `/project/:id/quality-policy/edit`；默认沿用系统 |
| 空间再拆 `?tab=quality` / 拆 delivery 为双 Tab | **否决** | 空壳 Tab、补丁式 IA；策略同属「交付配置」一个用户任务 |
| 交付 Tab 内联四档 × 六项 | **否决** | 内容过重；违反独立表单页规约 |
| 应用制品列表页加「配置阈值」 | **不作主入口** | 列表是实例；可链出只读说明 |
| 环境详情 | **只放环境模式** | 只配 `gate_enabled` / `on_fail`，**不配**六项数字 |
| 服务创建/编辑 | **只选 criticality** | 不在此改阈值 |
| 独立「研发/制品」二级菜单 | 可选增强 | 制品治理变重时可迁；非必须 |

**主路径（与现网 IA 对齐）：**

```text
系统设置
  └── 制品质量门禁          ← 平台四档 × 六项基线
        /settings/artifact-quality-profiles

空间详情 ?tab=delivery      ← 策略 Hub（构建 / 发版 / 质量摘要卡）
  └── /project/:id/quality-policy/edit
        沿用系统 | 加严 overlay（默认禁止改松）

运维 → 环境详情 → 质量门禁
  └── 仅：gate_enabled + on_fail = warn|block|off

研发 → 服务表单
  └── 仅：criticality

运维 → 制品详情 / 选版
  └── 仅：Eval 徽章与原因
```

| 配置 | 入口 | 说明 |
|------|------|------|
| **平台分档阈值** | 系统设置 → 质量门禁 | 全站基线 |
| **空间覆盖** | 交付 Hub → 质量独立页 | 默认沿用；可加严 |
| **服务重要程度** | 服务 `criticality` | 只选档 |
| **环境 warn/block** | 环境 → 质量门禁 | 只调模式 |
| **看结果** | 制品详情 / 选版徽章 | |

权限建议：改平台 Profile ≈ 发布管控同级；改空间 overlay ≈ `mcenter.namespace:manage`；看 Eval / 选档 ≈ 服务开发者。

**解析顺序（含空间层时）：**

```text
1. AppService.criticality（默认 medium）
2. 系统 ArtifactQualityProfile[criticality]
3. （可选）空间 overlay 合并——仅允许加严，除非平台授权豁免
4. 环境 gate_enabled / on_fail
5. 证据比对 → result
```

#### 12.5.5 是否符合行业做法

| 实践 | 本方案对应 |
|------|------------|
| CMDB / ServiceNow Business Criticality | `AppService.criticality` |
| SRE Service Tier → 更严管控 | 同档更严 Profile |
| Sonar 命名 Quality Gate，项目只选 Gate | Profile 按档；服务只选 criticality |
| 环境保护规则（GitHub Environment） | 环境 `on_fail=block` |
| 不在每个 repo 复制门禁数字 | 禁止每服务 rules；同档同步 |

**符合常见做法。** 差异仅在：我们把 Gate 建在制品域并按 digest 评估，便于跨环境晋升复用证据。

### 12.6 API / 产品形态

```text
POST   /artifact/evidence/{kind}              # Job 回调写入六项之一
GET    /artifact/{id}/evidence                # 聚合摘要 + 历史
GET    /artifact/evidence/{kind}?digest=&build_id=

GET/PUT /artifact/quality-profiles            # 按 criticality 的档位阈值（系统设置页消费）
GET/PUT /artifact/quality-profiles/{criticality}

GET/PUT /artifact/quality-env-settings        # ?environment_id=  仅 gate_enabled / on_fail
POST   /artifact/{id}/quality-eval            # 重算 / dry_run
```

详情页（制品）：`?tab=evidence` — 六项卡片 + 门禁结论（含所用 criticality / profile）。  
服务表单：补 `criticality` 下拉（catalog）。  
环境：质量门禁独立页（模式）；平台：质量档位独立页（六项数字）。

写入主体：流水线 Job 回调；与 RegisterArtifact 并行。

**部署衔接：**

| `on_fail` | 行为 |
|-----------|------|
| `warn`（测试默认） | 选版徽章提示，不阻断 |
| `block`（生产建议） | `CreateServiceDeploy` 失败并返回 reasons |
| `off` | 不评估 |

不把 gate 写入 `AppArtifact.status`。

### 12.7 和现有模型的边界

| 已有 | 关系 |
|------|------|
| `AppArtifact.labels` | 继续用于轻量标记（`source=manual`）；**不**承载报告 |
| `deployable` / `variant=coverage` | 矩阵「能不能部署」；与质量门禁正交（coverage 镜像可能 deployable=false，但仍可有覆盖率证据挂在 build 上） |
| `AppService.criticality` | **服务重要程度**；只选档，阈值看 Profile |
| `ArtifactQualityProfile` | 按 criticality 的六项阈值；同档同步 |
| `ArtifactRetentionPolicy` | 清制品行；与质量门禁正交 |
| `promoted_from_id` | 仅溯源；证据不随行复制 |

### 12.8 分期建议

| 期 | 内容 |
|----|------|
| **P2a** | 六项证据表 + 写入/聚合 API；制品详情 evidence Tab ✅ |
| **P2b** | `AppService.criticality` + catalog；`QualityProfile` 四档；Eval ✅；**选版/列表徽章** ✅ |
| **P2c** | 环境 `gate_enabled/on_fail` ✅；**CreateServiceDeploy block** ✅；平台档位治理页 ✅ |
| **P3** | sbom/signature；misc ✅；删除制品按 artifact_id 清证据 ✅；**digest/artifact_id 孤儿证据 GC**（随 `POST /artifact/gc`）✅；示范插件 sbom/signature ✅；服务级 profile 覆盖（慎用，未做） |
| **P4a** | 制品列表运营筛：门禁结论 / 缺证据 kind / criticality / 时间窗；URL 可分享（对齐任务/流水线列表） |
| **P4b** | `/develop/artifacts/analytics` 空间质量运营大盘（Hero 进入，不进侧栏）；下钻回列表 |

### 12.9 决策摘要

1. **六项证据分表** — unit_test / coverage / code_quality / sast / sca / image_scan。  
2. **服务重要程度用 `criticality`** — 落在 AppService；不用 priority/SLA 等易混词。  
3. **阈值按 criticality 档位模板集中配置** — 同等级同步；**禁止**每服务复制 rules。  
4. **环境只控 warn/block/off** — 不与档位数字双源；档位阈值主入口在**系统设置**。  
5. **挂 digest；门禁与 status 分离；大报告外置 URI。**  
6. **符合** CMDB criticality + Sonar Quality Gate + 环境保护规则的常见组合。  
7. **上报必须鉴权**；落地靠插件市场 Job 调上报 API（§12.10）。  
8. **质量运营与策略分层**：实例看证据 Tab；空间看制品列表 + 独立分析页；**不**按项目再做一套分析产品（§12.11）。
9. **报告正文与门禁分开** — 门禁只读专有列。给人看的文件：`report_file` 优先，否则插件自己生成 HTML，原样打开。禁止用插件页面盖住 `report_file`，也禁止从正文反推门禁数字（§12.4 报告设计原则）。

### 12.10 证据上报 API、凭证与 Job 集成（拍板）

> 问题：六项信息要从 CI 写回平台；若接口裸奔则「谁都可以上报」污染门禁。  
> 原则：**有上报 API + 必须带平台凭证**；业务侧用 **Job 跑工具并回调**，平台不内置扫描引擎。

#### 12.10.1 上报 API

与 `POST /artifact/register` 同属「构建侧写接口」，统一前缀：

```text
POST /artifact/evidence/{kind}
  kind ∈ unit_test | coverage | code_quality | sast | sca | image_scan

鉴权：Auth(true) + 对 API Token 开放（middleware ROLE_API）
      PAT / 登录会话亦可（排障、补录）
权限：至少 ROLE_USER + 所属 namespace；禁止匿名
```

**请求体（所有 kind 共用信封 + 分型字段）：**

```text
digest / artifact_id? / build_id / pipeline_task_id / git_sha
namespace / service_id（必填其一可解析归属）
tool / tool_version
status: succeeded|failed|error|skipped
summary
report_uri? / raw_ref?
+ kind 专有度量字段（如 failed、line_rate、critical…）
idempotency_key?   # 建议：pipeline_task_id + kind + tool
```

| 行为 | 规则 |
|------|------|
| 幂等 | 同 `idempotency_key`（或 task+kind+tool）重复提交 → upsert 最新度量，不炸多行垃圾 |
| 历史 | 不同 task / 不同 tool 允许多版本；Eval 默认取该 kind **最新成功**一条 |
| create_by | 取自 Token 用户名（机器凭证对应服务账号用户） |
| 大报告 | 先传**环境 object_storage** 再报 `raw_ref`（+ 平台 `report_uri`）；`report_file` 优先，否则是插件自己生成的 HTML，原样保存、原样打开（§12.4 报告设计原则）。禁止把数 MB XML/JSON 塞进 body，也禁止用插件页面盖住 `report_file`。详见 [OBJECT_STORAGE_DESIGN.md](../../cmdb/facility/OBJECT_STORAGE_DESIGN.md) |

只读聚合仍走：`GET /artifact/{id}/evidence`（人用，ROLE_USER）。

`POST /artifact/register` 同样应对 **ROLE_API** 开放（Job 登记制品），与证据上报一致；管理端手工补录可继续偏 ADMIN。

#### 12.10.2 上报凭证（解决「谁都可以上报」）

| 方式 | 是否采用 | 说明 |
|------|----------|------|
| 无鉴权 / 共享万能 Key 写死在脚本 | **禁止** | 等同谁都可以上报 |
| **平台 PAT / API Token** | **采用** | 已有 `mcenter` 个人凭证；Job 经 Secret 注入 `Authorization: Bearer …` |
| 每空间「制品上报」专用服务账号 | **推荐** | 建低权限用户 + API Token，只开 evidence/register；Token 存 **namespace Secret**，Job 引用 Secret，不进 Git |
| 用户个人 PAT 绑进流水线 | 可用但不推荐 | 人走了 Token 失效；优先空间服务账号 |

```text
空间 Secret（如 devops_artifact_reporter）
  └── API Token（enabled_api 用户）
        └── Job 入参 secret_id / 环境变量 DEVOPS_TOKEN
              └── curl/SDK → POST /artifact/evidence/{kind}
```

审计：`create_by` = 凭证对应用户；可加 labels `source=job`、`job_name=`。  
轮转：走现有 Secret 轮转；泄露即吊销 Token。

#### 12.10.3 Job 怎么切：按类型 vs 按技术栈

| 策略 | 优点 | 缺点 |
|------|------|------|
| **每种证据一个 Job** | 和六项/门禁一一对应；编排直观 | 同语言可能拆太碎 |
| **每个技术栈一个大 Job** | 一次跑完 go 的测+覆盖率 | 职责糊、难复用到别的栈；失败重跑成本高 |
| **混合（采纳）** | 贴合工具与语言真实边界 | 需约定命名 |

**拍板：混合，按「谁解析报告」切 Job，而不是机械 6 或机械按语言。**

```text
① 语言强相关（单测 / 覆盖率 / 部分代码质量）
   → 按技术栈出 Job（或一个 Job + language 入参）
   例：gotest_report、java_surefire_jacoco、node_jest_coverage
   一个 Job 可连续上报 unit_test + coverage（两次 POST）

② 工具强相关（SAST / SCA / 镜像扫描 / Sonar）
   → 按工具/证据类型出 Job（与语言弱绑定，入参给路径/镜像）
   例：semgrep_sast、trivy_sca、trivy_image_scan、sonarqube_code_quality

③ 禁止
   → 平台内核跑扫描；Job 脚本里写死用户密码；无 Token 调上报 API
```

插件市场归类（已有 category 可复用）：

| Job 能力 | category | subcategory 示例 |
|----------|----------|------------------|
| 单测/覆盖率上报 | `test` | `go` / `java` / `node` / `unit` |
| SAST / SCA / 镜像扫描 | `security` | `sast` / `sca` / `image_scan` |
| Sonar 等代码质量 | `test` 或 `security` | `code_quality` |
| 登记制品 | `artifact` | `register` |

流水线模板典型编排：

```text
build → register_artifact
     → [并行] gotest_report | trivy_image_scan | semgrep_sast | sonarqube_…
     →（可选）quality_eval 仅展示；真正 block 在部署 CreateServiceDeploy
```

Job 职责边界（每个上报类 Job 固定三步）：

```text
1. 跑工具 / 读已有报告文件
2. 解析为平台度量字段（failed、critical…）
3. 带凭证 POST /artifact/evidence/{kind}（digest/build_id 从上游参数注入）
```

#### 12.10.4 与门禁的关系

- Job **只上报事实**，不在 Job 里写死「是否允许部署」。  
- 是否 block 由 **criticality Profile + 环境 on_fail** 在部署时评估。  
- 缺少某 `require=true` 的 kind → Eval fail（与报了不合格同一效果）。

#### 12.10.5 分期

| 期 | 内容 |
|----|------|
| P2a | 六项 `POST /evidence/{kind}` + Auth/ROLE_API + 幂等；文档示例 curl |
| P2b | 空间「上报服务账号」指引 + **Go 示例插件**真正跑工具并上报 |
| P2c | ✅ 按栈补齐 Java / Node / Python；完整 CI 模板见 [`docs/templates/`](../../../docs/templates/) |

#### 12.10.6 插件骨架（已落库）

仓库路径：[`plugins/artifact_evidence/`](../../../plugins/artifact_evidence/)

**目录约定：** 语言强相关放 `{lang}/`（`go/` / `java/` / `node/` / `python/`）；跨语言通用放 `artifact_evidence/` 直下（`register/`、`image_scan/`、`sbom/`、`signature/`）。

| 栈 | 五项 Job | 默认工具 |
|----|----------|----------|
| Go | `go_unit_test` … `go_sca` | go test / golangci-lint / gosec / govulncheck |
| Java | `java_unit_test` … `java_sca` | Surefire / JaCoCo / Checkstyle / SpotBugs / Trivy |
| Node | `node_unit_test` … `node_sca` | Jest / Istanbul / ESLint / Semgrep / npm audit |
| Python | `python_unit_test` … `python_sca` | pytest / coverage.py / Ruff / Bandit / pip-audit |
| 通用 | `register_artifact`、`image_scan`、`sbom`、`signature` | — |

共用 `common.PostEvidence` / `PostRegister`；默认 `dry_run=true`。一键构建：`plugins/artifact_evidence/Makefile`。导入清单：[`docs/templates/IMPORT.md`](../../../docs/templates/IMPORT.md)。

### 12.11 质量运营分析（拍板）

> 背景：证据 Tab 回答「这一版过不过」；运营还要问「这个空间最近质量怎么样、哪类证据总缺、哪个服务一直挂门禁」。  
> 这与任务执行 / 流水线运行已经落地的 **列表操作面 + 同模块独立分析页** 是同一类用户任务，不要另起产品。

#### 12.11.1 行业对照：三件事，不是一张页

| 行业面 | 例子 | 本平台已有 / 应对 |
|--------|------|-------------------|
| **实例报告** | Harbor 扫这一 digest；GitHub Checks；Sonar 某次分析 | 制品详情 `?tab=evidence` + Eval 徽章 ✅ |
| **策略** | Sonar Quality Gate；Xray Watch；GitHub Environment protection | 平台四档 × 空间 overlay × 环境 warn/block ✅（§12.5） |
| **组合运营** | GitHub Security Overview（Org）；GitLab Security Dashboard（Group）；Sonar Portfolio | **缺**：空间级切片与聚合，不是再做一个「每项目 Sonar」 |

行业 **不会** 把组合看板塞进单个镜像详情，也 **不会** 把阈值配置和 CVE 排行做成同一个 Tab。  
「每个 Git 仓一个 Security 页」在 GitHub/GitLab 成立，是因为 **仓 = 租户边界**。本平台租户边界是 **空间（namespace）**，制品列表已经按当前空间过滤——再给每个空间项目详情做一套独立分析产品，等于把同一份数据复制第二份入口。

#### 12.11.2 归属（谁用、主入口）

| 层 | 入口 | 谁用 | 职责 | 谁改数字 |
|----|------|------|------|----------|
| **实例** | `/develop/artifacts/:id?tab=evidence` | 发布人 / 排障 | 本 digest 六项事实 + 本次 Eval | 只读 |
| **空间 · 操作** | `/develop/artifacts` | 发布 / 值班 | 筛出版本：门禁结论、缺证据、关键级、时间窗、应用/服务/环境 | 不改阈值 |
| **空间 · 运营** | `/develop/artifacts/analytics` | 空间质量 / 平台看本空间 | 窗口内通过率、缺检、漏洞积压、差服务排行；点图回列表 | 不改阈值 |
| **空间 · 策略** | 交付 Hub → 质量独立页 | 空间管理员 | 沿用 / 加严 overlay | 可加严 |
| **环境** | 环境 · 质量门禁 | 环境负责人 | 仅 `gate_enabled` / `on_fail` | 只改模式 |
| **平台 · 策略** | 系统设置 · 质量门禁 | 平台治理 | 四档 × 六项基线 | 改基线 |
| **平台 · 跨空间总览** | **不做（P5 以后）** | 平台 CISO | 仅当「多空间治理」成为独立岗位任务 | — |

**主入口只有「应用制品」**。分析大盘不进侧栏，从列表 Hero「质量分析」进入；`activeMenu=AppArtifactList`。禁止再拆 Tab。

空间详情 **不** 增加 `?tab=quality` / `?tab=quality-analytics`。交付 Tab 继续只做 **策略 Hub**。若要提示运营数字，最多在 Hub 质量卡上放 **一句摘要 + 跳转**（如「近 7 天门禁通过 92%」），禁止把图表或排行表复制进项目详情。

#### 12.11.3 否决的方案

| 方案 | 结论 | 原因 |
|------|------|------|
| 每个项目 `/project/:id/quality-analytics` | **否决** | 与空间作用域的制品分析重复；会诱使拆空壳 Tab；策略与观测混在项目详情 |
| 证据 Tab 里做趋势图 | **否决** | 实例页密度已够；违反「列表/详情不做图表」（与 ANALYTICS 任务/流水线一致） |
| 制品列表内嵌图表 | **否决** | 列表是操作面；筛选项补齐即可 |
| 侧栏新增「质量分析 / 安全中心」 | **否决** | 与任务/流水线分析 IA 不一致；侧栏只保留主入口 |
| 把分析塞进系统设置「质量门禁」 | **否决** | 设置页是改基线的人；运营是看本空间产出的人 |
| 按环境复制一份分析页 | **否决** | 环境只控 warn/block；分析用列表/大盘的 `environment_id` 筛选 |
| 引入第二套时序库 | **否决（本期）** | 与任务分析相同：证据表 + Eval 快照足够 |

#### 12.11.4 两问两套粒度（避免把历史行当「当前质量」）

同一 digest 可在多环境各有一行制品；历史 tag 会把「当前能不能发」稀释掉。运营必须拆开：

| 问题 | 粒度 | 用途 |
|------|------|------|
| **现在能不能发？** | 当前空间、`status=available`，按 `(service_id, environment_id)` 取 **最新一条**（钉住优先） | 在库可发：门禁通过率、缺证据率、Critical 未清 |
| **最近质量在变好还是变差？** | 窗口内新登记或新写入证据（`create_at` / `recorded_at`） | 产出质量：通过率、覆盖率 P50、新引入 high/critical |

大盘默认时间窗与任务分析同源：catalog `duration_windows`（24h / 7d / 30d）。  
**默认看「在库可发」+「窗口内产出」两组 KPI**，不要混成一个「平均分」。

证据挂在 digest 上：聚合时按 digest 去重，避免 test/prod 两行把同一次扫描算两次。

#### 12.11.5 列表筛（P4a，操作面）

在现有应用 / 服务 / 环境 / 状态之上补运营常用条件（选项走 `GET /artifact/catalog`，禁止前端写死）：

| query | 含义 | 下钻来源 |
|-------|------|----------|
| `window` | 登记时间下界 24h\|7d\|30d | 分析页 |
| `eval` | 门禁 `pass\|warn\|fail\|off` | 点通过率图 |
| `missing` | 缺某 kind（六项之一） | 点缺检条 |
| `criticality` | 服务关键级 | 点档位构成 |
| `min_critical` / `min_high` | SCA 或 image_scan 严重数下限 | 点漏洞积压 |

实现要点：列表已有 `POST /artifact/quality-eval/batch` 徽章；筛 `eval` / `missing` 须服务端能过滤（禁止只在当前页前端滤）。时间窗复用 `task.ResolveListSince`。

#### 12.11.6 分析页（P4b）

路径：`/develop/artifacts/analytics`。布局对齐任务执行分析（KPI → 图 → 排行 → 下钻）。

建议首期图表（都可点回列表）：

1. 在库可发：Eval 构成（pass / warn / fail / off）  
2. 六项缺检率（available 最新版）  
3. 窗口内：SCA / image_scan 的 critical+high 分布  
4. 差服务排行：按 fail 次数或 P95 critical（点 `service_id` + `eval=fail`）

样本上限：当前空间 available 全量（通常远小于任务 8000）；窗口内证据按 `recorded_at` 新→旧截断（建议 5000）。百分位与构成在服务端算。

API：`GET /api/devops-server/v1/artifact/analytics?window=` **注册在 `/{id}` 之前**。

#### 12.11.7 与任务 / 流水线分析的分工

| 大盘 | 看什么 |
|------|--------|
| 任务执行分析 | Job 脚本耗时、排队、Agent 容量 |
| 流水线运行分析 | DAG 墙钟、准入、取消、模板 |
| **制品质量分析** | 证据是否齐、门禁过不过、漏洞/覆盖是否在恶化 |

不要在质量大盘里再画流水线失败率——那是流水线页的事。质量页可以从差服务跳到该服务最近制品，再从制品跳流水线，用足迹返回。

#### 12.11.8 非目标

- 不做「项目级 Sonar 替代」（无独立项目分析产品、不进项目顶层 Tab）。  
- 不在证据 Tab / 交付 Hub 画图。  
- 不把 SLO 阈值做成第二套系统设置（先观测 P4，再谈目标）。  
- 不做跨空间平台总览（直到有明确的平台治理岗位任务）。
