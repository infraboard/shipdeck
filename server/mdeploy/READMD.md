# 部署中心（mdeploy）

> 状态：**P0–P2 主链路已落地**（四包 + Pipeline 绑定 + K8s 同步 + Provider + 蓝绿/金丝雀账本 + Exposure 声明）  
> **发布中心整体设计（评审稿）**：[DESIGN.md](./DESIGN.md)（部署单元 + 部署动作 + 流量控制概念）  
> 本文件为实施摘要与包索引；配置块见 [deploy_config/DESIGN.md](./deploy_config/DESIGN.md)

## 1. 一句话

**部署中心**管理「服务在某环境下如何跑、用什么配置、实际跑出了谁、每次怎么发」。

- 产品入口：运维部署 → 侧栏 **服务部署**；研发交付 → **应用发布**（发版单：[apprelease/DESIGN.md](./apprelease/DESIGN.md)）
- 列表主资源：**部署单元**（`DeployUnit`）；发版意图主资源：**ApplicationRelease**
- 执行：交给 **Flow Pipeline**（构建/晋升）；放量执行在 **ReleaseSession / Program**
- 环境 / 设施：仍归 **CMDB**
- 构建身份：仍归 **Flow Application / AppService**
- 制品门槛：仍归 **Flow Artifact**（mdeploy 与 apprelease 调用）

---

## 2. 命名

| 层级 | 名称 | 说明 |
|------|------|------|
| 侧栏菜单 | **服务部署** | 能力入口（不是领域实体名） |
| 列表主资源 | **部署单元** | `DeployUnit` |
| Go 包 | `deploy_unit` / `deploy_config` / `service_instance` / `service_deploy` / `deploy_control` / `deploy_template` / `deploy_spec` / **`apprelease`** / **`space_release_policy`** / `release_session` / `release_program` / … | 本目录下包；发版单见 [apprelease/README.md](./apprelease/README.md)；空间交付配置见 [SPACE_DELIVERY_SETTINGS.md](./SPACE_DELIVERY_SETTINGS.md) |

弃用易混叫法：应用集群、对外主名「工作负载」、把「服务部署」当成实体类型名。

---

## 3. 领域全景与边界

```text
flow.AppService ──service_id──► DeployUnit ◄──environment_id── cmdb.Environment
                                    │
                    ┌───────────────┼───────────────┐
                    ▼               ▼               ▼
              DeployConfig   ServiceInstance  ServiceDeploy
              (1:1 配置组合)   (1:N 运行成员)   (1:N 部署记录)
                    │                               │
              ConfigAsset ◄── Binding               ├──► flow.Pipeline（执行）
              (可复用/内控)                          └──► 回写 Instance / 状态
```

### 3.1 五域各管一问

| 域 | 对象 | 一问 | 包 |
|----|------|------|-----|
| 发版意图 | **ApplicationRelease** | 这次发什么、过哪些环境、如何回滚？ | `apprelease` |
| 载体 | **DeployUnit** | 以什么形态、投到哪里跑？ | `deploy_unit` |
| 配置 | **应用配置**（DeployConfig / ConfigBlock） | 用哪些配置、如何注入？ | `deploy_config` |
| 成员 | **ServiceInstance** | 实际跑起来的是谁、状态如何？ | `service_instance` |
| 动作 | **ServiceDeploy** | 这一次怎么发、结果如何、如何回滚？ | `service_deploy` |

### 3.2 不放进 mdeploy

| 归属 | 内容 |
|------|------|
| `flow/application` | 仓库、构建、服务元数据 |
| `cmdb` | 环境治理、**公共设施（含多套 kubernetes）**、主机池 |
| `flow/pipeline·job·agent` | 具体执行步骤、调度、日志流 |
| `server/pkg` | 平台客户端与校验（kube / vm / aws / apisix）、catalog 契约 |
| **mdeploy** | 期望态、配置组合、实例视图、部署记录与策略 |

---

## 4. DeployUnit — 多态部署载体

**定义**：`AppService` × `Environment` × 某运行形态 的长期管理对象。

### 核心维度

