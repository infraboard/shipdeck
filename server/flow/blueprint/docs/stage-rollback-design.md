> **约定**：隔离 `Namespace`；表前缀 `devops_*`；详见 [README.md](./README.md)。
# Stage 负责人权限模型设计

> 状态：**已定稿**（2026-07-24 评审；同日补充 §3.5 负责人候选池安全）  
> 关联：`docs/stage-rollback-design.md` §9.1、`scenarios/multi_app.json`  
> 目标：用**场景契约驱动的 stage 负责人**替代硬编码的 dev/test/ops 负责人字段，统一 **stage 重要配置变更** 鉴权；与 strict/lenient **解耦**。

---

## 1. 背景与问题

### 1.1 现状

| 维度 | 现状 |
|------|------|
| 负责人字段 | `input_params.dev_owner` / `test_owner` / `ops_owner` 写死在 multi_app 场景与 `scenarios/multi_app/input.go` |
| 权限 | 后端**未**按负责人鉴权；stage 写操作仅 `CheckNamespaceMemberFromCtx` + 路由 `RequiredRole` |
| 设计文档 | `stage-rollback-design.md` §9.1 已列出 owner 规则，**Go 未实现** |
| edit_mode | `strict` / `lenient` 控制「已开始 run 后蓝图/plan 可改范围」，与「谁有权改」无关 |

### 1.2 问题

1. **不通用**：自定义 stage 路径、新场景需改 Go 硬编码（如 `metricsOwnerUsesTest()`）。
2. **安全边界模糊**：Namespace 内任意 `PIPELINE_USER_RUN` 用户可打回、改 env、PATCH stage-params。
3. **负责人指派可越权**：`dev_owner` / `test_owner` / `ops_owner` 等字段当前前端候选池过大（如全量在职用户、各 stage 共用同一列表），**写入任意邮箱即授予该 stage 配置权限**，易被滥用（如把测试负责人填成开发、把运维负责人填成非 OPS 成员）。
4. **职责混叠**：负责人字段同时承担「展示 / 通知 / 统计 / （预期中的）权限」，但未收口。

### 1.3 目标

1. 场景契约声明 **每个 stage 的负责人来源**（input 字段名 + 可选 Namespace 内角色；**支持多人，首个为主负责人**）。
2. **负责人候选范围**按 stage **角色白名单**收口（见 §3.5）：测试负责人只能从测试角色选、运维从运维角色选，**前后端双重校验**，防止通过填邮箱越权。
3. **配置类** stage 写操作经 **`AuthorizeStageAction`** 统一鉴权（打回、改 env、PATCH stage-params、编辑蓝图 stage 字段等）。
4. **运行**（`run-pipeline`）**不**走 stage owner，继续由 template `run_roles` + Namespace 成员/角色控制。
5. multi_app 存量仍使用 `dev_owner` / `test_owner` / `ops_owner` **字段名**（通知/展示）；**必须在 contract 显式声明 `stage_owners`**，无契约则拒绝配置类写操作。
6. **删除** blueprint 级 `strict/lenient` 用户选项；默认 **plan-key 不变性**（不冻结 stage）；场景契约可选 **`stage_freeze`** 对指定 stage 启用整段冻结（见 §7）。

---

## 2. 概念模型

### 2.1 三类规则（正交）

| 规则 | 回答问题 | 实现位置（现有） |
|------|----------|------------------|
| **Stage 负责人** | **谁** 可以变更该 stage 的**重要配置**（打回、env、打回态 params、蓝图 stage 字段） | **新增** `stage_owner_auth.go` |
| **负责人候选池** | **谁可以被写入** `owner_param`（指派即授权，须角色白名单 + 属本 Namespace） | **新增** §3.5 `ValidateStageOwnerAssignments` |
| **Pipeline run_roles** | **谁** 可以 **启动** 该 stage 的流水线 | `run_auth.go`（**不变**，不叠加 stage owner） |
| **Plan-key 不变性** | 已开始 run 的 plan **行**不可删/改 identity | `edit_mode.go` → 将收敛为 `ApplyBlueprintImmutability` |
| **Stage 冻结（可选）** | 指定 stage 开始后**整段**不可增删 plan | `contract.stage_freeze` + `MergePreserveStartedStages` |
| **Stage gate** | **何时** 允许启动该 stage run | `stage_gate_v2.go` |
| **Rollback 字段白名单** | 打回态**能改哪些 param** | `stage_param_patch.go` + `stage_param_keys` |

Stage 负责人 **不替代** 后三者；只替代「Namespace 成员人人可改 stage」的现状。

Stage 负责人 **不替代** gate / plan-key 不变性 / run_roles；只收口「重要配置变更」的授权。

### 2.2 Stage 动作（StageAction）

**需 stage owner 鉴权的动作**（配置/治理类）：

