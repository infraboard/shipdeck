# 部署模版（deploy_template）

> 状态：**已落地（MVP）**  
> 包路径：`server/mdeploy/deploy_template`  
> 上级域：[mdeploy READMD.md](../READMD.md)

## 一句话

**按「环境 × 部署类型 × 形态 ×（可选技术栈）」管理的部署骨架**：优先技术栈模版，未命中再用该形态默认模版；新建可基于常见 Starter；创建单元时用系统变量 / Secret 渲染，**展示渲染结果时对 Secret 脱敏**。

---

## 0. 主键与唯一性（必读）

### 0.1 业务键

```text
环境默认（所有语言 · 所有技术栈）：
  environment_id + platform + kind + language="" + tech_stack=""
  → 同一环境同一形态至多 1 个

语言级（指定语言 · 该语言全部技术栈）：
  environment_id + platform + kind + language + tech_stack=""
  → 同一环境同一形态每一语言至多 1 个

技术栈模版：
  environment_id + platform + kind + language + tech_stack
  → 同一环境、同一形态、同一语言+技术栈至多 1 个
```

- `platform` = **部署类型**（k8s / vm / aws…），与创建页「K8s 部署 / 虚拟机部署…」对齐  
- `kind` = **部署形态**（deployment、blue_green、master_slave…），与创建页「形态」下拉对齐  
- `language` / `tech_stack` = 与 AppService 对齐；空表示「全部」；部署时按服务属性匹配

### 0.2 部署类型 × 形态（勿混淆）

| 概念 | 字段 | 是什么 | 例子 |
|------|------|--------|------|
| **部署类型** | `platform` | 跑在哪一类基础设施上 | `k8s`、`vm`、`aws` |
| **部署形态** | `kind` | 该类型下怎么组织负载 | K8s：`deployment`…；**VM：`blue_green` / `master_slave` / `instance_group`…** |
| **发布策略** | `ServiceDeploy.strategy` | **某一次**怎么发 | `rolling` / `blue_green` / `canary` |

要点：

- **蓝绿 / 主从是形态（kind），不是部署类型（platform）**。  
  部署类型是 `vm`；形态才是 `blue_green` / `master_slave`。
- `kind=blue_green`（VM 长期蓝绿双组骨架）≠ `strategy=blue_green`（某次发布的切流动作）。

| 部署类型 `platform` | 形态 `kind`（示例） | 模版正文 |
|---------------------|---------------------|----------|
| `k8s` | `deployment` / `statefulset` / `daemonset` / `job` / `cronjob` | K8s YAML |
| `vm` | `instance_group` / `single_host` / **`blue_green`** / **`master_slave`** / `docker_compose` / `container_group` | 主机拓扑 / Compose 等 |
| `aws` | `lambda` / `cfn_stack` / `asg` / `ecs_service` | 函数/栈声明 |

### 0.3 环境内目录示意

```text
环境 prod
├── k8s / deployment              ← 默认（仅 1 个）
│     ├── tech_stack=gin          ← 每技术栈仅 1 个
│     └── tech_stack=spring
├── k8s / statefulset             ← 默认（仅 1 个）
├── vm / blue_green               ← 形态=蓝绿（platform 仍是 vm）
├── vm / master_slave             ← 形态=主从
└── …
```

列表：**按部署类型分组 → 形态 → 其下默认 + 各技术栈**。

### 0.4 未命中模版时怎么办（尤其 K8s）

模版只覆盖「默认 + 按技术栈」两条正规路径。若：

- 服务无 `tech_stack` / 未配置对应技术栈模版，且也没有默认模版；或  
- 用户就是要一次性自定义清单  

→ **创建部署单元页允许用户直接编辑 YAML**（基于内置 Starter 或空白），不强制先落一条环境模版。  
环境模版用于可复用、可治理的骨架；**一次性 YAML 手写是合法逃生舱**。

---

## 1. 定位与边界

### 1.1 管什么

| 管 | 不管 |
|----|------|
| 环境内按 **platform × kind ×（可选 tech_stack）** 的可复用骨架 | 一次发布怎么走 / `strategy`（`flow/template` / `service_deploy`） |
| 技术栈命中 → 默认模版 → 内置 Starter；创建页可手写 YAML 逃生 | 环境生命周期、公共设施（CMDB） |
| 模版内引用 Secret 并参与渲染；**展示时脱敏** | 把密文当普通表单字段长期明文展示 |
| 解析结果写入 `DeployUnit.WorkloadSpec` | GitOps / Helm release 生命周期 |

