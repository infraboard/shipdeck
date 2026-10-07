# 系统组件自安装设计（网关先行）

> 目标：把 APISIX 这类 shipdeck 自身依赖的组件，变成可以用发布/部署能力安装、升级、回滚的
> **系统组件**，装在系统空间（`system`）下。做到「点一下安装系统组件 + 简单配置」即可闭环。
>
> 本文记录**已确认的决策**、现状盘点与缺口、以及分期与验收标准。不含未确认的取舍。

## 0. 已确认的决策（用户拍板）

| 编号 | 决策 | 影响 |
|---|---|---|
| **D1** | **平台自身跑在集群外**（宿主机）为第一目标：shipdeck 可能管理多套网关、还要处理虚拟机部署，**自身不依赖 k8s 也能用**；若存在 k8s 集群，也支持把平台部署进集群 | 网关安装后的**可达性必须由安装过程自己解决**；组件抽象**不能绑死 k8s** |
| **D2** | facility **自动创建 + 允许手工接管** | 安装成功即闭环（网关页立刻可用），同时不锁死人工登记/接管 |

## 1. 组件模型

一个「系统组件」不是一个部署单元，而是：

```
SystemComponent（组件定义，平台内置）
  ├─ 参数（安装时填：命名空间 / 暴露方式 / 存储大小 / 管理员密钥 …）
  └─ 一组 DeployUnit（每个工作负载一个单元）+ 组件级编排（顺序 / 依赖 / 健康门禁）
        └─ 安装成功 → 自动登记 Gateway Facility（D2）+ 写入 admin key secret
```

**为什么是一组单元而不是一个单元**：现有执行器 `K8sDeploymentExecutor.Supports()` 要求
`unit.Kind == KIND_DEPLOYMENT`，一个单元驱动一个 Deployment；而网关是
`etcd(Deployment+PVC) + apisix(Deployment) + 2×Service`。拆成单元可以复用现成能力：
- 每个 Deployment → 一个部署单元
- Service → 各单元的 `exposure` 已会渲染并 apply（`WorkloadServiceYAML` + `ApplyServiceYAML`）
- 于是**只需要补 PVC**（见 §4 缺口 G2）

## 2. 安装流程（平台在集群外）

```
1. 选组件 + 填参数
2. 平台按参数生成一组 DeployUnit（写进 system 空间）
3. 逐个部署：ConfigMap/Secret → PVC → Deployment → Service
   （顺序由组件编排保证：配置与存储必须先于负载）
4. 健康门禁：Deployment 就绪 + Admin API 探活
5. 自动登记 Facility：
     gateway.address        = 推导出的 Admin 地址
     gateway.dataplane_url  = 推导出的数据面地址
     admin key = 安装时生成/传入，写入 secret，并回填 facility.credential_secret_id
   → 网关管理页立刻出现且 active（D2）
6. 失败：不登记 facility，按单元回滚
```

**关键约束**：安装会话**不能绑 traffic_binding**（不能依赖网关自己来切自己的流量），
必须走无流量阶段（single/rolling）。

## 3. 可达性与地址推导（D1 的直接后果）

平台在集群外，而组件装在集群内 → 必须解决"宿主机怎么访问集群内的 Admin API 与数据面"。

| 平台位置 | 网关位置 | Admin / 数据面地址 | 说明 |
|---|---|---|---|
| **集群外（第一目标）** | 集群内 | ① `node_port`（网关自身 2 个口）② 受管 `port-forward` ③ `load_balancer` | ①②③ 都是"前门"暴露，**不是**给每个业务开洞；生产对应 LB/Ingress |
| 集群外 | 集群外（Docker/VM） | 设施 `address` 直接写宿主可达地址 | 现在这套 |
| 集群内 | 集群内 | `svc.ns.svc:9180 / :9080`（ClusterIP） | 平台进集群后的形态，最干净 |

**推导规则**：`exposure.type` 作为安装参数 → 平台按上表推导 `facility.address` /
`dataplane_url`；推导结果记进 facility，**允许人工接管后覆盖**（D2）。

> 本机偏好顺序建议：**受管 port-forward > 网关自身 NodePort**。
> 理由是仓库已发生过 11+ 个业务 NodePort 造成的端口冲突与生产不匹配问题（见
> `docs/APISIX_K8S_MIGRATION.md`），网关自身只占 2 个口也应尽量避开 NodePort。

## 4. 现状盘点与缺口