```go
type StageAction string

const (
    StageActionEditBlueprint   StageAction = "edit_blueprint"     // PUT 蓝图：改该 stage 下 plans/params
    StageActionPatchParams     StageAction = "patch_stage_params" // PATCH stage-params（打回态）
    StageActionPatchEnv        StageAction = "patch_stage_env"    // PATCH stage-env（dev/test）
    StageActionRollbackFrom    StageAction = "rollback_from"      // POST stage-rollback（from_stage）
    StageActionRollbackUnwind  StageAction = "rollback_unwind"    // POST stage-rollback-unwind
    StageActionRevokeRollback  StageAction = "revoke_rollback"    // POST revoke（仅 Global ADMIN）
)
```

**不走 stage owner 的动作**：

| 动作 | 鉴权 |
|------|------|
| `POST .../run-pipeline` | 仅 `CheckNamespaceMemberFromCtx` + `AuthorizePlanRunPipelineRequest`（template run_roles） |
| 读打回单 / Markdown | Namespace 成员可读 |

各配置类动作绑定的 **鉴权 stage**：

| API | 鉴权 stage | 说明 |
|-----|------------|------|
| `PUT /blueprints/{id}` | 请求体中**每个被修改的 stage** | 按 diff 推导 touched stages |
| `PATCH .../stage-params` | `req.to_stage` | 已有字段 |
| `PATCH .../stage-env` | `req.stage` | 已有字段 |
| `POST .../stage-rollback` | `req.from_stage` | 打回发起方 stage |
| `POST .../stage-rollback-unwind` | rollback 的 `from_stage` | |
| `POST .../revoke` | — | **仅 Global ADMIN**；24h 窗口不变 |

---

## 3. ScenarioContract 扩展

### 3.1 新增字段

在 `server/flow/blueprint/scenario_contract.go` 的 `ScenarioContract` 增加：

```go
// StageOwnerSpec 某 stage 的负责人定义。
type StageOwnerSpec struct {
    // OwnerParam input_params 中存负责人邮箱的键名，如 "dev_owner"。
    // 值支持：单个邮箱字符串；逗号分隔多个邮箱；或 string 数组 JSON。
    // 解析后按顺序排列，第一个为主负责人（通知/展示/统计默认归属）。
    OwnerParam string `json:"owner_param,omitempty" yaml:"owner_param,omitempty"`
    // NamespaceRoles 在该 blueprint Namespace 上需具备的 Namespace 内角色（OR），用于：
    // 1) AuthorizeStageAction 角色兜底（当前用户具备任一角色即可操作该 stage 配置）；
    // 2) 缺省 OwnerCandidateRoles 时，作为负责人下拉候选与写入校验的角色白名单。
    // 注意：不含 LEADER——组负责人不默认可操作所有 stage；运维兜底仅 Global ADMIN。
    NamespaceRoles []string `json:"namespace_roles,omitempty" yaml:"namespace_roles,omitempty"`
    // OwnerCandidateRoles 负责人字段（owner_param）可选/可写入的 Namespace 内角色（OR）。
    // 缺省 = NamespaceRoles；两者皆空则禁止通过 API 写入 owner（仅 Global ADMIN 在运维场景可代填，仍须为本 Namespace 成员）。
    OwnerCandidateRoles []string `json:"owner_candidate_roles,omitempty" yaml:"owner_candidate_roles,omitempty"`
    // AllowCreator 是否允许 blueprint.Creator 代行（默认 true）。
    AllowCreator *bool `json:"allow_creator,omitempty" yaml:"allow_creator,omitempty"`
}

// StageOwners 按 stage key 声明负责人；key 须出现在 contract.stages 或 EffectiveStages() 中。
StageOwners map[string]StageOwnerSpec `json:"stage_owners,omitempty" yaml:"stage_owners,omitempty"`

// StageActions 可选：按 action 覆盖默认的 stage→owner 映射（高级场景）。
StageActions map[string]string `json:"stage_actions,omitempty" yaml:"stage_actions,omitempty"`

// StageFreeze 已开始 run 后启用「stage 整段冻结」的 stage key 列表（可选）。
// 未列入的 stage 默认仅 plan-key 锁定（不冻结，可追加未开始的 plan）。
// 缺省或空数组 = 全部 stage 不冻结。
StageFreeze []string `json:"stage_freeze,omitempty" yaml:"stage_freeze,omitempty"`
```

### 3.2 multi_app 契约示例

```json
{
  "contract": {
    "stage_owners": {
      "dev":  { "owner_param": "dev_owner",  "namespace_roles": ["DEV"],  "owner_candidate_roles": ["DEV"] },
      "test": { "owner_param": "test_owner", "namespace_roles": ["TEST"], "owner_candidate_roles": ["TEST"] },
      "prod": { "owner_param": "ops_owner",  "namespace_roles": ["OPS"],  "owner_candidate_roles": ["OPS"] }
    },
    "stage_actions": {
      "rollback_from": "from_stage",
      "patch_stage_params": "to_stage",
      "patch_stage_env": "stage"
    },
    "stage_freeze": []
  }
}
```

