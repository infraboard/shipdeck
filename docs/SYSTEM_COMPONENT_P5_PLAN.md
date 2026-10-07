# P5 计划：把公共设施都做成系统组件（含集群外部署）

> 起因：P4 只落地了 2 个组件（网关 / 对象存储），而平台自身的依赖
> （Vault / MySQL / Redis / NATS / Registry）大多还不是系统组件。
> 同时组件抽象目前**只支持 k8s**，而平台的第一目标是"自身在集群外"（决策 D1）。

## 一、现状盘点（有据可查）

设施类型枚举（`server/cmdb/facility/enum.go`）：`secret_store` / `kubernetes` / `gateway` /
`service_registry` / `object_storage` / `database`（另有 `dns` 在实际使用但未在枚举里）。

| 平台依赖 | 容器里的现状 | 设施类型 | 是否已是系统组件 |
|---|---|---|---|
| APISIX | `mdeploy-apisix*` | gateway | ✅ P2 |
| MinIO | `dev-minio-1` | object_storage | ✅ P4 |
| MySQL | `mysql` | database | ✅ P4（本轮） |
| Vault | `devops-vault`（dev 模式） | secret_store | ❌ **缺** |
| Redis | `redis` | `cache` ✅ 枚举已有 | ✅ P5-1（本轮） |
| NATS | `devops-nats` | `mq` ✅ 枚举已有 | ✅ P5-2（本轮） |
| 镜像仓库 | `local-registry` | ❌ **无专属 kind**（可先用 `other`，或补 `image_registry`） | ⏳ 待做 |

**更正**：本文档初版写"cache/mq 没有对应 kind"是**错的** —— 枚举里已有
`cache` / `mq` / `other`（只有"镜像仓库"没有专属类型）。

**P5-1 之后的成本变化**：由于通用设施驱动改为**由组件声明驱动**
（`facility_kind` / `credential_param` / `probe_kind` / `probe_path`），
新增这类"简单设施"组件**不再需要写登记代码** —— 只需**清单 + 目录项**。
NATS 因此是低成本项。

## 二、还缺两个抽象（比"多写几个清单"更关键）

### 缺口 1：**安装后初始化步骤**（post-install init）—— 领域层已完成（P5-3-1）

落地的纯逻辑（`server/mdeploy/system_component/init.go`，17 条用例 + 两条反例验证）：

```go
type InitSpec struct {          // 部署就绪后要执行的初始化动作
    Kind         string         // exec（Pod 内执行）/ http（调接口）
    Command      []string       // exec 模式
    CheckCommand []string       // 幂等判定：输出含 DoneMarker ⇒ 已初始化
    DoneMarker   string
    Path/Method/Body  string    // http 模式
    CheckPath    string         // 幂等判定：2xx ⇒ 已初始化
    Persist      []InitPersist  // 产物 → 平台密钥
}
func ShouldRunInit(spec, obs) (bool, reason)         // 幂等判定（纯函数）
func ParseInitSecrets(raw, persists) (map[string]string, error)  // 产物提取（纯函数）
func ValidateInitSpecs([]InitSpec) error
```

两条**安全语义**（都由反例验证守住了）：
1. **已初始化必须跳过** —— Vault 重复 init 会作废原 unseal key；
   没声明判定方式时**按未初始化执行并如实说明**（不假装幂等）。
2. **产物提取失败必须报错** —— 初始化产出了密钥却没留痕 = 组件被锁死；
   宁可这一步失败（保留原始输出），也不能"静默少存一条"。

**待做（P5-3-2）**：执行器（`exec` 用 `kube.ExecPod` 捕获 stdout；`http` 直接调用）、
落成平台密钥、接进安装流程（健康门禁之后、设施登记之前），以及 **Vault 组件**本身。

### 原设计说明

Vault 是典型：部署起来是 **sealed** 状态 —— 官方镜像的 readiness 会一直失败，
必须 `vault operator init` + `vault operator unseal` 之后才可用。
同理还有：镜像仓库要建项目、消息队列要建账号、数据库要建业务库。

现有组件模型只有「部署 → 健康门禁 → 登记设施」，**没有"初始化动作"这一层**。
所以 Vault 不能靠堆清单解决，需要：

```
StepSpec.Init []InitSpec   // 部署就绪后执行：ExecInPod / HTTP 调用 / 一次性 Job
```
要点：
- 幂等（重复安装不能把已初始化的 Vault 再 init 一次）；
- **产物要留痕**（Vault 的 unseal key / root token 必须落成平台密钥，否则等于把密钥库锁死）；
- 失败要能重试且不产生半初始化状态。

### 缺口 2：**集群外（非 k8s）部署**

现状：`deployunit.Platform` 只有 k8s 走通；执行器是 `k8s/deployment`。
要让"组件本身支持部署在 k8s 外部"，需要：

| 层次 | 需要补什么 |
|---|---|
| 部署单元 | `Platform: vm`（或 docker）落点模型：主机/端口/凭据（SSH？）——**落点语义与 k8s 不同**（不是 namespace，是主机池） |
| 执行器 | 对应的 executor（systemd / docker compose / 二进制） |
| 设施 | 需要"虚拟主机/机器池"类设施、或复用 `kubernetes` 之外的 kind |
| 暴露与寻址 | 非 k8s 没有 Service/NodePort：地址直接来自主机 + 端口，`BuildAddressSpec` 需要一条"裸主机"分支 |
| 配置下发 | k8s 走 ConfigMap/Secret 挂载或 env；VM 上要落成**文件 + 进程重启**（与 k8s 的"改注解触发滚动"不同） |
| 端口转发 | k8s 用 SPDY；VM 上若要隧道则是 SSH 端口转发（`port_forward` 的第二种实现） |