### 1.2 和相邻概念的区别（易混）

```text
flow/template（Pipeline 模版）
  └─ 回答：这一次「怎么发」（Job 编排、参数、触发）

mdeploy/deploy_template（本模块）
  └─ 回答：第一次「建成什么样」（Workload 骨架、投放约定、Secret 插槽）

Helm Chart / Kustomize base（行业对标）
  └─ 本模块吸收其「可参数化、可分层覆盖」思想，但不引入完整 Helm 发行版管理
```

| 对象 | 生命周期 | 消费者 |
|------|----------|--------|
| Pipeline Template | 长期；被 ServiceDeploy / Blueprint 引用 | 执行引擎 |
| **Deploy Template** | 长期；挂在 Environment 下 | **创建 / 重置 DeployUnit** |
| DeployUnit.WorkloadSpec | 单元长期期望态（可再改） | 同步 / 部署流水线参数 |

### 1.3 行业对标（取舍）

| 实践 | 吸收 | 本平台简化 |
|------|------|------------|
| Helm values + Chart | 参数化清单、默认值、必填校验 | 不做 Chart 仓库 / release 历史；一份模版 = 一份可渲染正文 |
| Kustomize base/overlay | 环境默认 + 技术栈 overlay 的匹配链 | 用「标签匹配 + 优先级」代替目录 overlay 树 |
| Backstage Software Templates | 创建向导、占位符、脚手架 | 嵌入「新建部署单元」页，不另起门户 |
| AWS SAM / Serverless | 按形态（Lambda）固定骨架 | `platform=aws, kind=lambda` 各有默认模版 |
| OAM / Crossplane Composition | 平台抽象 + 参数暴露 | 参数用显式 `params[]`，渲染引擎先做 Go text/template + YAML |
| Secret 外置（External Secrets / CSI） | 模版内可引用 Secret 参与渲染 | **展示/回显必须脱敏**；密文不进普通列表字段 |

---

## 2. 产品入口与作用域

### 2.1 入口（强约束）

- **唯一管理入口**：环境详情 → Tab「模版管理」  
  （路由建议：`/resource/environments/:id?tab=templates`）
- 列表 / 新建 / 编辑均为**环境上下文内**操作；禁止跨环境「全局随便挂」的游离模版（避免生产/测试骨架串味）。
- 运维部署「服务部署 → 新建」**只消费**模版（Resolve），不维护模版目录。

### 2.2 作用域

| 字段 | 含义 |
|------|------|
| `environment_id` | **必填**；模版归属环境 |
| `namespace` | 固定 `system`（环境模版不跟当前工作空间；查询按 `environment_id`） |
| `platform` | **部署类型**（与创建页一致） |
| `kind` | **部署形态**（与创建页「形态」一致） |
| `tech_stack` | 空 = 默认模版；非空 = 该技术栈专用（单值，非数组） |
| `scope` | 可由 `tech_stack` 是否为空推导：`environment_default` \| `tech_stack` |

**唯一性硬约束（启用中 `enabled=true`）：**

| 范围 | 唯一键 | 条数 |
|------|--------|------|
| 默认模版 | `(environment_id, platform, kind)` 且 `tech_stack=""` | **恰好至多 1** |
| 技术栈模版 | `(environment_id, platform, kind, tech_stack)` | **每个技术栈至多 1** |

保存时冲突 → `409` / BadRequest，提示改已有模版或换技术栈。

---

## 3. 匹配算法（创建 DeployUnit 时）

输入：

```text
environment_id, platform, kind
tech_stack ← AppService.tech_stack（空则 Application.tech_stack）
可选：显式 template_id
```

**固定匹配链（必须遵守）：**

```text
1. 显式 template_id
     → 校验同环境 + platform/kind 一致 + enabled；失败则报错（不静默降级）
2. 技术栈模版
     → tech_stack 非空时：精确匹配 (env, platform, kind, tech_stack)
3. 环境默认模版
     → (env, platform, kind) 且 tech_stack 为空
4. 内置 Starter（该 platform+kind 的 default starter）
     → 只读预填；提示「环境尚未配置模版，已使用内置起步模版」
5. 仍不满足 / 用户选择自定义
     → 创建页手写 YAML（尤其 K8s）；不强制先登记环境模版
```