### 已经具备
| 能力 | 位置 |
|---|---|
| 系统空间 `system`（"承载全局/平台级资源，不可删除"），且已有先例（环境模版固定落系统空间） | `mcenter/namespace/const.go`、`deploy_template/impl/template.go` |
| 部署单元 = 一个 k8s 工作负载（Deployment/StatefulSet），带曝光声明 | `mdeploy/deploy_unit` |
| Service 由 exposure 渲染并 apply | `deploy_unit.WorkloadServiceYAML` + `kube.ApplyServiceYAML` |
| **应用配置下发**（本轮新做，见 §5） | `deploy_config.ResolveEffectiveConfig` + `kube.BuildConfigMountPlan` + 执行器注入 |

### 缺口
| 编号 | 缺口 | 证据 | 影响 |
|---|---|---|---|
| **G1** | **单元声明的清单不下发**：执行器只读 `KindSpec["deployment_name"]`/`container_name`，**从不读 `KindSpec["manifests"]`**；真实部署来自**环境部署模板**渲染，之后只做 patch | `service_deploy/executor/`；`k8s_render.go` 用 `deploytemplate.Render` | 用户在「部署配置」里写的 YAML **不生效** —— 两个真相来源。组件若基于它定义会静默失效 |
| **G2** | **PVC 不支持**：没有 PVC 的 apply 原语，也没有任何地方创建 PVC | `kube` 只有 Deployment/Service/ConfigMap/Secret 级原语 | etcd 无法持久化，pod 重建路由表全丢 |
| **G3** | **多资源编排**：没有"一个组件 = 多单元 + 顺序 + 依赖 + 健康门禁"的概念 | 无 `SystemComponent` 相关代码 | 安装顺序（配置/存储先于负载）无人保证 |
| **G4** | **facility 自动登记**：facility 目前只能人工登记 | `cmdb_facilities` kind=gateway | 安装不闭环 |
| **G5** | 平台内置配置块缺失（插件 lua 随平台版本下发） | `deploy_config` 无 builtin/seed | 会出现"平台升级了、网关还是旧插件"（已真实踩过） |

## 5. 本轮已完成：应用配置下发（G1 的邻居，也是用户点名要的）

链路（已实现并单测）：
```
单元关联的应用配置
  → deploy_config.ResolveEffectiveConfig（不脱敏，给真值）
  → kube.BuildConfigMountPlan（FileEntry{MountPath,Content,FileMode} → ConfigMap/Secret + Volume + SubPath 挂载）
  → 执行器：先落 ConfigMap/Secret，再把 Volumes/VolumeMounts/ConfigDigest 注入 Deployment
     （创建与滚动两条路径共用同一套补丁；digest 注解用于触发滚动，因为 subPath 不随 ConfigMap 更新）
```
- 没有关联配置时是**空操作**，不影响既有单元。
- 已知限制：`FileBlob` 无"密文文件"标记 → 文件统一落 ConfigMap；`ConfigMountFile.Secret` 已预留，
  待 config block 的 file entry 支持 secret 标记后即可承载网关 admin key。

## 6. 分期与验收