`stage_freeze` **默认省略或 `[]`**（不冻结）。需要更严管控的场景可配置，例如 `"stage_freeze": ["prod"]`。

`stage_param_keys.global` **仍保留** 三个 owner 键（只读展示 + 通知），但 **PATCH stage-params 禁止改 global**（已有逻辑）。

### 3.3 自定义 stage 场景示例

```json
{
  "stages": [
    { "key": "integrate", "title": "集成验证" },
    { "key": "canary", "title": "金丝雀" },
    { "key": "prod", "title": "全量" }
  ],
  "stage_owners": {
    "integrate": { "owner_param": "integrate_owner", "namespace_roles": ["DEV"],  "owner_candidate_roles": ["DEV"] },
    "canary":    { "owner_param": "canary_owner",    "namespace_roles": ["OPS"],  "owner_candidate_roles": ["OPS"] },
    "prod":      { "owner_param": "release_owner", "namespace_roles": ["OPS"],  "owner_candidate_roles": ["OPS"] }
  },
  "input_schema": {
    "required": ["integrate_owner", "canary_owner", "release_owner", "apps"]
  }
}
```

场景插件校验改为：**contract.stage_owners 中每个 owner_param 在 input_schema.required 出现**，而非 Go 写死三个 key。

### 3.4 多负责人（已定稿）

| 规则 | 说明 |
|------|------|
| 存储 | 仍用单个 `owner_param` 键；值为 `"a@x.com"`、`"a@x.com,b@y.com"` 或 `["a@x.com","b@y.com"]` |
| 主负责人 | 解析列表的**第一个**有效邮箱；用于通知、打回快照展示、质量看板默认维度 |
| 鉴权 | 当前用户邮箱匹配列表中**任一**邮箱即视为 stage owner |
| 展示 | 前端主负责人旁可展示「等 N 人」；编辑表单支持 TagInput 多人 |

```go
// ResolveStageOwnerEmails 从 input_params 解析负责人列表；[0] 为主负责人。
func ResolveStageOwnerEmails(input map[string]any, spec StageOwnerSpec) []string
```

### 3.5 负责人候选范围（安全，已定稿方向）

#### 3.5.1 问题

`owner_param` 不仅是展示字段：**写入谁的邮箱，谁即获得该 stage 的配置类操作权**（`AuthorizeStageAction` 按邮箱匹配）。若前端下拉不限角色、后端不校验，则 Creator 或具备编辑权的用户可以：

- 把 `test_owner` 填成开发同事 → 开发获得提测阶段打回/env 权限；
- 把 `ops_owner` 填成非 OPS 成员 → 非运维获得生产阶段配置权限；
- 各 stage 共用「全公司在职用户」列表 → 极易误选或恶意越权。

**结论：负责人 = 权限授予，候选池必须与 stage 职责角色绑定。**

#### 3.5.2 规则

| 项 | 规则 |
|----|------|
| 候选角色 | 每 stage 使用 `owner_candidate_roles`；**缺省等于 `namespace_roles`** |
| 候选人员 | 必须是 **blueprint.namespace** 下、具备候选角色**之一**的 Namespace 成员（具备对应角色） |
| 多人 | `owner_param` 内**每个**邮箱均须通过校验；首个仍为主负责人 |
| 前端 | **每个** owner 字段独立下拉，选项 = `GET .../namespaces/{namespace}/members?roles=TEST`（按 stage 传不同 roles），**禁止**各 stage 共用全量用户列表 |
| 后端 | `CreateBlueprint` / `UpdateBlueprint` / 场景 input 校验调用 **`ValidateStageOwnerAssignments`**，不通过 → **400** |
| Global ADMIN | 可执行 stage **操作**兜底；**指派**负责人时仍须满足候选角色 + 本 Namespace（防误配）；.break-glass 改库另议 |
| LEADER | **不**自动进入所有 stage 候选池；若需 LEADER 可被指定为某 stage 负责人，须在 contract 显式写入 `owner_candidate_roles`（如 `["LEADER","TEST"]`） |

multi_app 默认映射：

| stage | owner_param | owner_candidate_roles（默认） |
|-------|-------------|-------------------------------|
| dev | dev_owner | DEV |
| test | test_owner | TEST |
| prod | ops_owner | OPS |

#### 3.5.3 校验 API（后端）

新文件或并入 `stage_owner_auth.go`：

```go
// EffectiveOwnerCandidateRoles 缺省 owner_candidate_roles 时回退 namespace_roles。
func EffectiveOwnerCandidateRoles(spec StageOwnerSpec) []string

// ValidateStageOwnerAssignments 校验 input_params 中各 stage owner 邮箱均在候选池内。
func ValidateStageOwnerAssignments(
    ctx context.Context,
    namespace string,
    contract ScenarioContract,
    input map[string]any,
) error
```

校验步骤（对每个 `stage_owners[stage]`）：