```text
Resolve →（可选）Render(系统变量 + Params + Secrets) → 编辑器展示（Secret 脱敏）→ 落库快照
```

---

## 4. 实体设计

### 4.1 `DeployTemplate`（主实体）

表建议：`mdeploy_deploy_templates`

| 字段 | 类型 | 说明 |
|------|------|------|
| `id` | string | PK |
| `environment_id` | string | 必填，索引 |
| `namespace` | string | 索引 |
| `name` | string | 环境内可读名，如 `k8s-deployment-default` |
| `display_name` | string | 展示名 |
| `description` | string | |
| `platform` | enum | **部署类型** `k8s` / `vm` / `aws`（必填） |
| `kind` | enum | **部署形态**，如 `deployment`、`blue_green`、`master_slave`（必填；随 platform 解释） |
| `tech_stack` | string | 空=默认模版；非空=该技术栈唯一模版（如 `gin`） |
| `scope` | enum | 可由 tech_stack 推导，便于列表筛选 |
| `labels` | map | 自由标签；约定键见下 |
| `enabled` | bool | 禁用后不参与 Resolve |
| `version` | int | 乐观版本；每次保存 +1 |
| `content_format` | enum | `yaml_gotmpl`（MVP）\| `json_gotmpl` \| `raw_yaml` |
| `content` | text | 模版正文（Deployment YAML 等） |
| `params` | []ParamDecl | 可渲染参数声明 |
| `secret_slots` | []SecretSlot | Secret 插槽 |
| `defaults` | TemplateDefaults | 创建单元时的非正文默认值 |
| `pipeline_hint` | string | 可选：建议的 Pipeline Template Id（只提示，不强制） |
| `create_by` / `update_by` / 时间戳 | | 审计 |

**约定 labels（建议 catalog 化，前端禁止另造一份 OPTIONS）：**

| key | 示例 | 用途 |
|-----|------|------|
| `tech_stack` | `gin` / `spring` / `django` | 与 AppService.tech_stack 对齐 |
| `tier` | `default` / `preferred` | UI 角标 |
| `runtime` | `java17` / `go1.22` | 细匹配（可选） |
| `owner_team` | `platform` | 治理 |

### 4.2 `ParamDecl`（参数声明）

对齐 Pipeline 模版参数体验，降低学习成本：

```text
name          参数名（渲染用 .Params.xxx）
label         表单标签
type          string | int | bool | enum
required      bool
default       any
enum_values   []string
description   说明
```

创建页：先 Resolve 模版 → 展示参数表 → Render → YAML 编辑器（已有 CodeMirror）可再改。

### 4.3 `SecretSlot`（凭证：仅用于部署模版渲染）

Secret **只在部署模版体系内使用**（编写正文、Render 注入），不替代 `deploy_config` 业务配置注入。

```text
key              插槽键，如 registry_pull / db_password
secret_kind      与 flow/secret 用途对齐
required         bool
bind_from        facility_credential | env_secret | manual
description      说明
default_ref      可选默认 Secret Id
```

**渲染：**

- 绑定后模版可用 `{{ .Secrets.xxx.Id }}` / `Name` / **`Value`**（Value 仅在 Render 内存中展开）
- `bind_from=facility_credential`：从投放设施解析 credential Secret
- `bind_from=env_secret` / `manual`：环境或用户点选

**展示 / 回显（硬约束）：**

| 场景 | 行为 |
|------|------|
| 模版编辑看 content 源码 | 只显示变量写法，不展开密文 |
| Render 预览 / 创建页 YAML | 对已替换 Secret **脱敏**（`****` 等） |
| API preview | 默认 `redacted=true`；明文需高权限+审计（MVP 可不提供） |
| 落库 | `secret_refs` 溯源 + 对外展示用脱敏稿；禁止列表/日志明文 |

禁止：环境模版列表、操作日志、普通 Describe 明文回显 SecretValue。

### 4.4 `TemplateDefaults`（创建时非正文默认）

```text
k8s_namespace     默认 Namespace（可被表单覆盖）
placement         facility | pool（与创建页二选一一致）
facility_pool     如 default
replicas          整数
exposure          可选：type / port / target_port
artifact_ref/tag  占位默认
```

与正文的关系：正文用占位符；Defaults 填表单初值；用户改表单后可「按当前参数重新渲染」或保留手改 YAML。

### 4.5 变量体系（服务部署专用）

