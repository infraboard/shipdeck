# mcenter 权限系统重构设计

> 产品契约与实施说明。现状入口见各子模块 README（`role/`、`policy/`、`token/`、`namespace/`、`endpoint/`）。  
> AI 工具 / 页内助手身份边界见 [AI_INTEGRATION_DESIGN.md](../../docs/AI_INTEGRATION_DESIGN.md)。外部 Agent **仅**空间 SA + API Key（默认 `ai_reader`，可授权扩写）。**不做个人 PAT→Agent**。见 [AI_AGENT_AUTHZ_DESIGN.md](../ai/AI_AGENT_AUTHZ_DESIGN.md)。

## 1. 目标与原则

把鉴权从「路由硬编码角色名」升级为 **前后端共用的能力点（Permission）**，仍以 **Policy（空间内授权）** 为绑定核心，并补齐：按钮权限、申请审批、临时/永久授权、API 注册表、Service Account + 带 scope 的 API Key。

| 原则 | 说明 |
|------|------|
| Policy 为核心 | 谁在哪个空间拿到哪个角色、多久有效 |
| Permission 为原子单位 | 路由、按钮、API Key scope 共用同一套能力码 |
| 前后端一体 | 前端 `perm` = 后端 API `required_perm` = 角色绑定 |
| 定义与绑定分离 | **角色定义**归平台；**成员授权**归空间（见 §4） |
| 机器身份独立 | API Key 一步到位 **Service Account**，不用人的自定义角色冒充 |
| **授权只在 API 层** | Platform RBAC / 能力判定 **不得**进入 `impl`；统一走 mcenter 中间件（见 §1.1） |

### 1.1 核心规则：授权判断只在 API 层

#### 为什么

内部模块互调（编排调 Job、发布调 CMDB、定时任务调 Pipeline）若在 `impl` 里再做 RBAC：

1. 后台任务 / 系统触发器没有（或不该有）用户 Token，会被误拦；  
2. 同一业务方法「HTTP 入口」与「内部调用」语义分裂，要到处传 `skipAuth` / 伪造 admin；  
3. 权限规则散落，难审计、难演进。

因此约定：

```text
HTTP 请求
  → mcenter 统一鉴权中间件（身份 + 能力/角色）
  → 各模块 api Handler（可选：资源级/归属二次校验）
  → 各模块 impl（只做业务与数据约束，不做「谁能不能」的平台授权）
  → 其它模块 Service（内部调用，默认信任调用方已在入口完成授权）
```

#### 分层职责