1. 解析 `ResolveStageOwnerEmails(input, spec)`；
2. 若列表为空且 schema required → 400；
3. 查询 Namespace 成员中具备 `EffectiveOwnerCandidateRoles(spec)` **任一**角色者的邮箱集合 `allowed`；
4. 对每个 owner 邮箱：`EqualFold` 匹配 `allowed`，否则 400：`「{email}」不是阶段「{title}」允许的负责人（需具备 {roles} 角色且属于本 Namespace）`。

**与 `AuthorizeStageAction` 关系：**

- **指派时**（写入 input）：严格候选池校验；
- **操作时**（打回/env 等）：仍按 §4.2（owner 邮箱 OR namespace_roles OR Creator OR ADMIN）。

避免「选时不管、用时才拦」：选时就要收窄，减少误配与审计噪音。

#### 3.5.4 前端

| 项 | 改动 |
|----|------|
| 负责人 Select | 按 `stageOwnerFieldDefs` 每项读取 `owner_candidate_roles \|\| namespace_roles`，分别请求 Namespace 成员 |
| 数据源 | 复用 processor `searchNamespaceMembers` / Namespace 成员接口，**必传 `namespace` + `roles[]`** |
| 禁止 | 全量 `searchNamespaceMembers({ working: true })` 作为所有 owner 字段共用 options |
| 编辑态 | 已保存但不在候选池的历史邮箱（角色变更导致）→ 只读展示 + 提示重新选择，保存时后端 400 强制修正 |
| Creator 默认值 | 若当前用户在该 stage 候选角色内，可默认选中；否则不自动填入 |

#### 3.5.5 场景插件

`scenarios/multi_app/input.go`（P1）：required owners 校验之外，增加 **ValidateStageOwnerAssignments** 同等逻辑（或调用共享包），避免仅 API 层校验被绕过。

---

## 4. AuthorizeStageAction

### 4.1 核心 API

新文件：`server/flow/blueprint/stage_owner_auth.go`

```go
// AuthorizeStageAction 校验当前用户是否可对 blueprint 的 stage 执行 action。
// 前置条件：调用方已通过 CheckNamespaceMemberFromCtx（仍是 Namespace 成员准入）。
func AuthorizeStageAction(
    ctx context.Context,
    rec *Blueprint,
    contract ScenarioContract,
    stage string,
    action StageAction,
) error

// ResolveStageOwnerEmails 从 input_params 解析负责人列表（首个为主负责人）。
func ResolveStageOwnerEmails(input map[string]any, spec StageOwnerSpec) []string

// PrimaryStageOwnerEmail 主负责人（列表首个）。
func PrimaryStageOwnerEmail(input map[string]any, spec StageOwnerSpec) string

// UserIsStageOwner 判断 ctx 用户是否为 stage 负责人（含 AllowCreator / NamespaceRoles / 多人 OR）。
func UserIsStageOwner(ctx context.Context, rec *Blueprint, spec StageOwnerSpec) bool
```

### 4.2 判定顺序（已定稿）

对单次 `AuthorizeStageAction`：

1. **Global ADMIN**（`UserHasAnyRoleFromCtx` → `ADMIN`）→ **允许**（运维兜底，默认开启）。
2. **Blueprint 已关闭 / expanding** → 按各 action 现有规则先行拒绝。
3. **Contract 未声明 `stage_owners` 或缺少 `stage_owners[stage]`** → **403 拒绝**（无 fallback；旧场景须补契约后才可写）。
4. **Creator 代行**：`spec.AllowCreator != false` 且当前用户为 `rec.Creator` → 允许。
5. **Owner 邮箱匹配**：当前用户邮箱与 `ResolveStageOwnerEmails` 中**任一**邮箱 `EqualFold` → 允许。
6. **NamespaceRoles OR**：`CheckUserHasAnyRoleStrict(ctx, spec.NamespaceRoles)` → 允许（**不含 LEADER 默认可操作所有 stage**）。
   - **注意**：NamespaceRoles 是**操作**兜底，**不等于**可随意写入 owner_param；写入仍受 §3.5 候选池约束。
7. 否则 → **403**：`无权操作阶段「{StageTitle(stage)}」`。

邮箱比较统一 `strings.EqualFold` + trim。

**明确不做：**

- **LEADER** 不获得「全 stage 默认可写」；需要操作某 stage 时，须为该 stage 主/副负责人、Creator、NamespaceRoles 命中者，或 Global ADMIN。
- **`run-pipeline`** 不调用 `AuthorizeStageAction`（见 §4.3）。

### 4.3 与 run-pipeline / run_roles 的关系（已定稿）

`POST run-pipeline` 鉴权 **保持不变**：

```
CheckNamespaceMemberFromCtx
AND AuthorizePlanRunPipelineRequest(...)  // template run_roles
```

**不**叠加 `AuthorizeStageAction`。Stage owner 只管**重要配置变更**；流水线启动继续由 pipeline 角色体系控制。