```text
Platform        平台族：k8s | vm | aws | …
Kind            形态（随 Platform）：k8s → deployment|statefulset|…；
                vm → instance_group|blue_green|master_slave|…；aws → lambda|cfn_stack|…
Target          投放目标（facility_ref / facility_pool / K8s NS / …；兼容 cluster_*）
                公共设施可发现可引用；凭证 Facility→Secret；生产同 pool 双设施
InstanceModel   实例拓扑：replicas | members | singleton | resources
WorkloadSpec    期望态：制品、副本、Kind 专用参数（不进配置中心）
```

**唯一键**：`(namespace, service_id, environment_id, platform, kind, name)`  
同服务同环境可并存多种形态（如 Deployment + CronJob，或另加 CFN Stack）。

**发布档案**（标准/验证集群、蓝绿槽位、泳道 `lane_id`）：见 [DESIGN.md](./DESIGN.md) §3。载体字段 `platform/kind` 与发布档案 `capacity_class/release_shape/slot_role` 正交，勿混用。

| 含 | 不含 |
|----|------|
| 身份、投放、WorkloadSpec、生命周期 | 业务 KV/密钥、实例清单、某次发布过程 |

---

## 5. 应用配置（deploy_config）— 配置块

> **正在重设计为「配置块」模型**，详见 [deploy_config/DESIGN.md](deploy_config/DESIGN.md)。  
> 下文为现行实现摘要；落地后以配置块 + 关联为准。

**定义**：与 DeployUnit **最多 1:1** 的配置组合根（**可选**：无配置时可不建根）。

### 5.1 目标结构（新）

```text
DeployUnit  （可无配置）
  └── ConfigAttachment[] ──► ConfigBlock（env | file；private | public）
```

- 配置非必填；单元侧可挂公共块、加私有块、从其他环境复制预填  
- 公共块：运维部署「公共配置」；空间或按服务共享  
- 文件块关联时指定 `mount_path`；部署时合并后按平台注入/挂载  
- 敏感：env 关联 Secret；文件内 `${secret:name}`  
- 版本与回滚：见 [DESIGN.md](deploy_config/DESIGN.md) §5

### 5.2 现行结构（旧，待迁移）

```text
DeployConfig
  ├── LocalItems[]          单元自有非敏感配置
  └── Bindings[] ──► ConfigAsset   可复用资产（常由内控维护）
```

- 同一 Asset 可绑定多个 Unit（复用）
- 敏感配置只存在 Asset；单元侧只绑定 + 键映射
- **禁止**将 `secret | critical` 写成 LocalItem
- 部署时解析绑定并注入，而不是把密文抄进服务可编辑区

### 5.2 投递方式（仅两种）

| Delivery | 部署时行为 |
|----------|------------|
| **env** | 注入进程环境变量 |
| **file** | 按 `MountPath` 合并后，挂载/写出到指定路径 |

```text
EffectiveConfig = {
  Env:   map[string]string
  Files: map[mountPath][]byte
}
```

同名 env key、或同路径文件无法合并 → **报错**。

### 5.3 Provider 分层

| 角色 | Provider | 行为 |
|------|----------|------|
| **默认** | **`native`（平台自研）** | 完整实现 env + file；无第三方也能跑 |
| **可选适配器** | k8s_configmap / k8s_secret / apollo / nacos / vault … | 独立注册；默认不破坏原客户端用法 |

外部适配默认策略：

| Provider | 默认 SyncMode | 说明 |
|----------|---------------|------|
| Apollo / Nacos | `bootstrap` | 只注入连接信息，业务配置仍由 SDK 拉取 |
| Vault | `inject_ref` | Agent/CSI 注入，不导出明文进库 |
| K8s CM/Secret | `k8s_object` | 按需同步为 K8s 对象 |
| 任意 | `materialize` | 显式开启才把内容拉平进 env/file |

`Providers[]` 为空 = 仅使用 native。

| 含 | 不含 |
|----|------|
| 组合、资产、绑定、生效预览/发布、Provider 挂接 | Workload 副本/镜像（Unit）、部署波次（ServiceDeploy） |

---

## 6. ServiceInstance — 多态运行成员