| 层 | 做什么 | 不做什么 |
|----|--------|----------|
| **平台中间件** `mcenter/token/middleware` | 登录态、API Key 门禁、`RequiredPerm` / `Required(role)` | 不解析业务资源内容 |
| **模块 api/** | 声明路由 Metadata；必要时做 **资源级** 校验（如流水线 `run_roles`、空间 owner）；再调 Service | 不把 RBAC 下沉到 Service |
| **模块 impl/** | 业务逻辑、租户数据隔离（如「只写本 namespace 的数据」）、审计落库 | **禁止** `UserHasAnyRole` / `ResolveEffectiveAuthz` / 读 Token 做放行拒绝 |
| **内部调用** | 直接调对端 Service；需要操作者身份时 **显式传 Actor**（email/id）仅供审计 | 不在被调方再次做平台权限判定 |

#### 与「数据隔离 / 业务准入」的边界

下列 **不是** 平台 RBAC，允许留在业务侧，但推荐尽量上移到 **api/** 或变成「入参已校验的 Actor」：

| 类型 | 例子 | 推荐落点 |
|------|------|----------|
| 租户数据范围 | Job/Secret 必须属于当前空间 | impl 可拒绝「跨空间写」作为数据完整性；入口仍须有 perm |
| 资源级 ACL | 流水线模板 `run_roles` / `audit_roles` | **api Handler**（或专用 `*_auth` 被 api 调用）；impl 只接收已授权的请求 |
| 归属/维护人 | 空间 owner、配置块维护人 | **api Handler**（如现 `requireNamespaceMemberManage`） |
| 产品审批门闸 | 环境 require_approval、Blueprint stage owner | 独立产品流，不并进 mcenter Policy |

`impl` 里若仍出现 `PermissionDeny`，应仅表示 **数据/契约不满足**（跨空间、非维护人且未在 API 预检等技术债），迁移目标是：入口已拦干净，impl 只返回业务错误。

#### 对接方式（其它模块）

1. **只依赖** `devops/server/mcenter/token/middleware` 的 Metadata 助手：  
   `Auth` / `RequiredPerm` / `Required`（过渡）/ `OpenAPI`。  
2. **不要** 在各模块自建鉴权 Filter，也 **不要** 在 `impl` import `mcenter/authz` 做放行。  
3. `mcenter/authz` 的 `ResolveEffectiveAuthz` / `UserHasAnyRole`：**仅供 api 层与中间件**；资源级 ACL（如 `pipeline.Authorize*`）须在 `**/api/**` 调用。

---

## 2. 现状与差距

```text
现状：User ──Policy──► Role(name) ──Required(role)──► API
目标：User/SA ──Policy──► Role ──perms──► Permission ◄── Endpoint / UI Action / Key scopes
```

| 已有 | 缺口 |
|------|------|
| Role scope：`global` / `namespace`；内置 Ensure | 无 Permission；自定义角色无能力矩阵 |
| Policy + `expired_at` | `(user, ns)` 一条塞多角色；无申请流；临时/永久未产品化 |
| `endpoint` 模型含 resource/action | 无 impl、启动未注册、中间件不消费 |
| PAT / API Token + `ROLE_API` 标记 | Token 继承用户全量权限；无独立机器身份、无 scopes |
| 前端几乎无按钮鉴权 | 无 `hasPerm`、无「缺权 → 申请」 |

## 3. 概念模型

```text
┌─────────────┐   绑定    ┌──────────────┐   Policy 授权    ┌─────────────────┐
│ Permission  │◄─────────│    Role      │◄────────────────│ User / Service  │
│ domain.res: │          │ global\|ns   │  ns=* \| 具体空间 │ Account         │
│ action      │          │ builtin\|    │  permanent\|temp └─────────────────┘
└──────┬──────┘          │ custom      │
       │                 └──────────────┘
       │ 覆盖
┌──────▼──────┐          ┌──────────────┐          ┌──────────────┐
│  Endpoint   │◄─启动注册─│  HTTP Route  │          │ AccessRequest│
│ (API 目录)  │          │ Metadata     │          │ 申请 → 审批   │
└─────────────┘          └──────────────┘          └──────────────┘
       │
┌──────▼──────┐
│  UI Action  │  按钮/菜单：required_perm + apply 推荐角色
└─────────────┘
```

### 3.1 Permission（能力点）

稳定字符串：`{domain}.{resource}:{action}`。

示例：

| 能力码 | 含义 | 典型 scope |
|--------|------|------------|
| `mcenter.role:manage` | 管理角色定义 | global |
| `mcenter.policy:manage` | 管理全局策略 | global |
| `mcenter.namespace:member_manage` | 管理空间成员授权 | namespace |
| `flow.pipeline:read` / `:run` / `:manage` | 流水线读/跑/管 | namespace |
| `mdeploy.release:write` | 发布写操作 | namespace |
| `cmdb.env:read` | 读环境 | global |
| `ui.settings:view` | 设置菜单可见 | global |

约定：

- `access_mode`（read / write）仅作分类与筛选；鉴权用完整能力码。
- 能力码由后端 **代码注册（catalog Ensure）**，前端禁止私自发明。
- 敏感能力标 `sensitive=true`（如用户管理、角色定义），仅允许出现在全局内置/受控角色中。
- 可选 `implies`：如 `:manage` implies `:read`（实现阶段再定，默认显式绑定）。

### 3.2 Role（角色）

| 维度 | 取值 | 说明 |
|------|------|------|
| scope | `global` / `namespace` | 创建后不可改；授权时 global→`*`，namespace→具体空间 |
| origin | `builtin` / `custom` | 内置启动 Ensure，不可删；权限矩阵代码同步 |

内置角色保留：`admin` / `user` / `guest` / `platform_ops` / **`member`** / **`ns_admin`** / `biz_dev` / `biz_ops` / `biz_test`，改为 **预置 Permission 包**，不再靠路由写死角色名。

### 3.3 Policy（授权）

一条 Policy = 一个用户（或 SA）在一个命名空间绑定 **一个** 角色。

| 字段 | 说明 |
|------|------|
| user_id | 人用户或 Service Account 的 user id |
| namespace | `*` 或空间 code |
| role_id | 单角色（替代现状 `role_ids[]` 打包） |
| enabled | 开关 |
| grant_type | `permanent` \| `temporary` |
| expired_at | 临时必填；永久为空 |
| source | `manual` \| `access_request` \| `system` |
| request_id | 来自申请单时回填 |

唯一约束建议：`(user_id, namespace, role_id)`。

有效性：`enabled && !expired`（复用现有 `IsEffective` 语义）。

### 3.4 Endpoint（API 注册表）

启动扫描 go-restful 路由，Upsert `endpoints`（做实现有的 `endpoint` 模型）：

- method / path / resource / action / access_mode / description  
- **required_perm**（能力码）  
- **open_to_api_key**（是否允许 API Key；取代伪角色 `ROLE_API`）  
- required_auth / required_namespace / required_audit  

用途：中间件鉴权、自定义角色勾选树、审计、API Key 可选 scope 列表。

### 3.5 UI Action（按钮/菜单）

与 Permission 对齐的前端动作目录：

| 字段 | 说明 |
|------|------|
| ui_code | 如 `pipeline.run` |
| required_perm | 如 `flow.pipeline:run` |
| apply_roles | 无权限时推荐申请的角色名列表 |
| scope | `global` \| `namespace` |
| module | 分组展示 |

前端：`hasPerm('flow.pipeline:run')` / `v-perm`；无权限时 disabled + 原因 +「申请权限」（对齐全局 disabled-reason 规约）。

### 3.6 AccessRequest（权限申请）

| 字段 | 说明 |
|------|------|
| applicant_id | 申请人 |
| namespace | 空间或 `*` |
| target_role_id | 申请角色（按角色申请，不散装 perm） |
| grant_type / expired_at | 永久或临时 |
| reason / status | pending / approved / rejected / cancelled |
| reviewer_id / reviewed_at / review_comment | 审批信息 |

审批人：

- 空间角色 → 空间 owner，或持有 `mcenter.namespace:member_manage`  
- 全局角色 → 全局管理员（`admin` 或等价 perm）

同意 → 自动创建 Policy（`source=access_request`）。

## 4. 产品决策（已拍板）

### 4.1 自定义角色：谁可以创建？

#### 行业常见做法

| 产品/模型 | 角色**定义** | 角色**绑定** |
|-----------|-------------|--------------|
| Kubernetes | ClusterRole 偏集群管理员；Namespace Role 可在命名空间内建，但常被策略收紧 | RoleBinding 由 ns 管理员做 |
| 云 IAM（AWS/GCP） | 自定义角色由组织/项目管理员在租户级定义 | 业务侧主要做 binding |
| GitHub Enterprise | Org 级 custom repository role 由 **组织 Owner** 定义 | 仓库/团队侧分配 |
| GitLab | 预置角色为主；自定义角色（Ultimate）偏 **实例/群组管理员** | Maintainer/Owner 分配成员角色 |
| 多数 SaaS 多租户 | **平台/租户管理员定义角色包**；项目/空间管理员只从目录里选角色赋给成员 | 避免权限碎片与提权 |

共性：**「定义权限包」与「把包授给某人」分离**。空间管理员若可随意拼装含敏感 API 的角色，易越权；若各空间各自造角色，治理成本高。

#### 本项目决策

**自定义角色仅全局管理员可创建/编辑/删除；空间管理员（及持有 member_manage 者）只负责本空间成员的角色绑定与审批。**

补充约束：

- **方案 1（已落地）**：全局角色 ↔ 全局能力；空间角色 ↔ 空间能力。禁止交叉绑定（`SetRolePermissions` 双向校验；内置包 Ensure 同源）。  
- 自定义 **global** 角色：仅可含 `scope=global` 能力（敏感能力另限）。  
- 自定义 **namespace** 角色：仅可含 `scope=namespace` 能力，禁止塞入 `mcenter.role:manage` 等平台能力。  
- 空间业务入口靠 **加入空间 + 绑定空间角色**（默认 `member`）；全局 `user`/`guest` 不携带 `flow.*` / `mdeploy.*`。  
- 空间管理员在成员/审批 UI 中可选：全部 **builtin namespace 角色** + 平台下发的 **custom namespace 角色**。  
- 不在本期做「空间内自建角色」；若未来要做，必须满足：创建者不能授予自己没有的 perm（anti-escalation），且仅 namespace 范围。

### 4.2 API Key：一步到位 Service Account

**已拍板：一步到位引入 Service Account，不再用「给人绑自定义角色」模拟机器身份。**

| 主体 | 凭证 | 权限来源 |
|------|------|----------|
| 人（User） | 会话 Token、PAT | Policy → Role → perms；PAT 可再 **缩小** scopes（⊆ 用户有效 perms） |
| 机器（Service Account） | **仅 API Key** | SA 自身的 Policy → Role → perms；Key 可再 **缩小** scopes；且只能调 `open_to_api_key=true` 的路由。**例外**：`[ai_agent] debug=true` 且空间角色 `ai_debug`（仅系统管理员可绑）可越过 OpenAPI 门禁并忽略 scopes 裁剪，仍须 `RequiredPerm`、硬禁与 `required_approval`。见 [AI_AGENT_AUTHZ_DESIGN.md](../ai/AI_AGENT_AUTHZ_DESIGN.md)。 |

要点：

- SA 是一种 `user`（如 `user_type=service`）：有 id、显示名、归属空间（建议 **必须绑定单个 namespace**，不做跨空间万能机）。  
- SA **不能**交互登录；无密码登录；只能由管理员/空间管理员创建 Key。  
- 创建 SA 时同时选角色（通常为 namespace 角色或专用机器角色）并写 Policy。  
- API Key：`scopes[]` 必填（最小权限）；校验 `scopes ⊆ SA 有效 perms`，且路由 `open_to_api_key`。  
- 废除路由上的伪角色 `ROLE_API`，改为 Metadata `OpenAPI(true)` / `open_to_api_key`。  
- **取消**「admin 的 API Token 全局旁路」；超管机器调用也必须走 SA + 显式 scopes。  
- 现有「用户 API Token」迁移：引导改为 SA，或兼容期标记 deprecated（见 §10）。

### 4.3 中间件形态：统一一套，mcenter 不另起炉灶

#### 评估结论

**全站只保留一套平台鉴权中间件：`mcenter/token/middleware`（已挂在 `gorestful.RootRouter` Filter）。**  
flow / mdeploy / cmdb / mcenter 一律通过路由 Metadata 对接，**不**再为 mcenter 单独注册第二套 Filter。

| 方案 | 优点 | 缺点 | 决策 |
|------|------|------|------|
| A. 统一中间件 + 各模块 Metadata | 规则一处、注册表一致、模块零重复 | mcenter 敏感操作需更严 Metadata / Handler | **采用** |
| B. mcenter 独立第二中间件 | 可对 mcenter 路径加额外硬编码 | 双轨 Filter 顺序难排、能力码分裂、其它模块无法复用 | **不采用** |
| C. 各模块自建 Filter | 本地灵活 | 与 §1.1 冲突，内部调用/审计失控 | **禁止** |

防越权靠什么（不必第二中间件）：

1. **更严的 `RequiredPerm`**：如 `mcenter.role:manage`、`mcenter.user:manage`（sensitive）。  
2. **api Handler 二次校验**：空间成员变更的 `requireNamespaceMemberManage`、审批人校验等 —— 仍在 **API 层**，不进 impl。  
3. **自定义角色约束**：不可绑 `*` / sensitive；namespace 角色不可绑全局敏感能力（§4.1）。  
4. **Service Account**：不可调管理类 credentials / 用户管理等（路由不 `OpenAPI` 或 scopes 不含）。

若未来 mcenter 出现「必须解析 Body 才能判定」的复杂规则，优先做成 **api 包内 Guard 函数**（如 `authzapi.RequireNamespaceOwner`），由 Handler 显式调用；仍 **不要** 注册第二条全局 Filter。

#### 模块对接模板

```go
import "devops/server/mcenter/token/middleware"

ws.Route(ws.POST("/...").To(h.CreateXxx).
    Metadata(middleware.Auth(true)).
    Metadata(middleware.RequiredPerm("flow.pipeline:manage")))
```

---

## 5. 鉴权链路

### 5.1 后端请求（仅 API 入口）

```text
Validate Token（会话 / PAT / API Key）          ← 统一中间件
  → 解析主体（User 或 SA）与当前 namespace
  → 若 API Key：拒绝非 open_to_api_key 路由；scopes 须覆盖 required_perm
     （[ai_agent] debug + Ld `ai_debug`：越过 OpenAPI 门禁、忽略 scopes；仍须 RequiredPerm / 硬禁 / 审批票）
  → 加载有效 Policy（namespace ∈ {*, currentNs}）
  → 展开 Role → Permission 集合（建议进程内缓存）
  → 路由 required_perm ∈ 有效集合？（或过渡期 required_role）
  → 通过；否则 403
  → api Handler：可选资源级 / owner 校验（§1.1）
  → 调用本模块 impl（及内部其它 Service）—— 不再做平台 RBAC
```

过渡期：路由仅有 `required_role` 时走角色名双轨；新路由只写 `RequiredPerm`。

超管：**有效超管** = `users.is_admin=true` **或** 持有内置 `admin` 角色（能力码 `*`）。  
`GET /authz/me` 的 `is_admin` 反映有效态。会话可旁路单接口 `RequiredPerm`；**API Key 永不旁路**。  
迁移期保留 `is_admin` 字段；新授权以角色/能力为准，勿再依赖「仅 is_admin、无 admin Policy」的长期双轨。


### 5.2 前端会话

`GET /api/devops-server/v1/authz/me?namespace={code}`

```json
{
  "namespace": "demo",
  "subject_type": "user",
  "roles": ["biz_dev"],
  "permissions": ["flow.pipeline:read", "flow.pipeline:run"],
  "ui_actions": { "pipeline.run": true, "settings.role": false },
  "is_admin": false
}
```

登录与 **切换空间** 后强制刷新。禁止再使用跨空间扁平化的 `/user/me` 角色列表做鉴权判断。

`GET /user/me.roles`：**固定空数组**（防误用）。完整画像用 `/authz/me/overview`，当前空间有效能力用 `/authz/me`。管理端 `GET /user/{id}` 仍返回按绑定展开的 roles（含 `scope` / `namespace`）。前端流水线 `run_roles` 只读 `/authz/me`。

`/authz/me?namespace=` 仅允许查看：当前空间、default/system、本人有绑定或负责的空间（超管除外）。

`GET /namespace` 全量目录仅对超管 / `mcenter.namespace:manage` / `cmdb.env:manage` / `mcenter.sysconfig:manage` 开放；其余调用方自动收窄为已加入空间（与 `/namespace/mine` 同源）。

`GET /namespace/{id}`、`GET /namespace/{id}/members` 需对该空间可见（已加入 / 负责人 / 全量目录权）。Service Account CRUD 在 path 空间二次校验 `service_account:manage`（负责人/超管旁路），避免仅有当前会话空间能力即可操作其他空间 SA。

### 5.2.1 个人面：跨空间角色总览（展示专用）

`GET /api/devops-server/v1/authz/me/overview`

- **用途**：个人中心 /「我的权限」展示完整角色画像；**不作**按钮鉴权或侧栏裁剪依据。  
- **构成**：`global_roles`（`namespace=*`）+ `namespaces[]`（按空间分组的空间角色）。二者合计 = 用户全部角色情况。  
- **能力预览**：页面可另调 `/authz/me?namespace=` 查看某空间的 `permissions` / `menu_tree`，结果写入页内本地状态，**不得**覆盖当前工作空间的 authz store。  
- **个人菜单**：`ProfileSystem` 全部入口（个人信息 / 我的权限 / 我的申请 / 收藏 / 访问令牌）登录即可见，不随当前空间 `ui_actions` 裁掉。  
- **布局**：`BackendLayout` 在 `ProfileSystem` 下切空间不 remount 页面；业务域仍按 `system:namespace` remount。  
- **我的申请**：列表 `mine=true` 跨空间汇总；提交时可自选目标空间（非锁定当前工作空间）。

### 5.3 资源级 ACL（补充，不替代 RBAC；落在 API 层）

流水线 `run_roles`、Blueprint owner、环境私有授权等保留，但须遵守 §1.1：

```text
中间件 hasPerm(flow.pipeline:run)
  → api Handler：AuthorizeTemplateRun / owner 校验
  → impl.Run（不再读 Token 判权）
```

人机入口（Run/Audit/Cancel/Resume/Rerun/Sync）已在 `pipeline/api` 调用 `Authorize*`；`impl` 仅保留模板 `enabled` 校验。系统触发器（cron/webhook 等）经 `RequiresRunRolesAuth` 跳过角色 ACL。

## 6. 内置角色与自定义角色

### 6.1 内置（代码 Ensure）

启动：Ensure 角色行 + **同步 `role_permissions`**（内置绑定锁定，UI 不可删改核心集；是否允许「额外附加」实现阶段再定，默认不允许）。

能力包示意（落地时以 catalog 常量为准）：

| 角色 | 方向 |
|------|------|
| admin | 平台全量 / `*` |
| user | 个人面 + 平台资产只读；无空间业务 |
| guest | 个人面最小 + 可申请 |
| platform_ops | 环境、设施、资源目录等平台运维 |
| **member** | 空间基础成员（加入默认）：本空间只读浏览 |
| **`ai_reader`** | 外部 AI/MCP/告警入站 **默认只读**子集；内置角色 + 权限包见 [AI_INTEGRATION_DESIGN §3](../../docs/AI_INTEGRATION_DESIGN.md)；开通 [AI_READER_SETUP.md](../ai/AI_READER_SETUP.md)；**授权扩写**见 [AI_AGENT_AUTHZ_DESIGN.md](../ai/AI_AGENT_AUTHZ_DESIGN.md) |
| **ns_admin** | **空间管理员**：成员/审批/服务账号治理委托（可多人）；**不能**转让 Owner、删空间 |
| biz_dev | 应用/流水线/Job 开发与调试 |
| biz_ops | 本空间发布与日常运维（兼容含成员治理；专职委托用 ns_admin） |
| biz_test | 测试相关跑批与只读运维 |

**产品分层**：负责人（`owner_user_id`，唯一归属）≠ 空间管理员（Policy 绑 `ns_admin`，可多人）≠ 业务运维（`biz_ops`，发布运行）。

### 6.2 自定义

全局管理员创建 → 从 Permission / Endpoint 树勾选 → 存 `role_permissions`。

- 不可绑 `*`。  
- namespace scope 角色不可含 sensitive 全局能力。  
- 列表/详情对空间管理员 **只读可见**（便于理解「能申请哪些包」），写接口仅全局管理员。

## 7. Service Account 与凭证

### 7.1 Service Account

| 项 | 约定 |
|----|------|
| 存储 | 复用 `users` 表 + `user_type=service`（或独立表，实现优选复用以吃到 Policy） |
| 归属 | `primary_namespace` 必填；Policy 仅允许该 ns（及必要时只读全局） |
| 可见性 | 空间「服务账号」列表；全局管理员可检索全部 |
| 生命周期 | 禁用 SA = 其所有 Key 立即失效；删除需先吊销 Key |

谁可以创建 SA：

- 空间：持有 `mcenter.service_account:manage`（可赋给空间 owner / biz_ops 等）  
- 或全局管理员

### 7.2 凭证矩阵

| 凭证 | 主体 | 过期 | 权限 |
|------|------|------|------|
| 会话 | User | 滑动窗口（现网） | 用户有效 perms |
| PAT | User | 有 TTL | 默认=用户 perms；创建时可选 scopes ⊆ 用户 perms |
| API Key | **仅 SA** | 可永不过期或可选 TTL | scopes ⊆ SA 有效 perms；仅 open_to_api_key 路由（Ld Debug 例外见 §4.2） |

管理接口仍走浏览器会话；SA 不能管理自己的 Key 以外的人机资源（可禁止 SA 调 credentials 管理 API）。

### 7.3 路由标注（目标）

```go
// 仅会话 / PAT
Metadata(middleware.Auth(true)).
Metadata(middleware.RequiredPerm("mcenter.role:manage"))

// 会话 / PAT / API Key（须 open + scope 覆盖）
Metadata(middleware.Auth(true)).
Metadata(middleware.RequiredPerm("cmdb.env:read")).
Metadata(middleware.OpenAPI(true))
```

### 7.4 项目凭证中心（身份 ≠ 数据）

产品入口收拢到 **项目详情 → 凭证**，存储边界不合并：

| 类型 | 存储 | 用途 |
|------|------|------|
| API Key | `tokens`，**仅存哈希**；创建/轮换一次回显明文 | Bearer 调 `OpenAPI` 路由；scopes ⊆ SA perms |
| Runtime Token | `tokens.kind=runtime_token`，短 TTL（≤60m），**不进**长期 Key 列表 | Pipeline / Job 临时调开放 API；**禁止**默认注入 Agent 长期环境变量 |
| Secret（delivery / ops） | `mflow_secrets` 加密 | 运行时注入；统一 SecretRef `${secret:name}`；`GetSecretForResource*` **domain 硬边界** |

- SA 可作为 Secret `owner_service_account_id`；AccessPolicy 支持 `resource_kind=service_account`。  
- **可选同步 Secret**：创建 API Key 可分别确认同步 `domain=delivery` 与/或 `domain=ops`（`kind=token` + L3 空白名单）；轮换/吊销联动。鉴权真源仍在 `tokens`。详设见 [`CREDENTIAL_SYNC_DESIGN.md`](./CREDENTIAL_SYNC_DESIGN.md)。  
- **API Key 用量**：热路径异步写 Redis，定时刷入 `token_usage_stats`；详情页展示最近调用时间/IP/路径与近 20 条摘要。详设见 [`CREDENTIAL_USAGE_DESIGN.md`](./CREDENTIAL_USAGE_DESIGN.md)。  
- 详设见 `flow/secret/DESIGN.md`「项目凭证中心」与统一 SecretRef。

## 8. 数据模型草案

```text
permissions
  code PK, domain, resource, action, access_mode, scope,
  display_name, description, sensitive, enabled

role_permissions
  role_id, perm_code
  UNIQUE(role_id, perm_code)

endpoints                 # 启动 Upsert
  uuid, service, version, method, path,
  resource, action, access_mode, action_label,
  required_perm, open_to_api_key,
  required_auth, required_namespace, required_audit, ...

ui_actions
  ui_code PK, required_perm, apply_roles JSON,
  scope, module, display_name

policies                  # 改造
  user_id, namespace, role_id, enabled,
  grant_type, expired_at, source, request_id
  UNIQUE(user_id, namespace, role_id)

access_requests
  applicant_id, namespace, target_role_id,
  grant_type, expired_at, reason, status,
  reviewer_id, reviewed_at, review_comment

users                     # 扩展
  user_type: human | service
  primary_namespace       # SA 必填

tokens / credentials      # 扩展
  kind: session | pat | api_key
  subject_user_id
  scopes JSON             # pat/api_key
  # api_key 仅允许 subject 为 service
```

## 9. API 草案（前缀 `/api/devops-server/v1`）

| 方法 | 路径 | 说明 | 权限方向 |
|------|------|------|----------|
| GET | `/authz/me` | 当前空间有效角色/perms/ui | 登录 |
| GET | `/authz/me/overview` | 跨空间角色总览（展示专用） | 登录 |
| GET | `/permission` | 能力目录 | 管理员或角色编辑页 |
| GET | `/endpoint` | 已注册 API 目录 | 管理员 |
| GET/POST/PUT/DELETE | `/role` | 角色；写仅全局管理员 | 见 §4.1 |
| GET/PUT | `/role/{id}/permissions` | 角色能力矩阵 | 写：全局管理员 |
| GET/POST/PUT/DELETE | `/policy` | 授权；空间维可下放到 member API | member_manage / admin |
| GET/POST | `/access_request` | 申请 | 登录 |
| POST | `/access_request/{id}/approve\|reject` | 审批 | 空间或全局管理员 |
| CRUD | `/namespace/{id}/service_accounts` | 空间 SA | service_account:manage |
| CRUD | `/token/credentials` | PAT（人）/ API Key（SA） | `mcenter.token_credential:manage`；创建 Key 时校验 SA 管理权 |

空间成员 API 继续作为 Policy 的空间视图（与现 `namespace/.../members` 对齐，内部改单角色行模型）。

## 10. 迁移与阶段

| 阶段 | 内容 | 风险 |
|------|------|------|
| **P0** | Permission catalog + role_permissions；Endpoint 启动注册；Policy 单角色迁移（拆分旧 `role_ids`）；文档与 Ensure | 中（数据迁移） |
| **P1** | Middleware `RequiredPerm` + 双轨；`/authz/me`；前端 store + 试点按钮（如流水线运行） | 中 |
| **P2** | 内置角色填满 perm；业务路由从 role 迁到 perm | 中 |
| **P3** | AccessRequest + 申请/审批 UI | 低 |
| **P4** | Service Account + API Key scopes；废弃用户侧 API Token / `ROLE_API`；OpenAPI Metadata | 中 |
| **P5** | 收尾：去掉路由角色名依赖；统一超管模型；文档与 README 同步 | 低 |

**P5 完成态**：业务路由无 `Required(role.*)`；`Required`/`RequiredAPI` Deprecated；超管 = `is_admin` ∨ `admin` 角色；文档已同步。

旧数据：

- Policy：一条多角色 → 拆成多行，共享原 `expired_at`/`enabled`。  
- 用户 `SOURCE_API` Token：兼容只读一段时间，控制台提示「请改用空间 Service Account」；新发 API Key 仅 SA。

## 11. 刻意不做 / 延后

- 不上 Casbin/OPA（当前 RBAC + 空间足够）。  
- 不做通用资源实例 ABAC；资源特例仍局部处理（且落在 **api 层**）。  
- 不把发布/环境「审批流」并进 AccessRequest。  
- 本期不做空间管理员自建自定义角色（见 §4.1）。  
- **不**为 mcenter 单独注册第二套鉴权 Filter（见 §4.3）。  
- **禁止** 在 `impl` 新增平台 RBAC 判定；存量逐步上移（见 §1.1）。

## 12. 前端产品要点

| 能力 | 交互 |
|------|------|
| 我的权限 | 个人中心：当前空间角色 + 能力（主入口） |
| 按钮 | `v-perm` / `PermAction`；无权限：原因 + 下一步（可申请→申请；否则→联系负责人） |
| 申请 | **个人中心「我的申请」**；预填推荐角色；申请前预览能力 |
| 审批 | **空间详情 · 项目成员**（主战场）+ 顶栏铃铛直达；审批人 = 超管 / 空间负责人 / `ns_admin`（review / member_manage） |
| 空间加人 | **项目详情 · 项目成员**（与审批同页） |
| 平台授权 | **系统设置 · 授权管理**（可下钻当前空间成员） |
| 角色 | 全局设置：内置只读矩阵 + 自定义勾选树 |
| 服务账号 | 空间下 SA；写操作用人话 `PermAction` |
| 菜单 | 绑 `ui.*`；可见性 = 能力投影（见 §12.1）；申请入口 `ui.authz:access_request` |

### 12.1 菜单 / 视图权限设计（不要单独做「菜单管理」）

#### 结论

**不做**独立的「菜单 CRUD + 给角色勾菜单」后台。  
视图权限（看见哪个顶栏 / 侧栏）是 **业务能力码的投影**，与 API 鉴权同一套真相，避免「菜单藏了但接口能调 / 菜单开了但接口 403」双轨。

行业同类：GitLab 项目角色、K8s RBAC、云控制台 —— 导航跟「你能对什么资源做什么」走，而不是再维护一份 Menu ACL。

#### 模型（三层）

```text
角色 Role ──绑定──► Permission（业务能力：flow.pipeline:read / :run …）
                         │
                         ▼ UIActionCatalog（代码目录，一期不落库）
                   ui.* 视图码（ui.flow:pipeline …）
                         │
                         ▼ /authz/me.ui_actions + **menu_tree**
                   顶栏 / 侧栏（前端直接消费 menu_tree；本地 app.js 仅回退/占位）
```

| 层 | 谁维护 | 例子 |
|----|--------|------|
| **菜单树（IA）** | 产品前端（`stores/app.js`） | 交付 → 流水线；设置 → 角色 |
| **视图码 `ui.*`** | `authz.UIActionCatalog` | `ui.flow:pipeline` |
| **业务能力** | Permission + 角色绑定 | `flow.pipeline:read` |

映射规则（固定）：

- **列表/详情可见** ← 对应域的 `:read`（如 `ui.flow:pipeline` ← `flow.pipeline:read`）
- **写操作按钮** ← `:write` / `:run` / `:manage`（`PermAction`，不是菜单）
- **设置顶栏** ← 任一 `ui.settings:*` 为真时派生 `ui.settings:view`（已落地）
- **个人中心基础项**（个人信息、改密）← 登录即可；「我的权限 / 我的申请 / 令牌」仍绑 `ui.*`

#### 角色怎么决定「看见什么」

调 **内置角色能力包**（`BuiltinRolePermissions`），而不是勾菜单：

| 角色意图 | 菜单观感 | 能力包策略 |
|----------|----------|------------|
| Guest / 只读访客 | 少：只看允许的只读域 | 仅必要 `:read` + `ui.authz:me`；**不要**默认塞全站 read |
| 空间成员（开发） | 交付相关多，设置无 | `flow.*:read` + 必要 run；无 `mcenter.*:manage` |
| 空间运维 | 运维 + 部分交付 | `mdeploy.*` / `cmdb.*` + 成员管理类 |
| 平台管理员 | 设置全开 | `mcenter.*:manage` → 自动出现设置顶栏 |

当前债：**早期 `ROLE_USER` / `ROLE_GUEST` 能力包过宽**；已按方案 1 拆分：

| 角色 | scope | 菜单/能力观感 |
|------|-------|----------------|
| `guest` | global | 仅个人中心：我的权限 / 我的申请 |
| `user` | global | 个人中心 + 平台资产目录只读；**无**交付/运维空间菜单 |
| `member` | namespace | 本空间交付/运维**浏览**（加入空间默认） |
| `biz_dev` / `biz_ops` / `biz_test` | namespace | 按职责加跑/写 |
| `platform_ops` | global | 资产+Agent+系统配置（设置顶栏） |

另：`ui.settings:event` 映射 `mcenter.sysconfig:manage`，避免仅有 `flow.event:read` 误开设置顶栏。

#### 12.2 全局角色 vs 空间能力（方案 1，无过渡）

**决策**：角色定义可全局复用；**授权绑定必须落到边界**。

```text
Permission.scope = global | namespace   → 能力「属于」哪一层
Role.scope       = global | namespace   → 角色允许装哪一层能力（禁止交叉）
Policy.namespace = * | <code>         → 在哪个边界打开该角色
```

| 规则 | 说明 |
|------|------|
| 全局角色不可绑 `scope=namespace` 能力 | 含自定义角色校验 |
| 空间角色不可绑 `scope=global` 能力 | 个人面由全局 `user`/`guest` 提供 |
| 加入空间未指定角色 | 默认绑定内置 `member` |
| 创建人类用户 | 自动绑全局 `user`（`is_admin` 则绑 `admin`），`source=system` |
| 创建空间 | 负责人自动绑本空间 `biz_ops`，失败则回滚空间 |
| `QueryMyNamespace` | 仍不因 `Policy(*=全局角色)` 展开全部空间 |

`access_request:create` 定为 **global**（可在个人中心申请）；`access_request:review` 仍为 **namespace**（在空间成员页审批）。

#### 前端行为（已有 / 要对齐）

1. 侧栏：`filterMenusByPerm(menu.perm)`，子项全空则父级隐藏。  
2. 顶栏：系统下无可见子菜单则不显示该系统。  
3. 直链无权限：路由进页后 API 403 + 缺权引导（菜单不是安全边界，API 才是）。  
4. 「我的权限」展示能力 / 可申请角色，用户理解「为什么没有某菜单」。

#### 明确不做

| 反模式 | 原因 |
|--------|------|
| 菜单表 + 角色勾选菜单 ID | 与 Permission 双份维护；易与 API 脱节 |
| 仅前端藏菜单、后端不鉴权 | 不安全 |
| 每个菜单一个独立 `menu.xxx` 能力且不映射业务码 | 角色矩阵爆炸，申请不知道申什么 |

#### 可选增强（按优先级）

1. **P0（已落地）**：收紧内置角色 `:read` 包；角色详情「可见菜单」只读预览 + 编辑页实时预览（`PreviewUI` / `POST /authz/ui_preview`）。  
2. **P1（已落地）**：`GET /authz/me` 附带 `menu_tree`（`MenuCatalog` + `BuildMenuTree`）；前端侧栏/顶栏**直接消费**树节点（结构/标题/图标），本地 `app.js` 仅作未加载与测试/安全等占位域回退。  
3. **P2**：~~自定义角色勾选能力时右侧实时预览~~（已并入 P0 编辑页）。

#### 验收

- Guest 与 Admin 顶栏 / 侧栏明显不同。  
- 无 `mcenter.role:manage` 者看不到「角色管理」，且直链 API 亦 403。  
- 申请「业务运维」通过后，对应 `ui.*` 与菜单自动出现（刷新 `/authz/me` 即可）。


## 13. 开放实现细节（决策）

| 项 | 决策 | 说明 |
|----|------|------|
| 1. Permission 落库 | **已落地** | 启动 Ensure；Endpoint/UI 联查 |
| 2. perm 缓存 | **已落地** | 进程内 TTL 30s + **singleflight** 合并并发 miss；Policy/角色能力/角色启用写路径 `InvalidateEffectiveAuthzCache` |
| 3. `implies` | **一期不做** | 能力码显式绑定；后续按域再引入蕴含 |
| 4. SA 绑全局角色 | **禁止** | Create 校验仅 `scope=namespace`；成员选项亦只下发空间角色 |
| 5. ui_actions 落库 | **一期不做** | 代码目录 `UIActionCatalog` + `/authz/me.ui_actions`；菜单绑 `ui.*` |
| 6. 凭证 scopes | **api 校验** | `authz.ValidateScopesSubset`；token/impl 不再做平台 RBAC |

### 执行审批（设计中）

高危 API 的 **事中审批**（pending → 人批 → 执行）见 [API_EXECUTION_APPROVAL.md](./API_EXECUTION_APPROVAL.md)：与角色申请（access_request）分域；通道可扩 Web / 飞书。


---

## 14. 一期完成态（2026-08-29）

| 面 | 状态 |
|----|------|
| Permission / Endpoint / Policy / AccessRequest / SA+API Key | 已落地 |
| 中间件 `RequiredPerm` + OpenAPI；业务路由无 `Required(role)` | 已落地 |
| 超管 = `is_admin` ∨ admin/`*`；API Key 永不旁路 | 已落地 |
| Handler 二次校验统一 `IsEffectiveAdmin`（含成员、申请、Blueprint stage） | 已落地 |
| `/authz/me` 含 `ui_actions` + **`menu_tree`**；主业务菜单绑 `ui.*` | 已落地 |
| 方案 1：全局/空间能力拆分；`member` 默认；创建用户/空间默认绑定 | 已落地 |
| 角色可见导航预览 = `MenuCatalog` 同源裁剪 | 已落地 |
| 侧栏运行时权威 = `menu_tree`（本地 menus 仅回退/占位） | 已落地 |
| pipeline 人机 run_roles/audit 在 api；凭证 scopes 在 api | 已落地 |
| 前端 `PermAction` / 申请引导 / 待办角标 | 已落地 |
| 权限相关页面产品化（角色/授权/申请/成员/SA/PAT/个人） | 已落地 |

**刻意延后**：`implies`、`ui_actions` 落库、测试/安全/监控占位菜单。

---

## 修订记录

| 日期 | 说明 |
|------|------|
| 2026-08-29 | 初稿：Permission + Policy + 申请流；自定义角色仅全局管理员可建；API Key 一步到位 Service Account |
| 2026-08-29 | **P0/P1 落地**：`permission` 目录 Ensure + `role_permissions`；`endpoint` 启动注册；Policy 单角色迁移 + grant_type/source；中间件 `RequiredPerm`/`OpenAPI` 双轨；`GET /authz/me`；前端 `stores/authz` + `utils/perm` |
| 2026-08-29 | **核心规则**：授权只在 API 层 / impl 不参与平台 RBAC；全站统一 `token/middleware`，mcenter 不另起 Filter（§1.1、§4.3） |
| 2026-08-29 | **P2 试点**：mcenter 管理路由、pipeline/task、release_program/session、sysconfig 迁 `RequiredPerm`；角色表单能力矩阵 UI |
| 2026-08-29 | **P2 扫尾 + P3**：业务 API 全面迁 `RequiredPerm`；能力目录扩充；`access_request` 申请/审批 API + 设置页「权限申请」 |
| 2026-08-29 | **P4**：`users.user_kind/primary_namespace`；`service_account` CRUD（`/namespace/{id}/service_accounts`）；API Key 仅 SA + scopes；中间件校验 scopes；个人页仅 PAT；空间详情「机器身份」Tab |
| 2026-08-29 | **P5**：残留 `Required(role)` 迁 `RequiredPerm`（agent / instance_ops）；新增 agent、instance_ops 能力码；超管统一（is_admin ∨ admin 角色）；`Required`/`RequiredAPI` Deprecated；README / token README 同步 |
| 2026-08-29 | **前端产品化**：`v-perm` / `PermAction`；个人中心「我的权限」；菜单 `perm`/`anyPerm` 过滤；流水线运行叠加 `flow.pipeline:run`；修复 authz store 解包 |
| 2026-08-29 | **前端收尾**：缺权 Tooltip「去申请」预填角色；AccessRequest URL 预填；Agent/Job/模板/发布/部署主按钮挂 `PermAction` |
| 2026-08-29 | **前端待办角标**：侧栏/空间成员 Tab 展示 pending AccessRequest；列表操作列（编排/编辑/删除/调试）挂 `PermAction` |
| 2026-08-29 | **§13 落地 + 列表扩权**：authz TTL 缓存；SA 禁绑全局角色；Secret/DeployUnit/Release/Env/App/Cron 列表挂 `PermAction` |
| 2026-08-29 | **列表扩权二轮**：Gateway/Resource/ConfigBlock/链路模板；User/Role/Policy/空间 列表挂 `PermAction` |
| 2026-08-29 | **详情页扩权**：Env/Gateway/Resource/DeployUnit/Job/Agent/Secret/App/Cron/发布会话与全链路/设置详情 Hero 写操作挂 `PermAction` |
| 2026-08-29 | **表单提交扩权**：Create/Edit 表单 Hero 提交按钮 + 部署配置保存栏挂 `PermAction`（含业务 blockReason 合并） |
| 2026-08-29 | **评审修复**：AccessRequest 禁申请/审批 admin；列表非 mine 须审批权；`IsEffectiveAdmin` 统一；成员 API/UI 认 `member_manage`；发布管控菜单对齐 `mdeploy.deploy:write` |
| 2026-08-29 | **评审债收尾**：`/authz/me.ui_actions` 代码目录展开；设置/个人菜单绑 `ui.*`；凭证 API `RequiredPerm`；pipeline 人机 run_roles/audit 上移 api |
| 2026-08-29 | **scopes 上移 + 业务菜单 ui.***：`ValidateScopesSubset` 在 token/SA api；资产/交付/运维侧栏绑 `ui.*` |
| 2026-08-29 | **扫尾**：Blueprint `actorFromToken` / PAT 创建用 `IsEffectiveAdmin`；§14 一期完成态 |
| 2026-08-29 | **权限产品体验**：申请列表申请人/工作区分栏；缺权人话；我的权限改版；成员角标语义；role_details |
| 2026-08-29 | **Catalog 统一**：`GET /permission/catalog`（apply_hints/domains/roles）；`GET /access_request/catalog`；前端去掉 PERM_APPLY_HINTS 等硬编码 |
| 2026-08-29 | **体验 P2**：审批备注弹窗；角色详情只读能力矩阵；顶栏待审铃铛；授权管理↔项目成员交叉入口 |
| 2026-08-29 | **IA 修正**：权限申请迁入个人中心（`/profile/access-requests`）；`ui.authz:access_request`，避免普通用户误开「系统设置」顶栏 |
| 2026-08-29 | **申请预览**：`role_options` 下发能力人话摘要；申请弹窗展示「这个角色能做什么」 |
| 2026-08-29 | **审批收件箱体验**：顶栏铃铛下拉预览；审批弹窗展示理由+能力；我的权限展示临时/申请来源 |
| 2026-08-29 | **个人中心可达性**：头像菜单直达我的权限/权限申请；个人页快捷入口；已通过申请可跳转查看权限 |
| 2026-08-29 | **交叉入口纠偏**：空间「项目成员」不再放「授权管理」跳系统设置；全局授权仅从设置进入，可下钻到当前空间成员 |
| 2026-08-29 | **三人称统一**：`/authz/me.can_review_access` 含负责人；成员 Tab 内嵌待审；无 create 缺权引导；SA 用人话 PermAction |
| 2026-08-29 | **审批流畅**：`AccessReviewModal` 统一备注审批；顶栏铃铛内联同意/拒绝；Guest 文案按能力分流 |
| 2026-08-29 | **申请闭环**：403 引导下一步；「我的申请」待审/已通过横幅 + 刷新权限；回前台刷新待审角标 |
| 2026-08-29 | **工作台与续期**：Dashboard 待审横幅；拒绝可重申；临时角色临期提示；角色定义 vs 绑定文案；切空间待审提示 |
| 2026-08-29 | **审批主战场归位**：空间详情「项目成员」；铃铛/工作台直达；个人中心仅「我的申请」 |
| 2026-08-29 | **§12.1 视图权限**：菜单 = `ui.*` 投影业务能力；禁止独立菜单 ACL；指出 USER/GUEST 包过宽债 |
| 2026-08-29 | **收紧内置角色包**：Guest 仅个人面+申请；User 只读浏览交付/运维/资产；修 `ui.settings:event` 误开设置顶栏 |
| 2026-08-29 | **可见菜单预览**：`PreviewUI`；`GET /role/{id}/permissions` 带 `visible_menus`；`POST /authz/ui_preview`；角色详情 Tab + 编辑页实时投影 |
| 2026-08-29 | **方案 1 落地**：全局/空间能力禁止交叉绑定；新增空间角色 `member`（加入默认）；`user`/`guest` 仅个人面；`access_request:create` 改 global |
| 2026-08-29 | **方案 1 闭环**：创建用户→全局 `user`/`admin`；创建空间→负责人 `biz_ops`；`role.ResolveIDByName` |
| 2026-08-29 | **P1 menu_tree**：`MenuCatalog`/`BuildMenuTree`；`/authz/me.menu_tree`；前端 `filterMenusByAuthz` |
| 2026-08-29 | **导航预览对齐**：`PreviewUI.menu_tree`；角色详情/编辑 +「我的权限」可见导航与侧栏同源 |
| 2026-08-29 | **菜单权威收口**：侧栏直接消费 `menu_tree`；占位域回退本地；去掉 Ops 下无门闩 MonitorAlarm |
| 2026-08-29 | **权限 UI 产品化**：角色/授权/申请/我的权限/成员/SA/PAT/个人中心对齐 Hero+卡片+磁贴；共用 `PermCapabilityMatrix` |
| 2026-08-29 | **个人面跨空间**：`GET /authz/me/overview`；Profile/MyAuthz 展示全局+空间角色；能力查看用本地 AuthzMe；个人菜单不受空间裁剪 |
| 2026-08-29 | **个人面隔离收口**：ProfileSystem 切空间不 remount；申请可选目标空间；访问令牌菜单登录可见 |
| 2026-08-29 | **个人面加固**：入口常显「我的申请」；收藏/PAT 缺权降级空态；overview 按 code 解析空间名；`platform_ops` 补个人凭证/收藏/申请 |
| 2026-08-29 | **鉴权脚枪收口**：`/user/me.roles` 按绑定展开+标注；`/authz/me?namespace` 校验可查看空间；流水线 run_roles UI 优先 `/authz/me` |
| 2026-08-29 | **目录可见面**：`GET /namespace` 无管理/平台配置权时按已加入空间过滤；Dashboard 角色数改用 overview |
| 2026-08-29 | **空间详情/成员/SA**：`GET /namespace/{id}` 与 members 需可见；SA 按 path 空间二次校验 `service_account:manage` |
| 2026-08-29 | **review 7 项闭环**：`/user/me.roles` 置空；全局申请 UI 锁「全局」；overview helper 单测补齐 |
| 2026-08-29 | **空间管理员 ns_admin**：内置空间角色 + 治理权限包；成员选项排序与文案；Owner 仍唯一归属 |
| 2026-08-29 | **ns_admin 产品化**：基础信息展示管理员；成员徽章；禁止移除/停用负责人；申请角色选项排序 |
| 2026-08-29 | **ns_admin 收尾**：进详情即加载成员；一键设为/取消管理员；表单负责人说明；服务账号文案统一 |
| 2026-08-29 | **§7.4 项目凭证中心**：身份（API Key 哈希 / Runtime Token）≠ 数据密钥（Secret 双域 + SecretRef）；与 flow/secret DESIGN 对齐 |
| 2026-08-29 | **可选同步 Secret**：创建 API Key 可确认同步 delivery/token/L3；轮换/吊销联动；见 `CREDENTIAL_SYNC_DESIGN.md` |
| 2026-08-29 | **同步到 ops**：独立开关 `sync_to_ops_secret`；`linked_ops_secret_*`；双域轮换/吊销联动 |
| 2026-08-29 | **API Key 用量**：Redis 热路径 + 定时刷库 + 详情页；见 `CREDENTIAL_USAGE_DESIGN.md` |
| 2026-08-29 | **API Key 覆盖面**：详情概览按 scopes 展示可调 OpenAPI 列表（复用 scope_options） |
| 2026-08-29 | **API Key 用量强化**：列表 Redis∪DB 近实时；first_used；deny 入 recent；never_used/stale(90d) 卫生；详情刷新/轮询 |
| 2026-09-13 | **AI CD I1**：CD 铺路 OpenAPI 白名单与拓扑写关闭；Ld Debug 配置闸 inert。见 [AI_CD_FIRST_CLASS.md](../../docs/AI_CD_FIRST_CLASS.md) |
| 2026-09-14 | **AI CD V6 关 Debug**：本地 `[ai_agent] debug=false` 后越门 inert；L3 单独 SA 不能改 DeployUnit。权威 [AI_CD_FIRST_CLASS.md](../../docs/AI_CD_FIRST_CLASS.md) |