模版面向 **服务部署创建 / 重置 DeployUnit**：正文通过变量引用「当前这次部署」的上下文，而不是写死服务名、环境名。

#### 4.5.1 三类变量

| 类别 | 来源 | 模版写法 | 说明 |
|------|------|----------|------|
| **系统变量** | 应用/服务/环境/单元/投放 | `{{ .Service.Name }}`、`{{ .Env.Name }}` | catalog 下发 |
| **Params** | 模版声明 + 用户填 | `{{ .Params.replicas }}` | 业务旋钮 |
| **Secrets** | 插槽绑定 | `{{ .Secrets.xxx.Value }}` 等 | **仅模版渲染用**；UI 展示脱敏 |

原则：

- 服务名、环境信息等 → 系统变量  
- 形态差异旋钮 → Params  
- 凭证 → Secret 插槽；渲染可用 Value，**展示必须脱敏**

#### 4.5.2 渲染上下文（RenderContext）

```text
.App            应用
.Service        服务（部署主体）
.Env            环境
.Unit           拟创建的部署单元草稿
.Target         投放目标（用户已选或 Defaults）
.Facility       已解析的公共设施（可选）
.Workload       制品 / 副本等表单期望态
.Exposure       访问暴露草稿
.Params         用户参数 map
.Secrets        插槽绑定 map[key]→{Id, Name, Kind, Value}  // Value 仅渲染期；对外 DTO 去掉或打码
.Builtin        平台常量
```

引擎：Go `text/template`（可加少量 helper：`lower` / `sanitizeK8s` / `default`）。  
渲染后做 YAML/JSON 语法校验。

#### 4.5.3 系统变量字典（MVP，catalog 同源）

**服务（`.Service`）— 部署主体**

| 变量 | 含义 | 典型用途 |
|------|------|----------|
| `{{ .Service.Id }}` | 服务 Id | 标注、溯源 label |
| `{{ .Service.Name }}` | 服务名（代码名） | Deployment `metadata.name`、label `app` |
| `{{ .Service.DisplayName }}` | 展示名 | annotation |
| `{{ .Service.TechStack }}` | 技术栈 | 选模版 / 注释 |
| `{{ .Service.Labels.xxx }}` | 服务标签 | 可选扩展 |

**应用（`.App`）**

| 变量 | 含义 |
|------|------|
| `{{ .App.Id }}` / `{{ .App.Name }}` / `{{ .App.DisplayName }}` | 应用身份 |

**环境（`.Env`）— 环境相关信息**

| 变量 | 含义 | 典型用途 |
|------|------|----------|
| `{{ .Env.Id }}` | 环境 Id | |
| `{{ .Env.Name }}` | 环境代码名 | label `env`、资源名前缀 |
| `{{ .Env.DisplayName }}` | 展示名 | |
| `{{ .Env.Type }}` | `dev` / `test` / `prod` … | 副本策略分支（`if`） |
| `{{ .Env.Purpose }}` | 用途 | |
| `{{ .Env.Region }}` | 地域 | |
| `{{ .Env.Provider }}` | 云/IDC | |
| `{{ .Env.Namespace }}` | 所属业务空间 | |
| `{{ .Env.Labels.xxx }}` | 环境标签 | |

**部署单元草稿（`.Unit`）**

| 变量 | 含义 |
|------|------|
| `{{ .Unit.Name }}` | 拟创建单元名（常默认=服务名，可改） |
| `{{ .Unit.Platform }}` / `{{ .Unit.Kind }}` | 平台与形态 |
| `{{ .Unit.Description }}` | 描述 |

**投放（`.Target` / `.Facility`）**

| 变量 | 含义 |
|------|------|
| `{{ .Target.K8sNamespace }}` | 集群 Namespace |
| `{{ .Target.FacilityPool }}` | 同构池 |
| `{{ .Target.FacilityRef }}` | 钉死设施 Id（可空） |
| `{{ .Facility.Name }}` / `{{ .Facility.Pool }}` | 已解析设施（脱敏，无 kubeconfig） |

**制品与暴露（`.Workload` / `.Exposure`）**

| 变量 | 含义 |
|------|------|
| `{{ .Workload.ArtifactRef }}` / `{{ .Workload.ArtifactTag }}` | 镜像坐标 |
| `{{ .Workload.Image }}` | 合成 `ref:tag`（helper） |
| `{{ .Workload.Replicas }}` | 期望副本 |
| `{{ .Exposure.Type }}` / `Port` / `TargetPort` | 暴露草稿 |