### 4.4 特殊动作

| 动作 | 规则 |
|------|------|
| `revoke_rollback` | **仅 Global ADMIN**；24h 窗口不变 |
| `QueryStageRollbacks` / 读 Markdown | 保持 **Namespace 成员可读** |
| `UpdateBlueprint` 改 global 字段（owners 等） | P1：Creator 或**任一 stage 主/副负责人** 或 Global ADMIN；P0 可先仅 Creator + ADMIN；**改 owner 值须过 §3.5 候选池校验** |

### 4.5 PUT 蓝图：按 stage diff

`impl.UpdateBlueprint` 在 `ApplyBlueprintImmutability` **之前**做 stage owner 鉴权：

```go
touched := DiffTouchedStages(oldRec, req) // 比较 plans/params 按 stage 聚合
for st := range touched {
    if err := AuthorizeStageAction(ctx, oldRec, contract, st, StageActionEditBlueprint); err != nil {
        return nil, err
    }
}
```

`DiffTouchedStages` 检测：新增/删除 plan、改 app_id/git_branch、改 stage_param_keys 白名单内字段。

---

## 5. API 接入清单

| 文件 | 函数 | 接入点 |
|------|------|--------|
| `server/flow/blueprint/api/stage_rollback.go` | `CreateStageRollback` | `AuthorizeStageAction(..., from_stage, rollback_from)` |
| | `PatchStageParams` | `AuthorizeStageAction(..., to_stage, patch_stage_params)` |
| | `PatchStageDynamicEnv` | `AuthorizeStageAction(..., stage, patch_stage_env)` |
| | `UnwindStageRollback` | `AuthorizeStageAction(..., from_stage, rollback_unwind)` |
| | `RevokeStageRollback` | **Global ADMIN**（§4.4） |
| `server/flow/blueprint/api/blueprint.go` | `UpdateBlueprint` | `DiffTouchedStages` + 每 stage `edit_blueprint` |
| | `CreateBlueprint` / `UpdateBlueprint` | **`ValidateStageOwnerAssignments`**（§3.5） |
| | `RunBlueprintPipeline` | **不接入** stage owner |
| `server/flow/blueprint/impl/stage_rollback.go` | 各 Execute* | 可选二次校验（defense in depth） |

Handler 层在 `CheckNamespaceMemberFromCtx` **之后**、调 svc **之前**调用。

---

## 6. 存量兼容（multi_app）

### 6.1 契约必填（已定稿：无 fallback）

```go
func EffectiveStageOwners(contract ScenarioContract) map[string]StageOwnerSpec {
    return contract.StageOwners // 空 map = 该场景无任何 stage owner 配置
}

func RequireStageOwnerSpec(contract ScenarioContract, stage string) (StageOwnerSpec, error) {
    spec, ok := contract.StageOwners[strings.TrimSpace(stage)]
    if !ok || strings.TrimSpace(spec.OwnerParam) == "" {
        return StageOwnerSpec{}, forbidden("场景未配置阶段「%s」负责人", StageTitle(stage))
    }
    return spec, nil
}
```

- **禁止**对无 `stage_owners` 的旧场景做 legacy fallback（P0 直接 403）。
- multi_app **必须在** `scenarios/multi_app.json` 显式配置 `stage_owners`（仍指向 `dev_owner` / `test_owner` / `ops_owner` 字段名）。
- 存量 blueprint 的 `input_params` **无需 DB 迁移**；缺契约的场景在补齐 Job 定义前无法执行配置类写操作。

### 6.2 写路径：场景 JSON 迁移

1. **P0（阻塞上线）**：`multi_app.json` 增加 `stage_owners`；未发布契约的场景一律 403。
2. **P1**：`scenarios/multi_app/input.go` 改为 contract-driven required owners + 多人格式校验。
3. **P2**（可选）：input 统一为 `stage_owners: { dev: ["a@...", "b@..."], ... }`；展开时同步写入 legacy 单字段（主负责人）供旧报表只读。

### 6.3 打回快照与统计

| 组件 | 改动 |
|------|------|
| `StageRollback` 表 | P1 增 `owner_snapshots JSONB`；P0 仍写 `dev_owner`/`test_owner`，由 `from_stage` 解析 |
| `stage_rollback_metrics.go` | 主负责人 = `PrimaryStageOwnerEmail(input, spec)` |
| `stage_rollback_notify.go` | 通知 **to_stage** 主负责人 + 可选抄送副负责人 |
| `entityDevOwnerSnapshot()` | 重命名为 `EntityStageOwnerSnapshot(stage)` |

---

## 7. 清理 strict/lenient（已定稿：可全部移除）

> **结论：可以清理。** blueprint 级「严格 / 宽松」作为用户选项与代码分支**全部删除**；能力由更直观的 **`plan-key`（默认）+ `stage_freeze`（可选）** 替代。实现函数可保留并改名，不再暴露两种「模式」。

