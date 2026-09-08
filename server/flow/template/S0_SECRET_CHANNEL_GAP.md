# P0.3 Secret 通道 S0 缺口清单

> 产出阶段：P0（基线）。**本阶段只列必改点，不改 Agent 代码。**  
> 消费阶段：P1b（Secret S0 单测 + 落盘修复）。  
> 契约权威：`PLATFORM_SCOPE_DESIGN.md` §5.5.5 / §5.5.5b；`agent/DISPATCH_DESIGN.md`「Secret 禁止写入 Pipeline SharedDir」。

## 1. 目标契约（S0）

| # | 不变量 | 验收 |
|---|--------|------|
| S0-1 | `input_params_sealed` **永不**落盘（不进 SharedDir、不进 Task 私有 workspace 明文 env 文件） | 单测 |
| S0-2 | `InjectEnv` 写入的 env 文件（当前 `workspace/intput.env`）**不含** Secret 明文键 | 单测 |
| S0-3 | Pipeline **SharedDir** 仅数据（源码/制品/缓存产物）；**禁止** Secret 文件或明文 env | 文档 + 抽样插件 + 单测 |
| S0-4 | Docker/进程 env：允许控制面密封下发后在 Agent 内存解封注入；文件通道与 SharedDir 仍遵守 S0-1~3 | 联调 |

## 2. 现状抽样（代码证据）

| 位置 | 行为 | 风险 |
|------|------|------|
| `agent/script/runner.go` `InjectEnv` | 注入 `WORKSPACE` / `SHARED_DIR_ABS` 等后调用 `applyEnvFileVars` | 凡进入 `in.envVars` 的键都会落盘 |
| `agent/script/env_file.go` `applyEnvFileVars` | 写 `{workDir}/intput.env`（Task **私有** workspace，非 SharedDir） | 若控制面把 Secret 明文塞进 envVars → **明文落盘**（S0-2 违规） |
| `agent/script/interface.go` | `SetEnv` / metadata SharedDir | SharedDir 路径与 env 文件路径分离；需保证 Secret 不会被脚本再 `cp` 到 SharedDir |
| 控制面 `task.InputParamsSealed` | `gorm:"-"`，落库前 `ClearInputParamsSealed` | 库侧 OK；下发路径须保证解封只进内存/密封帧 |
| `DISPATCH_DESIGN` | Fabric 禁止未密封 Secret | 总线侧 OK；与 Agent 落盘是正交缺口 |

## 3. P1b 必改点（按优先级）

1. **Agent `InjectEnv` / `applyEnvFileVars`**：落盘前过滤 Secret 键（或白名单仅非敏感标准变量）；Secret 仅进程 env / 密封通道。  
2. **控制面下发**：确认展开 Secret 后进入 `input_params_sealed`，明文不进可序列化 env 文件字段。  
3. **单测（建议名）**  
   - `SecretEnvNeverWrittenUnderSharedDir`  
   - `InjectEnvFileContainsNoSecretKeys`  
   - `InputParamsSealedNotPersistedToDisk`  
4. **插件抽样**：`git_clone` / `image_build` / 使用 `${secret:…}` 的模板步骤 — 确认文档与 examples 不把 token 写 SharedDir。  
5. **配额/Eligible 开闸前**：本清单 1–3 为 **P1c blocker**（见设计 §13.8）。

## 4. 非本清单（推后）

| 项 | 阶段 |
|----|------|
| S1 TokenBroker 短时令牌 | P2 |
| S2 L3+ 禁上平台机 | P2 |
| 多 pool / 强沙箱 | P3 |

## 5. 退出标准（P0.3）

- [x] 本文件落库并挂到 `PLATFORM_SCOPE_DESIGN` / template README  
- [x] P1b：`applyEnvFileVars` 过滤 `EnvFileDenyKeys`；控制面 `secret_env_deny_keys` 打标；单测 `TestInjectEnvFileContainsNoSecretKeys` / `TestSecretEnvNeverWrittenUnderSharedDir`
- [ ] 插件抽样 examples 评审（持续）
- [ ] P1c 开闸前再确认 S0-1~3 在联调环境绿