**平台常量（`.Builtin`）**

| 变量 | 含义 |
|------|------|
| `{{ .Builtin.ClusterDomain }}` | 如 `cluster.local` |
| `{{ .Builtin.PlatformName }}` | 产品名等 |

> catalog：`GET /deploy-template/catalog` → `variables[]`（分组、路径、说明、示例），编辑器侧「插入变量」与文档共用，**禁止前端另维护一份变量表**。

#### 4.5.4 模版正文示例（K8s Deployment）

```yaml
apiVersion: apps/v1
kind: Deployment
metadata:
  name: {{ .Service.Name | sanitizeK8s }}
  namespace: {{ .Target.K8sNamespace | default "default" }}
  labels:
    app: {{ .Service.Name | sanitizeK8s }}
    env: {{ .Env.Name }}
    env-type: {{ .Env.Type }}
    tech-stack: {{ .Service.TechStack }}
  annotations:
    mdeploy.io/app: {{ .App.Name }}
    mdeploy.io/service-id: {{ .Service.Id }}
    mdeploy.io/environment: {{ .Env.Name }}
spec:
  replicas: {{ .Params.replicas | default .Workload.Replicas | default 1 }}
  selector:
    matchLabels:
      app: {{ .Service.Name | sanitizeK8s }}
  template:
    metadata:
      labels:
        app: {{ .Service.Name | sanitizeK8s }}
        env: {{ .Env.Name }}
    spec:
      containers:
        - name: {{ .Service.Name | sanitizeK8s }}
          image: {{ .Workload.Image }}
          ports:
            - name: http
              containerPort: {{ .Exposure.TargetPort | default 8080 }}
          env:
            - name: APP_ENV
              value: {{ .Env.Name }}
            - name: APP_NAME
              value: {{ .Service.Name }}
```

Lambda / VM 模版同样只引用上述上下文（例如函数名用 `.Service.Name`，环境配置键用 `.Env.Name`）。

#### 4.5.5 渲染时机

```text
选环境 + 选服务
  → 系统变量已可填充（.Env / .Service / .App）
选投放 / 填制品 / 填 Params
  → 补全 .Target / .Workload / .Params
Render
  → 得到可编辑 YAML（此后手改可脱离变量；「按变量重新渲染」需确认）
```

创建 DeployUnit 时把**渲染结果**落库；运行期 Pipeline **不再**二次解析模版正文（避免环境变更静默改线上期望态）。若需对齐最新模版，走显式「按模版重置」。

---

## 5. API 草图

前缀建议：`/api/devops-server/v1/deploy-template`  
（或挂在 environment 子资源：`/environment/{id}/deploy-templates`）

| 方法 | 路径 | 说明 |
|------|------|------|
| GET | `/deploy-template` | 列表：强制或强推 `environment_id`；可滤 platform/kind/scope/label |
| GET | `/deploy-template/{id}` | 详情（含 content） |
| POST | `/deploy-template` | 创建（校验环境默认唯一等） |
| PUT | `/deploy-template/{id}` | 更新（version 乐观锁） |
| DELETE | `/deploy-template/{id}` | 删除 / 软删 |
| POST | `/deploy-template/resolve` | 入参 env+platform+kind+tech_stack[+template_id] → 模版元数据 |
| POST | `/deploy-template/{id}/render` | 入参：service_id、environment_id、unit 草稿、params、secret 绑定 → 渲染正文 |
| POST | `/deploy-template/preview-vars` | 入参同上（可不带 template_id）→ 返回将注入的系统变量快照（编辑器「变量预览」） |
| GET | `/deploy-template/catalog` | scope、content_format、**variables[]**、约定 label keys（**后端 catalog**） |

`render` 请求体核心字段：

```json
{
  "environment_id": "...",
  "service_id": "...",
  "app_id": "...",
  "unit": { "name": "api", "platform": "k8s", "kind": "deployment" },
  "target": { "k8s_namespace": "prod", "facility_pool": "default" },
  "workload": { "artifact_ref": "repo/api", "artifact_tag": "v1.2.0", "replicas": 2 },
  "exposure": { "target_port": 8080 },
  "params": { "replicas": 3 },
  "secret_bindings": { "registry_pull": "secret-id" }
}
```

鉴权：与环境写权限对齐；生产环境改默认模版建议走变更审计（操作日志）。

---