### 7.1 与 stage owner 是否重复？

**不重复。** 两者正交：

| 维度 | Stage owner | strict / lenient |
|------|-------------|------------------|
| 问题 | **谁** 能提交配置变更 | **已开始 run 后** 哪些结构变更允许 |
| 防的对象 | 未授权的人 | **已授权** 的 owner 误改/破坏审计链 |
| 典型场景 | test 负责人不能改 dev env | dev 负责人不能把**已开始** plan 的 app_id 换掉 |

即使权限全部收口到 stage owner，若**不做不变性校验**，dev_owner 仍可通过 `PUT` 蓝图删除已开始 plan、篡改已开始分支——会破坏 stage gate、打回 generation、历史 run 对齐。

**结论：stage owner 不能替代 immutability；但可以删除「两种模式让用户选」。**

### 7.2 旧模式 → 新模型对照

| 旧（删除） | 新（保留） |
|------------|------------|
| `edit_mode=lenient` + 用户 Radio | **默认**：plan-key 锁定（始终生效） |
| `edit_mode=strict` + 用户 Radio | **`stage_freeze: ["dev"]` 等**（场景配置，非用户选） |
| `EffectiveEditMode()` / 详情 Tag | 删除；前端读 `contract.stage_freeze` |
| `MergePreserveStartedPlans` / `MergePreserveStartedStages` | 保留为 **`ApplyBlueprintImmutability` 内部步骤**，不对外称 strict/lenient |

打回态 `PATCH stage-params` 从不依赖 edit_mode（`needs_reverify` + 白名单）——清理无影响。

### 7.3 代码清理清单

**后端（删除/收敛）**

| 项 | 动作 |
|----|------|
| `BlueprintEditMode` / `EDIT_MODE_*` / `edit_mode` 列 | API 不再读写；DB 列 deprecated，后续 migration DROP |
| `EffectiveEditMode()` | 删除 |
| `UpdateBlueprint` 中 `if editMode == STRICT` 分支 | 删除 → 统一 `ApplyBlueprintImmutability` |
| `scenario_expand_finalize.go` 同上 | 删除 |
| `edit_mode_test.go` | 改为 `immutability_test.go` |
| `edit_mode.go` | 重命名/合并进 `blueprint_immutability.go`（对外只暴露 `ApplyBlueprintImmutability`） |

**前端（删除）**

| 项 | 动作 |
|----|------|
| `BlueprintEditMode` 类型、`BLUEPRINT_EDIT_MODE_META` | 删除 |
| `blueprintEditMode()` | 删除 |
| create 页 `edit_mode` Radio、`field="edit_mode"` | 删除 |
| detail 页 edit_mode Tag | 删除 |
| `appReleaseEditLocks` strict 分支 | 删除 → `planKeyLocks` + `stageFreezeLocks` |
| `services/pipeline` 创建 payload 的 `edit_mode` | 删除 |

**保留（名称不同，语义更清晰）**

- 模板 `strict`（步骤依赖）——与 blueprint 无关，**不动**。

### 7.4 不变性模型：默认 plan-key + 可选 stage 冻结（已定稿）

两层规则，**默认只启用第一层**：

| 层级 | 配置 | 行为 | 默认 |
|------|------|------|------|
| **Baseline：plan-key 锁定** | 始终生效 | 已开始 `plan_key` 不可删、不可改 `app_id`/`git_branch`；未开始的 plan 可增删改 | **是** |
| **可选：stage 冻结** | `contract.stage_freeze[]` | 该 stage **任一** plan 开始后，整 stage 不可增删 plan、不可改已有 plan 身份（原 strict 按 stage 语义） | **否**（列表为空） |

**判定：**

```go
func StageUsesFreeze(contract ScenarioContract, stage string) bool {
    for _, s := range contract.StageFreeze {
        if strings.TrimSpace(s) == strings.TrimSpace(stage) {
            return true
        }
    }
    return false
}
```

**合并逻辑（`ApplyBlueprintImmutability`）：**

1. 对所有 stage **始终**先做 plan-key 锁定（`MergePreserveStartedPlans`）。
2. 对 `stage_freeze` 命中且该 stage 已在 `startedStages` 中的 stage，**额外**套用 stage 冻结（`MergePreserveStartedStages` 仅作用于这些 stage——阻止同 stage 新增 plan、复用已开始 plan 对象）。

与 stage owner 组合后的请求链：

```
配置变更（PUT 蓝图等）
  → CheckNamespaceMemberFromCtx
  → AuthorizeStageAction（谁）
  → 业务校验（gate / needs_reverify / active pipeline…）
  → ApplyBlueprintImmutability
       ├─ 始终：plan-key 锁定
       └─ stage ∈ stage_freeze 且已开始：stage 整段冻结
  → Save
```

**产品语义（对用户）：**