| 阶段 | 内容 | 验收 | 状态 |
|---|---|---|---|
| **P0** | 解决 **G1/G2**：清单真相来源定为「单元声明的清单为准，模板仅作生成器」；执行器整包 apply 单元清单，白名单 kind 覆盖 Deployment/StatefulSet/Service/Ingress/**ConfigMap/Secret/PVC**，并保证「配置/存储 → 入口 → 负载」的应用顺序 | 在「部署配置」声明 ConfigMap/PVC，重部署后集群里真的出现对应对象 | **已实现**（单测覆盖优先级与顺序；端到端待做） |
| **P1** | 解决 **G3**：组件编排（多单元 + 顺序 + 依赖 + 健康门禁） | 网关组件能被"一次性"装起来，etcd 数据持久 | **已实现**（单元物化 + 按序触发 + 集群级健康门禁；端到端实装待跑） |
| **P2** | 解决 **G4**：安装成功自动登记 facility（按 §3 表推导地址）+ admin key secret；支持手工接管 | 安装完网关页立刻 active；改 facility 地址不被回写覆盖（接管语义） | **已实现**（地址推导 + 安装记录 + 应用配置物化 + 设施登记；端到端实装待跑） |
| **P3** | 解决 **G5**：平台内置配置块（插件 lua 随版本 seed）+ 版本一致性校验 | 平台升级后网关插件自动跟随，且不一致会被检查报出 | 待做 |
| **P4** | 组件抽象推广到非 k8s（VM 部署）与其它组件（Vault/MinIO/Registry） | 与 D1「不依赖 k8s 也能用」一致 | 待做 |

### P0 实现说明（已落地）

- **真相来源**：`deployunit.DeclaredManifests`（单元声明了什么）+ `deployunit.DesiredKubeDocs`
  （**声明优先，模板兜底**）—— 与配置预览 `RenderWorkloadConfig` 的优先级**完全一致**，
  不再出现「页面看到一套、部署另一套」。
- **应用**：`kube.ApplyManifestDocs` 按「ConfigMap/Secret/PVC → Service/Ingress → Deployment/StatefulSet」
  的顺序创建或更新；kind 白名单之外的文档**直接报错**，不静默跳过。
  - PVC 只创建不更新（spec 大多不可变，硬更新会被 apiserver 拒绝），已存在即幂等成功。
  - Secret 的 `stringData` 会先折叠进 `data`，保证「改 YAML 里的 stringData」在已存在对象上也生效。
- **执行器**：只有在单元**确实声明了清单**时才走新路径；没声明的单元仍走原来的
  「模板渲染 + 滚动 patch」，既有行为零变化（这是刻意留的兼容边界）。
- 校验层同步放开 ConfigMap/Secret/PVC 的 dry-run，清单包能过校验再下发。


## 7. 已确认的取舍

- **清单真相来源 = ①「单元声明的清单为准，模板仅作生成器」**（已确认并已实现，见 §6）。
  理由：与配置预览的既有优先级一致；否则「部署配置」永远是第二真相，组件类单元一定返工。

## 8. P1 设计：组件 = 内置应用 + 服务 + 单元（复用现成能力）

P1 的形态由两条**核实过的代码事实**决定（不是猜的）：

| 事实 | 证据 | 含义 |
|---|---|---|
| 部署单元**强制**要求 `app_id` / `service_id` / `environment_id` | `deploy_unit/model.go` 的 `validate:"required"` + `CreateDeployUnit` 跑 `in.Validate()` | 组件单元**不能**脱离应用/服务存在 |
| `application` / `deploytemplate` 依赖**只在 `k8s_render.go`**，而该文件只被「未声明清单」的老路径调用 | `service_deploy/executor/k8s_render.go` | 组件单元一旦**声明清单**，就不需要应用/模板即可渲染 |

**结论（P1 形态）**：

```
系统组件（平台内置，数据驱动）
  └─ 内置应用 shipdeck-system            ← seed 到系统空间，承载"平台自身组件"
       ├─ 服务 apisix-etcd  → 单元：etcd（Kind=Deployment，带 PVC 清单 + 配置）
       └─ 服务 apisix       → 单元：apisix（Kind=Deployment，带 ConfigMap/Secret + 插件配置）
```

- **复用**：单元 CRUD、ServiceDeploy、滚动/重建、回滚、审计、健康观测 —— 全部现成
- **不加**：不放宽 `app_id/service_id` 校验（为了组件把业务模型改松，风险远大于收益）
- **组件定义只做两件事**：①「参数 → 单元清单/配置」的模板化 ② 安装编排（顺序 + 健康门禁 + 失败回滚）
- **镜像**：组件的固定镜像写进单元的 `WorkloadSpec.ArtifactRef/ArtifactTag`
  （`CreateServiceDeploy` 会回落到单元的 `ArtifactRef`，`PinnedImage` 直接拼出镜像，无需应用制品流程）

### P1 待办清单（按依赖顺序）
1. **seed 内置应用/服务 —— 已完成**
   - [seed.go](../server/mdeploy/system_component/seed.go)：纯函数 `MaterializeSystemApp` /
     `MaterializeComponentServices`（一个工作负载 = 一个服务，满足单元的 `service_id` 强制约束）
   - [impl/seed.go](../server/mdeploy/system_component/impl/seed.go)：幂等 `EnsureSystemApp` /
     `EnsureComponentServices`，沿用 `release_program` 的 seed 约定
     （`OnConflict{DoNothing}` + **冲突后回查库中那一行**，避免并发 Ensure 撞唯一键）
   - 系统对象统一打标 `shipdeck.io/system-component`（UI 过滤 / 清理保护 / 统计口径靠它区分）
   - 走**直接落库**而非服务层：`CreateApplicationSpec` 强制要求 `repo_url`，系统组件没有代码仓库
2. **组件目录（数据）—— 已完成**
   - [component.go](../server/mdeploy/system_component/component.go)：参数表 + 步骤 + 参数渲染 + 校验
     （必填校验、`${}` 未声明占位符**直接报错**、按 Order 排序、结果确定性）
   - 分步清单 [10-etcd.yaml](../server/mdeploy/system_component/catalog/apisix/10-etcd.yaml)（Deployment+Service+**PVC**）
     与 [20-apisix.yaml](../server/mdeploy/system_component/catalog/apisix/20-apisix.yaml)（Deployment+Service），
     `go:embed` 内嵌，`kubectl apply --dry-run=client` 通过
   - **apisix 清单里刻意没有 ConfigMap / volumes** —— config.yaml 与两个插件 lua 由「应用配置」下发，
     平台在起负载前落 ConfigMap 并注入挂载（见 §5）
   - [manifest_split.go](../server/pkg/kube/manifest_split.go)：多文档拆成「kind → 单文档」
     （单元清单按 kind 唯一，同 kind 两份直接报错，避免静默少下发资源）
3. **安装编排 —— 已完成**
   - **单元物化**：[impl/unit.go](../server/mdeploy/system_component/impl/unit.go)
     `EnsureComponentUnits` —— 幂等（存在则更新期望态，不存在则创建），按 Order 返回；
     单元清单写入 `KindSpec["manifests"]`，镜像写 `WorkloadSpec.ArtifactRef`
   - **关键正确性点**：[workload.go](../server/mdeploy/system_component/workload.go) `WorkloadNames` 从清单反推
     工作负载名/容器名写入 `KindSpec["deployment_name"]`/`container_name`。
     因为执行器打补丁时会把 Pod 标签改写成 `app.kubernetes.io/name=<deployment_name>`，
     而清单里 Service selector 用的正是该标签 —— 名字不一致就会「部署成功但访问不通」。
     已有测试断言目录里每份 Service selector 都与工作负载名一致。
   - **Unit 的 Exposure 保持关闭**：Service 由组件清单自己声明，避免两处各渲染一份 Service 互相覆盖
   - **触发 + 健康门禁**：[impl/install.go](../server/mdeploy/system_component/impl/install.go)
     `InstallComponent` —— 逐步骤 `CreateServiceDeploy` 后，用 `k8sops.ResolveClient` 直接
     轮询集群里 Deployment 的**真实就绪状态**（`GetDeploymentRolloutStatus`）。
     不把「部署记录成功」当「装好了」：声明清单的单元在「清单已应用」时就返回成功，
     那一刻 Pod 可能还在拉镜像 —— 那样会得到一个"很成功但访问不通"的网关。
   - **失败即停、不自动回滚**：对 etcd 这类有状态组件，「删掉重来」比「停在中途」更糟；
     修好原因后重跑即可从断点继续（物化与部署都幂等）
4. 接 P2：装完推导地址并登记 facility（含 admin key secret）

> 第 3 步之后就能拿到**端到端证据**（真的把网关装出来），再决定要不要给组件加 UI 向导。

## 9. P2 进行中：设施自动登记

### 已完成
1. **地址推导**（纯函数，D1 的直接后果）——[address.go](../server/mdeploy/system_component/address.go)
   `AddressSpec{Mode, Namespace, ServiceName, Host, 各端口, TLS}` → `AdminURL/DataplaneURL/MetricsURL/HostPort`。
   - `cluster_ip`（平台同集群）→ `http://apisix.<ns>.svc:9180`
   - `node_port` / `port_forward` / `load_balancer`（平台在集群外）→ `http://<host>:<port>`，**缺 host 直接报错**
   - **刻意不读 `unit.Exposure`**：组件把 Service 交给了清单声明，端口不在 exposure 模型里；
     再去 exposure "顺手猜一个"就会出现两处各算一遍、结果不一致
2. **安装记录**（顺带解决 P1-E1）——[install_record.go](../server/mdeploy/system_component/install_record.go)
   + [impl/record.go](../server/mdeploy/system_component/impl/record.go)
   记录：组件 id/名（快照）、平台空间、目标环境、**集群内命名空间**、**参数快照**、单元 Id 列表、
   登记出的设施 Id、状态、操作人、结果信息。表 `system_component_installs` 已接入 `AutoMigrate`。
   - **先校验入参、物化成功、最后才落记录** —— 参数不对不该在"已安装组件"里留下垃圾历史
   - 失败也落终态并保留已完成单元 Id，便于判断停在第几步

### 待做（接口已核实，不需要猜）
3. **设施登记** `RegisterGatewayFacility`：
   - 从安装记录的**参数快照**推导地址（唯一真相，见 1）
   - **先探活、再登记**：复用 `gateway.HTTPHealthcheck` 探 Admin API，探不通就不登记 ——
     否则网关页会出现一个 active 但连不上的设施，比没有更糟
   - 创建走 `gateway.CreateGateway`；**接管语义**靠 facility 标签
   `shipdeck.io/managed-by-install=<installId>`：已存在且标签缺失/不匹配 → 视为人工接管，**跳过不覆盖**
   - **需要的唯一改动**：`CreateGatewayRequest` 目前没有 `Labels` 字段（`CreateFacilitySpec` 有），
     需补一个 `Labels` 并映射进 `ToFacility()`（纯增量，空值不影响既有行为）
4. 装完把 `FacilityId` 回写安装记录（`LinkInstallFacility` 已就绪）

### 中途发现并补上的关键缺口：应用配置物化

写 P2 时发现：`EnsureComponentUnits` **只建单元、不建应用配置**，
而 apisix 清单**刻意不含 ConfigMap/volumes** —— 也就是说装出来的网关
**没有 config.yaml、没有插件源码，根本起不来**。这是 P1（配置下发）与 P1（组件安装）
之间漏掉的一环，属于"堆到后面会很难查"的那类问题，因此当场补掉：

1. **插件源码内嵌**：新增 [pkg/apisix/plugins/embed.go](../server/pkg/apisix/plugins/embed.go)
   把 `shipdeck-admit.lua` / `shipdeck-dye.lua` 用 `go:embed` 打进平台。
   不复制进 catalog —— 复制就会漂移，而"网关跑旧插件"正是要避免的历史问题。
2. **配置模板复用现网**：[catalog/apisix/config.yaml.tmpl](../server/mdeploy/system_component/catalog/apisix/config.yaml.tmpl)
   直接基于**已在运行**的 `server/pkg/apisix/testdata/config.yaml`，只把随参数变化的部分
   抽成占位符（端口 / admin key / etcd 地址）；插件清单里本来就有 shipdeck-admit/dye。
3. **`admin_key` 是必填参数且无默认值**：APISIX 默认 key 人人皆知，给默认值等于没有认证。
4. **补上密文标记链路**（评审里记为"预留字段"，现在是硬需求）：
   `FileEntry.Secret` → `FileBlob.Secret` → 执行器 `ConfigMountFile.Secret` →
   敏感文件走 **Secret 而不是 ConfigMap**。不补的话 admin_key 会以明文落在 ConfigMap 里。
5. **配置物化**：[impl/config.go](../server/mdeploy/system_component/impl/config.go)
   安装时创建配置块（多文件条目）并挂到单元上，**在触发部署之前**完成。
   内容一致则幂等；**不一致则更新** —— 否则平台升级后网关会一直跑旧插件/旧配置。

### 设施登记实现（P2 收口）

[impl/register.go](../server/mdeploy/system_component/impl/register.go) `RegisterGatewayFacility`

**顺序：先探活、再登记。** 复用 `gateway.HTTPHealthcheck` 探 Admin API，探不通就不登记并给出原因 ——
登记成功必须等于组件可用；一个 active 但连不上的设施比没有设施更糟（会被当成可用入口）。

**地址来源分两类，都不靠猜**（[address.go](../server/mdeploy/system_component/address.go) `BuildAddressSpec` 纯函数）：

| 模式 | 地址来源 |
|---|---|
| `cluster_ip` | Service DNS，不需要集群信息 |
| `port_forward` | 安装参数里的宿主机本地端口（默认 19180/19080/19091） |
| `node_port` | **从集群读 k8s 实际分配的 nodePort**；没分配就报错 |
| `load_balancer` | **读 `status.loadBalancer.ingress` 回填地址**；没回填就报错或要求显式 host |

**接管语义（D2）**：设施标签 `shipdeck.io/managed-component=<组件 id>` 在且匹配 → 平台管理，可更新地址；
否则视为人工登记/已接管 → **只报告不覆盖**（`Managed=false` + 说明）。标签由本次新加的
`CreateGatewayRequest.Labels` 写入设施。

**登记失败不影响安装结论**：组件确实装好了，`InstallResult` 里如实带回
`Registered=false` + `RegisterMessage`；成功的登记会 `LinkInstallFacility` 回写到安装记录。

### 仍未做（诚实清单）
1. **端到端实装还没跑过** —— 前面全是单测/编译/dry-run。需要一个目标环境 + 一次真实安装来验证全链路。
2. **没有 API/UI**：`InstallComponent` 目前只能在进程内调用，"点一下安装系统组件"的入口未做。
3. 组件版本耦合（P3）：插件虽已随平台版本下发，但缺"平台版本 ↔ 插件版本"的一致性校验。