## 6. 与创建 DeployUnit 的衔接

```text
新建 K8s 部署页
  1. 选环境 / 应用 / 服务  → 系统变量就绪（可 preview-vars）
  2. Resolve(env, k8s, deployment, tech_stack)
  3. 展示模版名 + Params 表 + Secret 插槽；正文中的 {{ .Service.* }} / {{ .Env.* }} 由 Render 替换
  4. Render → 填入 YamlCodeEditor（可改）
  5. 投放方式（设施 XOR 池）+ 其它字段
  6. CreateDeployUnit：
       WorkloadSpec.kind_spec.manifest_yaml = 渲染/手改结果
       kind_spec.template_id / template_version = 溯源
       kind_spec.secret_refs = 插槽绑定结果
```

**溯源字段（建议写入 kind_spec，避免改表）：**

```json
{
  "manifest_yaml": "...",
  "template_id": "uuid",
  "template_version": 3,
  "template_name": "k8s-deployment-gin",
  "secret_refs": { "registry_pull": "secret-id" }
}
```

编辑单元时：默认可改 YAML；提供「按最新模版重置」需二次确认（防覆盖人工定制）。

---

## 7. 常见起步模版（Starter）：少写、多改

用户**新建模版时不应从空白开始**。平台为每种 `(platform, kind)` 内置若干**常见起步模版（Starter）**：只读、随版本发布；用户选择其一 → 正文复制到环境模版 → 按需改几处即可启用。

### 7.1 产品流程

```text
环境详情 → 模版管理 → 新建
  1. 选部署类型 platform、形态 kind
  2. 展示该形态下的「常见模版」卡片（来自 catalog/starters）
  3. 点选一张（或「空白」）→ 预填 name / content / 推荐 params / secret_slots
  4. 用户微调变量与正文 → 保存为环境 DeployTemplate
```

- Starter **不是**环境数据，不可在环境里「删掉内置」；只能「基于它创建」。
- 创建页 Resolve 仍只看**环境已保存**的模版；无环境模版时才降级到该形态的 **default starter**（见下）。

### 7.2 与「环境模版」的关系

| | Starter（内置常见模版） | DeployTemplate（环境模版） |
|--|------------------------|---------------------------|
| 归属 | 平台代码 / embed | 某 `environment_id` |
| 可改 | 否（改要发版） | 是 |
| 用途 | 创建向导预填；无环境模版时兜底 | Resolve / 正式渲染 |
| 数量 | 每形态 **多份**（basic / with_probes / …） | 每形态默认至多 1 + 技术栈若干 |

### 7.3 每形态建议提供的常见模版（MVP 清单）

**K8s**

| kind | starter_id | 说明 |
|------|------------|------|
| `deployment` | `basic` | 最小 Deployment + 资源限制 |
| `deployment` | `with_probes` | 含 liveness/readiness |
| `statefulset` | `basic` | 有序 Pod + volumeClaimTemplates 占位 |
| `daemonset` | `basic` | 节点级 DaemonSet |
| `job` | `basic` | 一次性 Job |
| `cronjob` | `basic` | 定时 CronJob（schedule 用 Params） |

**虚拟机**

| kind | starter_id | 说明 |
|------|------------|------|
| `instance_group` | `basic` | 对等实例组：角色 `member`、副本数 Params |
| `single_host` | `basic` | 单机投放 |
| `blue_green` | `basic` | 蓝/绿两组 + 流量指向占位 |
| `master_slave` | `basic` | 主 1 + 从 N、角色 label |
| `docker_compose` | `basic` | compose 片段骨架 |
| `container_group` | `basic` | 主机容器组约定 |

**AWS**

| kind | starter_id | 说明 |
|------|------------|------|
| `lambda` | `basic` | 函数名/运行时/handler 占位 |
| `cfn_stack` | `basic` | Stack 参数骨架 |
| `asg` / `ecs_service` | `basic` | 最小声明 |

> 后续可按技术栈加 starter（如 `deployment.gin`），仍挂在同一 kind 下，用 `labels.tech_stack` 过滤展示。

### 7.4 目录与命名