- **默认**：「跑过的应用行锁死；同阶段还能加还没跑的新应用。」
- **开启 stage 冻结后**（按场景配置）：「该阶段一旦有人跑过，这个阶段的应用列表结构就锁死，只能走打回 / PATCH stage-params 改白名单字段。」

**示例：**

```json
{
  "stage_freeze": ["prod"]
}
```

- `dev` / `test`：仅 plan-key（默认不冻结）——dev 跑过 A 仍可加 B。
- `prod`：任一 prod plan 开始后，prod  stage 不可再加应用、不可改已有 prod 行。

multi_app **P0 默认**：`stage_freeze: []`（或不写）。

### 7.5 前端锁定（替代 edit_mode）

`appReleaseEditLocks` 改为读取 **`stage_freeze` + started 状态**：

| 条件 | 行锁定 |
|------|--------|
| 该 app 的 plan_key 已开始 | 分支/app 锁定（plan-key） |
| 当前编辑 stage ∈ `stage_freeze` 且该 stage 已开始 | 整 stage 选中的应用行不可增删（stage 冻结） |

创建/详情页 **不再展示** strict/lenient Tag 或 Radio。

### 7.6 实施（P1，随 edit_mode 移除）

| 项 | 内容 |
|----|------|
| 后端 | 新增 `ApplyBlueprintImmutability`；`UpdateBlueprint` / expand finalize 去掉 `edit_mode` 分支 |
| 契约 | `ScenarioContract.StageFreeze`；`multi_app.json` 显式 `"stage_freeze": []` |
| 后端 | `EffectiveEditMode()` deprecated；存量 `edit_mode` 列忽略 |
| 前端 | 删 edit_mode UI；`appReleaseEditLocks` 按 §7.5 |
| 迁移 | 存量 `edit_mode=strict` 的蓝图：**不**自动等价迁移到 `stage_freeze`（避免误伤）；若需 strict 行为由场景显式配 `stage_freeze` |

### 7.7 与模板 `strict`（步骤依赖）无关

流水线模板上的 `strict`（DAG 步骤依赖是否严格）是**模板运行语义**，与 blueprint `edit_mode` **完全无关**，本方案不涉及。

---

## 8. 前端概要

| 区域 | 改动 |
|------|------|
| 场景契约类型 | `pipelineBlueprint.ts` 增加 `stage_owners`、`owner_candidate_roles` |
| 负责人表单 | 按 contract.stages 动态渲染；**每 stage 独立下拉**，选项 = Namespace 成员 ∩ 候选角色（§3.5.4） |
| 负责人表单 | TagInput 多人，第一个为主负责人 |
| 按钮显隐 | **仅**打回 / 改 env / PATCH params / 编辑 stage 配置：`canStageAction(...)`；**批量开始/run 不按 owner 隐藏** |
| API 403/400 | 展示后端 message（含候选池校验失败），不静默 |

后端 P0 上线前，前端可先 **乐观隐藏**（体验）；**安全以后端为准**。

---

## 9. 错误码与审计

| 场景 | HTTP | message 示例 |
|------|------|----------------|
| 非 stage owner | 403 | `无权操作阶段「提测」：需测试负责人或测试角色` |
| contract 无 owner | 403 | `场景未配置阶段负责人，暂禁止该操作` |
| owner 不在候选池 | 400 | `「user@x.com」不是阶段「提测」允许的负责人（需具备 TEST 角色且属于本 Namespace）` |
| 与现有业务冲突 | 400 | 保持现有文案（如 active pipeline） |

`pipevent` 扩展：

- `blueprint.stage_action.denied`：payload 含 `stage`, `action`, `user`, `owner_param`

---

## 10. 实施计划

### P0（最小闭环，可灰度）

| 项 | 内容 |
|----|------|
| 后端 | `StageOwnerSpec` / `EffectiveStageOwners` / `AuthorizeStageAction` |
| 后端 | **`ValidateStageOwnerAssignments` + Create/Update 接入**（§3.5） |
| 后端 | 接入：stage-rollback、stage-params、stage-env（**不含 run-pipeline**） |
| 场景 | **`multi_app.json` 必填 `stage_owners`**（P0 阻塞） |
| 测试 | 表驱动：主/副 owner、非 owner 403、Creator 代行、无契约 403、ADMIN 兜底、**越权邮箱 400** |
| 前端 | 403/400 提示；打回/改 env 按钮按 owner 隐藏（run 按钮不变） |
| 前端 | P0 可先仅后端校验；**P1 各 stage 角色过滤下拉**（§3.5.4） |

**验收**：

1. test_owner（或列表中任一 test 负责人）可发起 test→dev 打回；dev_owner 不可发起。
2. dev_owner 可 PATCH stage-env（dev）；test_owner 不可 PATCH dev env。
3. 非 owner 的 Namespace `PIPELINE_USER_RUN` 用户 **仍可** run dev plan（仅 run_roles 约束）。
4. Creator 可代行上述 owner **配置**操作。
5. Global ADMIN 可兜底所有 stage 配置操作。
6. 无 `stage_owners` 契约的场景 → 配置类写操作一律 403。
7. `dev_owner` 填 `"a@x.com,b@y.com"` 时，`b@y.com` 也可 PATCH dev env；通知/统计归属 `a@x.com`。
8. 将 `test_owner` 设为无 TEST 角色成员 → **400**；将 `ops_owner` 设为 DEV 成员 → **400**。