**定义**：DeployUnit 下真实运行成员的视图（以同步/Upsert 为主，非用户手建）。

| Kind | 场景 |
|------|------|
| `pod` | K8s Pod（默认同步粒度） |
| `container` | K8s 内容器，或普通虚拟机上的容器（`HostId` + `RuntimeEngine`） |
| `vm` | 虚拟机部署中的虚拟机实例 |
| `process` / `cloud_resource` | 可扩展 |

结构：`Kind` + `Location` + `Runtime` + `Status`，可选 `ParentInstanceId`（如 vm → 其上 container）。

与 Unit.`InstanceModel`：`replicas`→pod；`members`→vm 或宿主机容器；`singleton`→单成员。

| 含 | 不含 |
|----|------|
| 成员身份、定位、画像、就绪与相位 | 如何发布到该成员（Deploy + Pipeline） |

---

## 7. ServiceDeploy — 部署动作与审计记录

**定义**：一次「部署」动作产生 **一条不可抹掉的部署记录**，是审计与回滚主线。具体负载操作通过绑定 **Flow Pipeline** 编排。

### 7.1 生命周期

```text
CreateServiceDeploy（落记录 + 快照制品/配置/策略）
  → 按 Strategy 推进波次 / 批次 / 颜色
  → 触发 Pipeline，写入 PipelineTaskId
  → 回写 Status / Progress；同步 ServiceInstance
  → success | failed | cancelled | paused

回滚 = 基于历史成功记录再 Create 一条新记录（RollbackFromDeployId）
       不改写旧单
```

### 7.2 策略抽象（模块必须支撑）

| Strategy | 含义 | 人介入 |
|----------|------|--------|
| `rolling` | K8s 等滚动更新，最简无人值守 | 默认无 |
| `sequential` | 逐成员；虚拟机常见 BatchSize=1（一台完成再下一台） | 可选暂停 |
| `blue_green` | 蓝/绿两组，闲置色发布后切流 | 切流常需确认 |
| `canary` | 分步放量 | 常分步确认 |
| `recreate` / `custom` | 重建 / 全交 Pipeline | 视情况 |

策略参数：`StrategySpec`；进度：`Progress`（波次、颜色、完成/失败的 instance keys）。

默认 Pipeline 可按 `(platform, kind, strategy)` 注册表解析。

| 含 | 不含 |
|----|------|
| 动作记录、策略与进度、快照、Pipeline 关联、回滚关系 | ansible/helm/kubectl 实现；长期期望态（Unit/Config） |

---

## 8. 一次部署串联

```text
User 选定 DeployUnit + 制品
  → CreateServiceDeploy(strategy)
  → 钉住 DeployConfig.Revision，计算 EffectiveConfig
  → 写入 SpecSnapshot / ConfigSnapshot
  → 按策略触发 Flow Pipeline
  → Pipeline：注入 env / 挂载 file / 更新负载
  → 同步 ServiceInstance，回写 Deploy Progress/Status
  → 需要时 Advance（下一批 / 切流）或 Rollback（新开记录）
```

---

## 9. 包与接口方向

| 包 | package | 主 API |
|----|---------|--------|
| `deploy_unit` | `deployunit` | Create / Update / Query / Describe / Delete |
| `deploy_template` | `deploytemplate` | 环境级部署骨架；Resolve / Render（设计见 [deploy_template/README.md](deploy_template/README.md)） |
| `deploy_config` | `deployconfig` | Asset CRUD；Ensure/Describe Config；LocalItem；Binding；Preview/Publish；UpdateProviders |
| `service_instance` | `serviceinstance` | Sync / Upsert / Query / Describe / Delete；UpdateStatus |
| `service_deploy` | `servicedeploy` | Create / Advance / Cancel / Rollback；Query / Describe |

- 表前缀：`mdeploy_*`
- 跨包只引用 ID；Describe 时可装配关联

---

## 10. 与周边系统

| 依赖 | 用法 |
|------|------|
| AppService / Environment | Unit 强引用；创建时校验存在与权限 |
| Agent `env_name` | 与 `Environment.Name` / Unit.`EnvName` 对齐 |
| Pipeline | `(platform, kind, strategy)` → 默认模板 |
| Facility | Asset 可引用设施元数据，不代替 Asset |