**建议顺序**：先把"部署单元的平台维度"抽象出来（接口 + 落点模型），
再实现一个最小 VM 执行器（docker compose 形态最容易验证），最后补 VM 的配置下发。

## 三、进度

| 阶段 | 内容 | 状态 |
|---|---|---|
| P5-1 | MySQL（database）+ 通用设施驱动 + 非 HTTP 探活 | ✅ |
| P5-2 | Redis（cache）+ NATS（mq）+ **驱动数据化**（新增组件不再写驱动代码） | ✅ |
| P5-3 | **安装后初始化步骤** + Vault（secret_store） | ⏳ 下一个 |
| P5-4 | **非 k8s 部署**（平台维度抽象 → 最小 VM 执行器 → 配置下发与寻址） | ⏳ |
| P5-5 | 控制台补齐（目录/安装向导/设施按 kind 分组） | ⏳ |

已完成 5 个组件：`gateway` / `object_storage` / `database` / `cache` / `mq`。

## 四、建议的推进顺序

1. **P5-1（本轮已做）**：MySQL 组件 + 通用设施登记驱动 + **非 HTTP 探活**。
2. **P5-2**：设施类型补全（缓存/消息、镜像仓库）+ Redis / NATS / Registry 三个组件
   —— 纯增量，复用现有驱动骨架（无 init、无 sealed 状态）。
3. **P5-3**：**安装后初始化步骤**抽象 + Vault 组件（secret_store）——
   Vault 的 unseal key / root token 必须落成平台密钥并留痕。
4. **P5-4**：**非 k8s 部署**：平台维度抽象 + 最小 VM 执行器 + VM 的配置下发与寻址。
5. **P5-5**：控制台补齐（组件目录、安装向导、设施列表按 kind 分组）。

## 五、验收标准（沿用既有规矩）

- 每个组件都要**真装一遍**：Pod/进程就绪 → 设施登记 → **用登记的地址与凭证真连一次**；
- 每个新抽象都要有**纯函数 + 守卫测试**，并做**反例验证**（注入缺陷必须能让用例失败）；
- 每阶段结束写六维度评审（含"偏离设计/引入新问题/扩展空间"），并回填本文件。

---

## P5-4 ⑤ 落地方案：主机落点编排闭环（下一轮实现）

### 已就绪并**真实验证**的部件（不要重写）
| 部件 | 位置 | 验证方式 |
|---|---|---|
| 落点模型 `Placement` | `system_component/placement.go` | 12 条守卫 + 反例验证 |
| 主机形态 + 渲染器 | `system_component/host_form.go` | 生成物经 `docker compose config` 校验 |
| 部署计划 | `system_component/host_exec.go` `BuildHostDeployPlan` | — |
| 运行器 `HostRunner`（Apply/Status/Remove） | `impl/host_runner.go` | **真部署 NATS 到 k8s 之外，`/healthz=200`** |
| 主机执行 `HostExecer.Exec` | 同上 | **进容器执行 `nats-server --version` 成功** |
| 安装入口落点判定 | `impl/install.go` | 非 k8s 落点**明确拒绝**（当前策略） |

### 要做的接缝（按依赖顺序）
1. **安装记录与单元解耦**
   现状：`StartInstall(… units.Specs)` 依赖 k8s 单元物化。
   目标：记录里允许 `units = []`，改存 `Placement` + `HostDeployPlan` 摘要（项目名/端口/内容摘要），
   回滚依据从"单元快照"换成"计划快照 + `HostRunner.Remove`"。
2. **`executeInstall` 分流**
   `placement.Kind == host` → 新函数 `executeHostInstall`：
   `plan → runner.Apply → 健康等待（按主端口探活）→ RunInitSteps(host 执行方式) → 登记设施 → 记录耗时`。
   阶段名沿用现有约定（`deploy:<unit>` / `ready:<unit>` / `init_steps` / `register`），
   保证界面与耗时统计不需要为新落点分叉。
3. **初始化步骤的执行方式可替换**
   现在 `impl/init.go` 直接调 `k8sops.ResolveClient` + `FindReadyPodForDeployment` + `ExecInPod`。
   目标：抽象成 `InitExecer`（k8s 实现 = 现有代码；主机实现 = `HostExecer`），
   `RunInitSteps` 只依赖接口 —— 这样"Vault 在主机上也要 unseal"自然成立。
4. **设施登记与寻址**
   `resolveGatewayAddress/AddressSpec` 是 k8s 口径（Service/DNS/端口转发）。
   主机落点用 `HostAddress(placement, ports, primaryPort)`（主机+端口），
   `RegisterGenericFacility` 的探活改用主机地址；
   端口转发的**受管隧道不适用**（主机地址本来就直连），要显式跳过而不是留一条空隧道。
5. **回滚**
   `RollbackComponent` 对主机落点 = `runner.Remove(project)`（含卷）+ 记录回滚；
   与 k8s 的"回到上一个成功版本的单元快照"语义对齐：**回滚后同样做一次设施登记对齐**。
6. **对账**
   `ReconcileHealth` 的主机分支：`runner.Status(project)` 容器数为 0 → 重建（`Apply` 幂等）；
   初始化步骤同 k8s 一样周期性重跑（幂等）。

### 验收标准（沿用既有规矩）
- 真部署一遍：**平台 API 触发**（不是测试直调）→ 组件跑在 k8s 之外 → 设施登记 → 主端口探活 200；
- 幂等重装（第二次应是"已存在且一致"，不重建容器）；
- 主机落点的 `init_steps` 真的执行（用一个需要初始化的组件验证）；
- 回滚 = 拆除且记录可查；
- 全程**不得影响 k8s 落点的既有行为**。