### P1

| 项 | 内容 |
|----|------|
| 后端 | `UpdateBlueprint` stage diff 鉴权 |
| 后端 | revoke → **Global ADMIN** |
| 后端 | metrics/notify 去硬编码 |
| 场景插件 | `multi_app/input.go` contract-driven required owners + **候选池校验** |
| 前端 | 动态 owner 表单 + **按 stage 角色过滤候选** + 完整按钮权限 |

### P2

| 项 | 内容 |
|----|------|
| DB | `StageRollback.owner_snapshots` |
| 产品 | ~~评估 strict 废弃~~ → **已决：删除 edit_mode；默认 plan-key + 可选 stage_freeze** |
| 文档 | 更新 `stage-rollback-design.md` §9.1 为「已实现」 |

---

## 11. 关键文件（预估）

| 路径 | 改动 |
|------|------|
| `server/flow/blueprint/scenario_contract.go` | 新字段 |
| `server/flow/blueprint/stage_owner_auth.go` | **新**（含 `ValidateStageOwnerAssignments`） |
| `server/flow/blueprint/stage_owner_auth_test.go` | **新** |
| `server/flow/blueprint/api/stage_rollback.go` | 鉴权调用 |
| `server/flow/blueprint/api/blueprint.go` | run + update |
| `server/flow/blueprint/impl/blueprint.go` | DiffTouchedStages |
| `scenarios/multi_app.json` | stage_owners |
| `scenarios/multi_app/input.go` | P1 泛化 |
| `web/.../BlueprintReleaseMetaFields.tsx` | 按 stage 角色过滤 owner 下拉 |
| `docs/stage-rollback-design.md` | §9.1 引用本文 |

---

## 12. 已定稿决策（2026-07-24）

| # | 问题 | 决策 |
|---|------|------|
| 1 | Global ADMIN 兜底所有 stage？ | **是**，默认开启 |
| 2 | 无 `stage_owners` 的旧场景 P0？ | **直接 403**，不做 legacy fallback |
| 3 | LEADER 默认可操作所有 stage？ | **否**；ADMIN 已兜底；负责人可**多人**，**第一个为主负责人** |
| 4 | `run-pipeline` 是否要求 stage owner？ | **否**；owner 只管重要配置变更；运行继续由 pipeline `run_roles` 控制 |
| 5 | 是否删除 strict/lenient 双模式？ | **是**；默认 **plan-key 不冻结 stage**；场景可选 **`stage_freeze[]`** 对指定 stage 整段冻结 |
| 6 | stage 负责人候选池？ | **按 stage 角色白名单**（`owner_candidate_roles`，缺省 = `namespace_roles`）；前后端校验，**禁止**全量用户共用下拉；写入 owner = 授予配置权，须收窄 |

---

## 附录 A：AuthorizeStageAction 伪代码

```go
func AuthorizeStageAction(ctx, rec, contract, stage, action) error {
    stage = strings.TrimSpace(stage)
    if stage == "" {
        return badRequest("stage 必填")
    }
    spec, err := RequireStageOwnerSpec(contract, stage)
    if err != nil {
        return err
    }
    if isGlobalAdmin(ctx) {
        return nil
    }
    if action == StageActionRevokeRollback {
        return forbidden("仅平台管理员可撤销打回")
    }
    if allowCreator(spec) && isCreator(ctx, rec) {
        return nil
    }
    if isAnyOwnerEmail(ctx, rec.InputParams, spec) {
        return nil
    }
    if len(spec.NamespaceRoles) > 0 {
        if err := nsauth.CheckUserHasAnyRole(ctx, spec.NamespaceRoles); err == nil {
            return nil
        }
    }
    return forbidden("无权操作阶段「%s」", StageTitle(stage))
}
```

## 附录 B：UpdateBlueprint 协作（stage owner + 不变性）

```
UpdateBlueprint:
  CheckNamespaceMemberFromCtx
  → ValidateStageOwnerAssignments (input owner 邮箱 ∈ 候选池)  // §3.5
  → AuthorizeStageAction (per touched stage)     // 谁
  → GeneratePipelinePlans
  → ApplyBlueprintImmutability
       ├─ always: MergePreserveStartedPlans      // plan-key（默认不冻结 stage）
       └─ for stage in contract.stage_freeze ∩ startedStages:
            MergePreserveStartedStages (per stage) // 可选 stage 冻结
  → Save
```

打回态 PATCH stage-params **仍绕过** PUT 不变性合并，且 **额外**要求 `AuthorizeStageAction(to_stage)` + `needs_reverify`。