```text
builtin/starters/
  k8s/
    deployment.basic.yaml.tmpl
    deployment.with_probes.yaml.tmpl
    statefulset.basic.yaml.tmpl
    daemonset.basic.yaml.tmpl
    job.basic.yaml.tmpl
    cronjob.basic.yaml.tmpl
  vm/
    instance_group.basic.yaml.tmpl
    single_host.basic.yaml.tmpl
    blue_green.basic.yaml.tmpl
    master_slave.basic.yaml.tmpl
    docker_compose.basic.yaml.tmpl
    container_group.basic.yaml.tmpl
  aws/
    lambda.basic.json.tmpl
    cfn_stack.basic.json.tmpl
    asg.basic.json.tmpl
    ecs_service.basic.json.tmpl
```

约定：`{platform}/{kind}.{starter_id}.{ext}.tmpl`  
元数据（标题、描述、推荐为 default）放 `starters/manifest.yaml` 或 Go 注册表，经 **catalog** 下发。

每形态指定一个 `default: true` 的 starter：环境无模版时 Resolve 降级用它。

### 7.5 API / Catalog

| 接口 | 说明 |
|------|------|
| `GET /deploy-template/catalog` | 增加 `starters[]`：platform、kind、starter_id、title、description、default、content_preview |
| `GET /deploy-template/starters/{platform}/{kind}/{starter_id}` | 取完整 content（新建页选中后拉正文） |
| `POST /deploy-template` | 可选 `from_starter: { platform, kind, starter_id }`，服务端拷贝正文再存环境模版 |

### 7.6 UI 要点

- 选定 platform+kind 后，主区域先出 **常见模版卡片**（标题 + 一句说明 +「使用此模版」），「从空白创建」放次要入口
- 选中后进入编辑器，顶部 Tag：`来自 starter: deployment.with_probes`（保存后可去掉）
- 编辑器旁保留「换一个常见模版」→ 确认后覆盖正文（防误触）

---

## 8. UI 规约（环境详情）

- Tab「模版管理」：按 **部署类型分组 → 形态列表**（与创建页 catalog 一致）
- 新建模版：必选 platform + kind → **先选常见起步模版** → 再微调正文
- 新建/编辑：**独立表单页**（禁止大 Modal）
- 正文编辑：`YamlCodeEditor` + catalog「插入变量」；保存前 Render dry-run
- 按钮直角、足迹返回；platform/kind/variables/**starters** 均走后端 catalog

---

## 9. 非目标 / 明确不做（MVP）

- Helm Chart 仓库、`helm install/upgrade` 生命周期
- 跨环境模版市场（可后续克隆）
- 把 Secret 当普通字段在列表/日志中**明文展示**
- 替代 Pipeline 模版（`flow/template`）或 Blueprint
- 部署执行期再次解析模版正文（创建时渲染快照制）
- GitOps 双向同步

---

## 10. 实施阶段建议

| 阶段 | 内容 |
|------|------|
| **P0** | CRUD + 唯一性（默认 / 按技术栈）；starters（每形态 ≥1 default）；新建选 Starter |
| **P1** | 匹配链；系统变量 Render；创建页手写 YAML 逃生；catalog |
| **P2** | Secret 插槽 + **展示脱敏**；preview-vars；审计 |
| **P3** | 更多 starter、版本历史 |

---

## 11. 验收口径（已对齐产品口径）

1. **主键 / 唯一性**  
   - 默认：`(环境, platform, kind)` 至多 1 个  
   - 技术栈：`(环境, platform, kind, tech_stack)` 每个技术栈至多 1 个  
   - 未命中时允许创建页**自写 YAML**（尤其 K8s）

2. **类型 vs 形态**  
   - `platform` = 部署类型（`k8s` / `vm` / `aws`）  
   - `blue_green` / `master_slave` = **形态 kind**（不是部署类型）  
   - 与 `ServiceDeploy.strategy=blue_green` 区分清楚  

3. **匹配链**（固定）：显式 `template_id` → **技术栈** → **环境默认** → **内置 default starter** →（可选）手写 YAML  

4. **Starter**：每一 `(platform, kind)` 至少 1 个 `default: true`  

5. **变量与 Secret**  
   - 正文用系统变量渲染  
   - Secret **仅在部署模版内**引用并参与渲染  
   - **展示 / 回显必须脱敏**  
   - 与 `flow/template`（怎么发）边界清晰  

---

## 12. 包内文件规划（落地时）

```text
deploy_template/
  README.md
  enum.go / model.go / interface.go / impl/ / api/
  render/            text/template + helpers + redact
  vars/              系统变量注册表
  builtin/starters/  常见起步模版（按 platform/kind 多变体）
  builtin/manifest.go  starter 元数据（title/default）
```