---

## 11. 分期

### P0 — 契约与骨架

- 四包 `model` / `interface` / `enum`
- Unit + Config（native 组合）+ Instance 模型 + Deploy 记录（含 strategy 字段）CRUD
- 菜单「服务部署」→ 部署单元列表 / 详情壳

### P1 — 可跑通

- native EffectiveConfig 注入（联调一种 Runtime）
- `rolling` + `sequential` 执行 + Pipeline 绑定
- Pod / VM 实例同步

### P2 — 高级能力

- `blue_green` / `canary` 与人工确认
- K8s CM/Secret、Apollo/Nacos bootstrap、Vault inject 适配器
- 访问配置（Exposure）

---

## 12. 已拍板决策

1. 菜单 **服务部署**；主资源 **部署单元**
2. Unit = `Platform × Kind × Target × WorkloadSpec`
3. Config = 组合根；Asset 复用；密文走绑定；投递仅 **env + file**
4. 默认 Provider = **native**；其它配置中心 **独立适配**
5. Instance = `Kind(pod|container|vm|…) + Location + Runtime + Status`
6. Deploy = **动作记录** + **Strategy** + **Pipeline**；回滚开新单
7. 执行 / 构建 / 环境目录分属 flow / cmdb，mdeploy 不越界

---

## 13. 实施进度

| 项 | 状态 |
|----|------|
| 设计定稿 | 完成（本文） |
| 四包 model/enum/interface | 完成 |
| 四包 impl + AutoMigrate | 完成 |
| 四包 REST API | 完成 |
| `main.go` 注册 mdeploy | 完成 |
| 前端 API `mdeploy.js` | 完成 |
| 服务部署列表 / 详情 / 新建编辑 | 完成 |
| CreateDeploy：配置快照 / 策略进度 / Pipeline 绑定触发 | 完成 |
| SyncInstance：副本占位 + Unit 就绪回写 | 完成 |
| 创建 Unit 校验 App/Service/Env | 完成 |
| 应用配置 Tab（配置块关联 / 发布） | 完成 |
| Pipeline 状态回写 + 部署推进/取消/回滚 UI | 完成 |
| native EffectiveConfig → Pipeline params 注入约定 | 完成 |
| Unit 默认 Pipeline 模板 Annotation | 完成 |
| 轻量 K8s REST 同步 Pod（Env 凭证） | 完成 |
| 外部 Provider 适配器（k8s CM/Secret、Apollo/Nacos、Vault） | 完成 |
| 蓝绿/金丝雀策略账本 + 人工切流/放量 | 完成 |
| DeployUnit Exposure 访问配置 | 完成 |
| Exposure → Pipeline params 注入约定 | 完成 |
| 配置资产绑定 UI + 快速建资产 | 完成 |
| Exposure 由 Pipeline Job 落实到真实 Ingress/Service | 待做（执行侧 Job） |
| **第五轮设计**（见 `DESIGN.md`）ReleaseSession + 发布会话动作 | 完成 |
| 泳道 `lane_id` 槽位唯一索引 + §3.5 完整性校验 | 完成 |
| Pipeline `release_session_open` 插件 + 任务 output 链会话 | 完成 |
| 发布会话列表/详情 UI（泳道单元选择、continue_batch、白名单） | 完成 |
| 发布会话一级菜单 + 独立创建页（泳道作用域） | 完成 |
| TrafficAdapter Webhook 执行面（P3 首期） | 完成 |
| APISIX Admin API 独立客户端（`server/pkg/apisix`） | 完成 |
| 流量执行面 APISIX（`traffic/DESIGN.md` A–F） | 完成 |
| 全链路染色 discovery（`discovery/DESIGN.md` D1–D4） | 完成 |
| 网关设施 + 管理视图（`gateway/`） | G1–G6 完成；切流归 traffic Adapter |
| 云厂商 LB / Ingress / Mesh 内置 SDK（P3+） | 待做 |
| traffic APISIX 集成测试（`make test-traffic-integration`） | 完成 |
