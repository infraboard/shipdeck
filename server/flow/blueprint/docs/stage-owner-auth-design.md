# Stage 负责人权限模型设计（devops）

> **状态**：定稿方向（2026-07-24）；实现 Phase 2–3  
> **权威入口**：[`../README.md`](../README.md)  
> **关联**：`stage-rollback-design.md` §9、`contract.go` / `stage_owner.go`

---

## 隔离与角色

| 维度 | 约定 |
|------|------|
| 隔离 | `Namespace` |
| 角色 | `NamespaceRoles` / `OwnerCandidateRoles`（如 DEV / TEST / OPS） |
| 成员准入 | 命名空间成员校验（实现对接 mcenter） |
| 平台兜底 | 平台 ADMIN；不默认授予 LEADER 全 stage 权限 |

---

## 正交规则

| 规则 | 问题 |
|------|------|
| **Stage 负责人** | 谁可改该 stage **重要配置**（打回、env、params、确认完成） |
| **负责人候选池** | 谁可被写入 `owner_param`（指派=授权） |
| **run_roles** | 谁可 **Run**（模板；**不**叠加 stage owner） |
| **Plan-key 不变性** | 已开始 plan 行身份不可改 |
| **Stage 冻结** | `contract.stage_freeze` 可选整段冻结 |
| **Stage gate** | 何时可 Run |

---

## StageAction

配置类：`edit_blueprint` / `patch_stage_params` / `patch_stage_env` / `rollback_from` / `rollback_unwind` / `revoke_rollback` / `confirm_complete`。

**不走** stage owner：`run-pipeline`（仅 namespace + template run_roles）。

---

## AuthorizeStageAction（判定顺序）

1. 平台 ADMIN → 允许  
2. 契约无 `stage_owners[stage]` → **403**（无 fallback）  
3. Creator 且 `AllowCreator` → 允许  
4. 当前用户邮箱 ∈ `ResolveStageOwnerEmails` → 允许  
5. 具备 `NamespaceRoles` 任一 → 允许  
6. 否则 403  

指派负责人时额外 `ValidateStageOwnerAssignments`：每个邮箱须在候选角色池内，且属于当前 Namespace。

---

## 不变性（替代 edit_mode）

- **默认**：plan-key 锁定（已开始不可改 app_id/git_branch）  
- **可选**：`stage_freeze[]` 整段冻结  
- **删除** blueprint 级 strict/lenient 用户选项  

---

## multi_app 契约示例

见 `DefaultMultiAppContract()`：

- `dev` → `dev_owner` + DEV  
- `test` → `test_owner` + TEST  
- `prod` → `ops_owner` + OPS  
- `stage_freeze: []`

完整细节（多人负责人、前端候选池、PUT diff）以实现代码与本摘要为准。
