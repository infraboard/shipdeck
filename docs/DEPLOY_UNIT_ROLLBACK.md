# 部署单元版本回滚

> **状态：已落地**（独立命令、两族状态、选版对照、HTTP 审批、补救分叉；§10 第二轮：执行钉住 digest、选版 20 条、对照双卡、入口 disabled 原因）。  
> **日期**：2026-09-15  
> **用户任务**：把**这一份部署单元**回到某一个曾经成功落地的版本。  
> **用户模型**：单元 + 发版单 + 网关，见 [DEPLOY_DAY2_CONCEPTS.md](./DEPLOY_DAY2_CONCEPTS.md)。不发明 Recovery / RollbackSet。  
> **权威交叉**：[RELEASE_ROLLBACK.md](./RELEASE_ROLLBACK.md)（**发布收回**总册）、[mdeploy/DESIGN.md](../server/mdeploy/DESIGN.md) §3.9 / §4.7；发版单补救 [apprelease/DESIGN.md](../server/mdeploy/apprelease/DESIGN.md) §4.8；统计观察面 [DEPLOY_STATS.md](./DEPLOY_STATS.md)（公式仍以本文 §7 为准）。

---

## 0. 一句话

**版本回滚** = 换**本单元**的制品+配置快照（独立接口、独立权限、独立状态族）。  
**不是**再发一版，**不是**只切流量，**不是**发布会话里的「办结后回开场基线」（那是 [RELEASE_ROLLBACK.md](./RELEASE_ROLLBACK.md)）。

人说的永远是：

```text
把这个单元从「现在线上」回到「某一个曾经成功跑过的版本」
```

版本 = 本单元一条 **`success` 或 `rollback_success`** 的 `ServiceDeploy` 钉住的制品 digest + 配置快照。

---

## 0.1 硬边界（先读，禁止含糊）

同一件事只准有一个主语。下面「是」走本命令；「不是」走右边，禁止互相冒充。

| 人想做 | 是不是本命令 | 走哪 |
|--------|--------------|------|
| 这个单元回到某次成功快照（换镜像/包/配置） | **是** | `POST /deploy_unit/{id}/rollback` |
| 测试直发单槽回上一版 | **是** | 同上（无发版单也能滚） |
| 蓝绿/金丝雀：本槽版本错了，要换回旧快照 | **是** | 本命令；多槽适配器**伴随**恢复基线切流（见 §3） |
| 版本已经对，只是流量打在错槽 | **否** | **会话未办结** → 会话 `switch_traffic` / `promote_weight`。**会话已办结** → 会话「回滚」或发版单补救「只恢复切流」（只 `RestoreBaselineServing`，不写 `ServiceDeploy`）。本页主按钮 disabled：「制品与配置与目标相同，这不是版本回滚」 |
| 发布会话还在进行：切回旧槽 / 金丝雀 0% / 对侧 `deploy.roll` / 取消收口 | **否** | 会话工作台。本命令与发版单补救成员回滚均 **409**：请先办结或取消会话 |
| 发布会话已办结：本服务回到本场开场基线 | **否（发布回滚）** | **会话「回滚」**。权威：[RELEASE_ROLLBACK.md](./RELEASE_ROLLBACK.md) |
| 一张发版单里 **多个服务** 按发版前基线回 | **编排走发版单**；每服务优先会话回滚，否则本命令 | 补救区；见 §0.2 与 [RELEASE_ROLLBACK.md](./RELEASE_ROLLBACK.md) |
| 只改副本、不换版本 | **否** | 运行面「调整副本」（`source=operate`） |
| 取消一次进行中的升级/回滚 | **否** | 该条 `ServiceDeploy` 的取消（升级→`cancelled`，回滚→`rollback_cancelled`） |
| 指标自动回滚 / 回数据库 | **否** | 非目标 |

**版本选版的主入口只有一个：** 单元独立页「回滚到某版」。  
运行面「回上一版」= 同一页，预选「上一与当前有 Diff 的成功记录」。  
**发布场次收回**（办结会话回开场基线、发版单多服务编排）见 [RELEASE_ROLLBACK.md](./RELEASE_ROLLBACK.md)，**不**在本页做形态向导。  
发版单补救 **不是**第二套选版产品，只是多服务编排器（可转调会话 rollback 或本命令）。

**禁止现网那种：** 双槽人被赶走发版单才能滚；直发行上无对照直接 POST。

### 0.2 谁编排、谁执行、谁过门（禁止混写）

| 层 | 管什么 | 不管什么 |
|----|--------|----------|
| **平台** | 权限码 `mdeploy.deploy:rollback`、catalog 两族状态、HTTP 一律执行审批 | 不在回滚命令里 `if env==test` 减免审批 |
| **空间** | 哪些角色包默认带回滚权 | 不另做一套阈值/开关叫「允许回滚」 |
| **环境** | 封网 / 变更窗口 **拦**回滚（`source=rollback`） | `direct_deploy=deny` / 配置须 published / 策略白名单 **不拦** |
| **服务** | 无回滚配置 | 不按 criticality 改命令语义 |
| **部署单元** | **版本选版换版**主入口与执行主语 | 不在单元上手填权重、不顶替会话办结后回滚 |
| **发版单补救** | 多服务按 `stage.baseline` 编排；**关单后不新开**，关单前 `in_progress` 可收尾 | 不是选版产品；不在补救区另做一套对照页 |
| **发布会话** | 进行中的切流 / 钉旧版 / 取消收口；**办结后本服务回开场基线（会话回滚）** | 多服务编排；无会话维护换版仍走单元页 |

补救成员点一次「回滚该服务」时：**若该服务本环境有可回滚会话（`completed`/`rollback_failed`），优先转调会话 rollback**（形态收口完整）；否则按下表 Diff 分叉，禁止无脑两条都跑：

| 该成员相对基线 | 执行 | 产出 |
|----------------|------|------|
| 制品或配置与基线有 Diff | 适配器：有切流形态则先 `RestoreBaselineServing`，再进程内 `RollbackDeployUnit`（目标 = `baseline_service_deploy_id`） | 一条 `rollback_*` 记录；须 `deploy:rollback`；**不再** HTTP 202 |
| 制品+配置与基线无 Diff，切流偏离基线 | **只** `RestoreBaselineServing` | 无 `ServiceDeploy`；不算回滚次数 |
| 无 Diff 且切流已在基线 | 该行 disabled：「已与基线一致」 | — |

全景见 [RELEASE_ROLLBACK.md](./RELEASE_ROLLBACK.md)。

**无发版单、无进行中会话、双槽无 Diff 但切流看起来不对**：单元页仍 disabled（切流不在单元上点）。不发明单元页切流。人只能开会话或先有发版单再补救。

**auto_batch** 与 manual 同一分叉：禁止对无 Diff 成员造 `rollback_success`。

**并发（本单元）**：已有进行中的升级族（`pending|running|paused`）或回滚族（`rollback_pending|rolling_back|rollback_paused`）→ 单元回滚与补救成员回滚均 **409**。失败终态不改写重试，再开一条。

**破窗**：回滚 **不** 用 breakglass 豁免封网。窗口外只能等窗口，或走以后单独设计的紧急策略（非本切片）。

## 1. 现网问题（对照代码）

入口在 `DeployUnitDetailPage`：运行面「回上一版」、部署记录顶栏、成功行「回滚 / 去发版单补救」。

| # | 现网 | 风险 |
|---|------|------|
| 1 | 直发成功行点「回滚」无对照即 `RollbackServiceDeploy` | 回错版 |
| 2 | 列表只有 `ref:tag` | 同 tag 不同 digest、纯配置、回滚记录分不清 |
| 3 | 双槽强制去发版单；单元上看不见切流后果 | 入口分裂 |
| 4 | 无发版单则运行面不露「回上一版」 | 直发维护断路 |
| 5 | 没有按形态的统一命令 | 新 platform 再补丁 |
| 6 | 会话中仍可能露出回滚 | 和正向放量抢执行器 |
| 7 | 回滚终态写成 `success` | 和升级成功同一格；统计掺假 |
| 8 | `POST /service_deploy/rollback` 挂 `release:write` | 能发版就能滚 |

行业（K8s undo / Helm revision / Argo / GitLab Environment / ECS task def）：先列出 revision，并排当前 vs 目标，确认后执行。缺的是这一步，不是新对象。

### 1.1 状态评审：现网不满足

| 层 | 现网 | 升级 vs 回滚 |
|----|------|----------------|
| 部署记录 `status` | `pending/running/paused/success/failed/cancelled`；`rolled_back` **从未写入** | 回滚也写成 `success` |
| 单元 `phase` | 进行中有 `deploying` / `rolling_back`；结束都 `running` | 稳态看不出上一刀 |
| `last_release.outcome` | `succeeded` vs `rolled_back`（靠 `rollback_from_deploy_id`） | 摘要有、记录层没有 |

`status=rolled_back` **废弃**：分不清「这是回滚单」还是「升级事后被撤」。后者会改掉当时已成功的升级，成功率算错。

前端 `web/src/utils/serviceDeploy.js` 自维护 STATUS 文案，无 `service_deploy` catalog。

---

## 2. 统一命令

```text
RollbackDeployUnit
  deploy_unit_id
  to_service_deploy_id     // 本单元 success | rollback_success，且 ≠ 自己
  reason                   // 必填，审计
```

产品名：**回滚到某版**。短链「回上一版」= `?focus=previous`（预选最近一条与当前有 Diff 的成功记录；没有则 disabled「没有可回的版本」）。

必须遵守：

1. **只改本单元快照**（制品+配置）。对端槽制品不顺手改。  
2. 目标仅 `success` | `rollback_success`。进行中 / 失败 / 已取消不可选。  
3. 钉住当时快照：`artifact id/ref/tag/digest` + `config_release_no` / `config_snapshot`。禁止只滚可移动 tag。  
4. 产出 **新** 记录：`deploy_intent=rollback`，状态走 **回滚族**；`rollback_from_deploy_id` = 目标；`replaced_service_deploy_id` = 发起时线上对应的那条成功记录（观测对得上的最近成功；对不上仍写入当时认定的「被撤版」并在计划里标漂移）。  
5. 失败的回滚单不拿来改 status 重试；再滚 = 再开一条（同一目标）。  
6. 本单元已有进行中的升级或回滚（§0.2）：**409**。失败的回滚单保持 `rollback_failed`，禁止改成 `rollback_success`。

### 2.1 状态机：升级族 / 回滚族

`ServiceDeploy.status` = **本条在干什么**。catalog **分组**下发；前端禁止 LABEL 常量。

**升级族** `deploy_intent=forward`（首次上线、版本升级、正向纯配置发布）：

| status | 中文 |
|--------|------|
| `pending` | 待升级 |
| `running` | 升级中 |
| `paused` | 升级暂停 |
| `success` | 升级成功 |
| `failed` | 升级失败 |
| `cancelled` | 升级已取消 |

**回滚族** `deploy_intent=rollback`：

| status | 中文 |
|--------|------|
| `rollback_pending` | 待回滚 |
| `rolling_back` | 回滚中 |
| `rollback_paused` | 回滚暂停 |
| `rollback_success` | 回滚成功 |
| `rollback_failed` | 回滚失败 |
| `rollback_cancelled` | 回滚已取消 |

硬规则：

- 回滚禁止写入升级族任一值（含 `success` / `running`）。写库时 `intent` 与族必须一致。  
- 废弃 `rolled_back`。被撤的升级记录 **保持** `success`。  
- 单元 `phase`：升级中 `deploying`，回滚中 `rolling_back`，两族成功后都可以 `running`。上一刀看 `last_release.outcome`：`succeeded` = 最近终态是升级成功；`rolled_back` = 最近终态是回滚成功（这是单元摘要，**不是**部署记录 status）。  
- 列表状态列直接用上表中文。

---

## 3. 适配器（执行计划，不是第二套命令）

命令只有一个。确认页用中文写出计划。新 `platform/kind` 必须声明 `supports_rollback`，否则 disabled「该形态尚未适配回滚」。

| 形态 | 计划里必须写清 |
|------|----------------|
| K8s 单槽 rolling/recreate/StatefulSet | 按目标快照换镜像+配置并滚动（有序仍 rolling，禁止改 recreate） |
| VM sequential | 按目标包逐台；**不开发布会话**。批间暂停 = 本回滚单 `rollback_paused`，推进走已有 `ServiceDeploy.advance`（须 `deploy:rollback`）。存在**进行中发布会话**时拒绝（会话是别人的放量，不是本单的批间暂停） |
| 蓝绿 / 金丝雀 / 多槽 | **有 Diff**：① 恢复基线切流 ② 再换**本单元**快照（禁止只换制品把流量留在错槽；禁止顺手改对端槽制品）。**无 Diff**：不是本命令（§0.1 / §0.2） |
| 目标快照是纯配置 | 配置号回去，制品按该快照（可与当时 live 相同） |
| 未实现的 platform | 计划生成但 blockers 含未适配 |

**Evaluate**：新来源 `source=rollback`（开工写入 `deploy_control`）。

| 门 | 回滚 |
|----|------|
| 封网 / 不在变更窗口 | **拦**（与发版、operate 相同；破窗不豁免） |
| `direct_deploy=deny` / 配置须 published / 策略白名单 | **不拦**（回到已成功快照，不是直发新版） |

与 `source=operate` 同类「只过窗口」，但权限、审批、状态族都不是扩缩。

进行中发布会话：**拒绝**本命令与补救成员回滚（会话内切回/钉旧版是会话动作）。破窗不豁免窗口。

---

## 4. 选版对照（独立页，必须够）

缺关键字段或 blockers 非空 → 主按钮 disabled + 原因。

### 4.1 当前线上（左，只读）

以**观测**为准，部署记录作对照：

单元名 / 环境 / platform·kind / 槽角色 / 是否承接 / 对端名 / 制品 ref:tag + digest / 配置发布号 / 副本就绪 / 最近成功记录时间与操作人 / 发版单或会话链接。

若观测 digest 与最近成功记录不一致：对照卡标 **漂移**，仍允许选更旧目标回滚（回滚就是为了修），确认文案必须出现「线上与最近成功记录不一致」。

### 4.2 目标（右，随选择变）

同上 + 当时策略与执行器 / 配置快照摘要 / Diff（制品、digest、配置号）。自身是回滚成功要标「该版本由回滚落地」。

无 Diff → 主按钮原因见 §0.1，多槽可给次按钮「去发版单恢复切流」（有发版单时）。

### 4.3 列表

本单元 `success` | `rollback_success`，新→旧，默认 20。标记：当前 / 发版基线 / 不可选原因。回滚成功行不得显示成「成功」。

不可选：失败与进行中、与自己、制品已不可拉取、未适配、快照无 digest 且无法解析。

### 4.4 计划三句

1. 流量：不变 / 切回 {槽} / 金丝雀回基线权重。  
2. 制品与配置：全量换版写「从 A 回到 B」；**纯配置**写「制品不变，配置从 X 回到 Y」；**仅 digest**写 digest 前后（配置不变）。  
3. 落地：K8s 滚动 / 逐台 N 批（批间暂停在本回滚单推进）/ native / pipeline。

主按钮：**回滚到此版**。二次 `Modal.confirm` 只复述 digest，不算复杂表单。

---

## 5. 界面 IA

```
/ops/deploy-units/:id/rollback
  ?to=<service_deploy_id>
  ?focus=previous
```

Hero + 无 Tab：对照双卡 + 计划 Alert + 版本列表 + 主操作。不新 Tab。部署记录成功行改为跳本页 `?to=`。

| 现网 | 改为 |
|------|------|
| 运行面「回上一版」 | 本页 `?focus=previous`；无发版单也要有（有可回版本时） |
| 部署记录顶栏「回上一版」 | 同上 |
| 成功行「回滚」 | 本页 `?to=`，禁止行内 POST |
| 双槽「去发版单补救」 | **不再当单单元版本回滚主路**。多服务按基线回、或无 Diff 只恢复切流，才留在发版单 |
| 发版单成员「回滚」 | 按 §0.2 分叉：有 Diff 进程内调本命令；无 Diff 只恢复切流。不另做选版页 |

无回滚权：入口可见计划（`deploy:read`），主按钮「没有回滚权限」。

---

## 6. 接口与权限

回滚 ≠ 再发一版。现网挂 `release:write` 必须拆掉。

| 能力 | 权限 |
|------|------|
| `GET .../rollback_plan` | `mdeploy.deploy:read` |
| `POST /deploy_unit/{id}/rollback` | **`mdeploy.deploy:rollback`**（sensitive，Agent **high**）+ Audit + **RequiredApproval** |
| 正向部署 | `deploy:write` **不含**回滚 |
| 发版会话 | `release:write` **不含**回滚 |

角色：空间管理员、`ROLE_BIZ_OPS`、admin 默认有；仅 `deploy:write` 的研发默认无。

**审批：** 对外 HTTP **一律**须执行审批（含测试）。不在本文开环境豁免。  
**进程内**（发版单补救 / auto_batch，操作者已有回滚权且人在补救区确认过）：直接 `RollbackDeployUnit`，**不再**发第二张 202 票。

```
GET  /api/devops-server/v1/deploy_unit/{id}/rollback_plan?to_service_deploy_id=
POST /api/devops-server/v1/deploy_unit/{id}/rollback
     { to_service_deploy_id, reason }
```

禁止用 `POST /service_deploy` 靠 body 猜。旧 `POST /service_deploy/rollback`：改挂回滚权并 **对外废弃**（双槽继续 400）。补救禁止打这条对外 API。

catalog：`deploy_intents`、`deploy` 状态（分组）、`rollback_blockers`、`deploy_source`。

---

## 7. 统计事实（观察面后做，入口见 [DEPLOY_STATS.md](./DEPLOY_STATS.md)）

意图与状态族一致；血缘用 `replaced_*`，不改旧升级记录的 status。

维度：`namespace, app_id, service_id, environment_id, deploy_unit_id, platform, kind, release_shape, deploy_intent, deploy_source, status, started_at, finished_at, create_by`。

事件：升级 `service_deploy.created` → `succeeded|failed|cancelled`；回滚 `service_deploy.rollback` → `rollback.succeeded|failed|cancelled`。禁止回滚终态只报「部署成功」。

索引：`(namespace, deploy_intent, status, finished_at)`、`replaced_service_deploy_id`、`rollback_from_deploy_id`、`(environment_id, finished_at)`。

| 指标 | 公式 |
|------|------|
| 部署次数 | 升级族终态（不含回滚族） |
| 部署成功率 | `success` / (`success`∪`failed`) |
| 部署失败率 | `failed` / 同上 |
| 取消次数 | `cancelled` |
| 回滚次数 | 回滚族终态 |
| 回滚成功率 | `rollback_success` / (`rollback_success`∪`rollback_failed`) |
| 回滚率 | `rollback_success` / `success` |
| 变更失败率 | 被某次 `rollback_success.replaced_*` 指向的 **升级** `success` / 全部升级 `success` |

`replaced_*` 若指向另一条 `rollback_success`（连滚两次）：**不计入**变更失败率（那不是一次升级失败）。会话切流不进回滚率。

---

## 8. 非目标

- Flagger / SLO 自动回滚  
- 一键回整张发版单全部服务而不走补救编排  
- 回滚时改副本/资源规格  
- 实例 Tab 回滚；新 Tab「版本」  
- 本切片做统计仪表盘  
- 把「只恢复切流」做进本命令（那是补救/会话的切流动作）  
- 为测试环境减免执行审批（以后若要，改审批策略，不在回滚命令里 `if env`）  
- 用 breakglass 豁免封网做回滚

---

## 9. 落地顺序

1. ~~本文边界冻结。~~  
2. ~~catalog 状态两族 + `deploy_intent` + `replaced_*` + `mdeploy.deploy:rollback`；废弃 `rolled_back`。~~  
3. ~~`rollback_plan` + 独立页；`POST /deploy_unit/{id}/rollback`（审批 + `source=rollback` 只过窗口）。~~  
4. ~~删除行内 POST；旧 API 对外废弃。~~  
5. ~~多槽：有 Diff 才伴随切流；无 Diff 指向会话或发版单只恢复切流。发版单成员按 §0.2 分叉。~~  
6. ~~sequential：本单 `advance`（`CanonicalStatus` 识别 `rollback_paused`），不开会话。~~

验收：demo 单元对照页可读计划并提交；HTTP 一律 202。真正换版须铃铛批准后用 ticket 重放，记录为 `rollback_success`，`last_release.outcome=rolled_back`。不新造发版矩阵。

---

## 10. 加强设计（架构 + 用户双维审查，2026-09-15）

首轮落地后对照本文的缺口与加固。**不发明新对象**；只补权限、冲突语义、钉住快照（含执行层）、选版对照与入口原因。

### 10.1 审查结论（首轮 / 第二轮缺口，现均已落地）

| 维 | 当时已够 | 当时不够 → 现状态 |
|----|------|------|
| **架构** | 一命令、两族状态、HTTP 审批、进程内补救、`source=rollback` 只过窗口、统计口径、创建时 Pin 字段 | 执行跟 live tag / 流水线 live 配置 / 候选过窄 / 无 digest 未拦 → **R10–R16 已落地** |
| **用户** | 独立选版页、入口跳转、无行内 POST、补救 Diff 分叉文案 | 对照非左右卡、`?to=`、权限竞态、入口无原因、列表无 digest → **R17–R22 已落地** |

### 10.2 加固项（按严重度）— 首轮加强，已落地

| # | 层 | 做法 |
|---|-----|------|
| R1 | 权限 | 补救成员 `…/rollback` **RequiredPerm=`mdeploy.deploy:rollback`**（有 Diff 才真正换版；无 Diff 只恢复切流也走同一敏感入口，避免 release:write  alone 绕过） |
| R2 | 权限 | `advance` / `cancel`：若该条 `EffectiveIntent=rollback`，额外要求 `deploy:rollback`（handler 校验；路由仍可保留 release:write 给升级族） |
| R3 | 冲突 | `active_session` / `in_flight` 执行时 **409 Conflict**；计划里仍用 blocker 给 UI |
| R4 | 审计 | 回滚启动失败事件一律 `service_deploy.rollback.failed`，禁止冒充升级失败 |
| R5 | 钉住（创建） | 回滚创建优先目标记录的 `artifact_digest` + `ConfigSnapshot`；禁止用 live Observe/PackageRef 覆盖目标 digest；不因创建改写目标 `ConfigReleaseNo` |
| R6 | 补救 UX | 成员行带 `version_diff`（只读水合）：有 Diff→「回滚到基线版」；无 Diff→「只恢复切流」；已终态 disabled 原因保留 |
| R7 | 文案 | 发版单补救提示改为：单单元有 Diff 走单元选版页；多服务 / 无 Diff 切流走本区 |
| R8 | 对照页 | 当前侧补环境、platform·kind；目标侧补 Diff 芯片（制品 / digest / 配置） |
| R9 | 会话 | 批候选终态集合含 `rollback_success\|failed\|cancelled`（与 `isTerminalDeployStatus` 对齐） |

### 10.3 第二轮审查（架构 + 用户）仍缺 → 本轮落地

对照代码后：**命令主语、两族状态、HTTP 审批、补救分叉、创建时 Pin 字段**已经够。真正会让人「以为滚回去了、线上还是新 tag」的洞在执行层；真正会让人「找不到可回版本 / 看不懂为什么不能点」的洞在选版与入口。

| # | 维 | 缺口 | 做法 |
|---|----|------|------|
| R10 | 架构 | Native 执行器用 `ref:tag`，**不读钉住的 digest**。同 tag 可变 digest 时回滚等于再拉 latest | `PinnedImage(ref, tag, digest)`：有 digest 则 `repo@sha256:…`；K8s native 与 Pipeline `image` 参数都走它 |
| R11 | 架构 | 流水线回滚仍 `PreviewEffectiveConfig` **当前 live**，配置钉不住 | 回滚且有 `config_release_no` → Preview 该发布号；无发布号则 **不**叠 live 配置 |
| R12 | 架构 | 创建时若 Pin 为空仍先 `buildConfigSnapshot(live)`，空 Pin 会留下 live 快照 | 回滚意图禁止用 live 预览填 ConfigSnapshot |
| R13 | 架构 | 候选只扫最近 20 条**任意状态**；失败多时旧成功版消失 | 扫最近 80 条，收满 **20 条** `success\|rollback_success`（中间失败行仍展示且不可选） |
| R14 | 架构 | 无 digest 仍可选；执行时 `resolveArtifactSelection` 会拿 **live digest** | 无 digest（且 tag 也不是 `@sha256`）→ blocker `snapshot_missing`，不可选、不可执行 |
| R15 | 架构 | 目标制品已下架仍能提交 | 选中目标时校验 `IsDeployable`；否 → `artifact_unavailable` |
| R16 | 架构 | 漂移用 `PackageRef`（多为 `repo:tag`）对比 snapshot digest，**几乎总是误报漂移** | 只从镜像串抽 `@sha256` 比 digest；没有 digest 才比 tag |
| R17 | 用户 | 对照页上下叠，不是左当前 / 右目标 | 双卡并排（窄屏再叠） |
| R18 | 用户 | 选用不写 `?to=`，刷新丢选择 | `router.replace({ query.to })` |
| R19 | 用户 | `hasPerm` 在 authz 未 load 时当没权，主按钮闪「没有回滚权限」 | 未 load 显示「正在确认权限…」；loaded 后走 `permDenyReason` |
| R20 | 用户 | 运行面「回上一版」永远可点；部署记录 CTA `canGo=true` 且 block 为空 | 进行中会话 / 不足两个可回快照 → disabled + 原因；权威仍以对照页为准 |
| R21 | 用户 | 部署记录制品列只有 `ref:tag` | 附 `spec_snapshot.artifact_digest` 短显 |
| R22 | 用户 | 当前侧缺副本就绪、发版单/会话链；目标侧缺环境；逐台计划没写清暂停 | 补字段；VM 计划写「批间暂停在本回滚单上推进」 |

**仍冻结、不发明：** Recovery 对象、平台回滚大盘、用 breakglass 豁免封网、把「只恢复切流」做进本命令、环境减免审批。

### 10.4 本轮落地状态

| 项 | 状态 |
|----|------|
| 平台 catalog 声明 `supports_rollback` | **已落地**：`DeployUnitCatalog.rollback_support` + `UnitSupportsRollback` |
| 「已与基线一致」切流检测 | **已落地**：水合 `traffic_aligned`；无 Diff 且基线槽已承接 → skipped / UI disabled |
| 服务层旧 `RollbackServiceDeploy` | **已硬废弃**：调用即 400；HTTP 壳保留 |
| R10–R16 执行层 | **已落地**：`PinnedImage`；回滚 Preview 钉发布号 / 不叠 live；创建禁 live ConfigSnapshot；候选扫 80 收 20；`snapshot_missing` / `artifact_unavailable`；digest-only 漂移 |
| R17–R22 对照与入口 UX | **已落地**：双卡并排、`?to=` 同步、authz「正在确认权限…」、入口 disabled 原因、制品 digest 短显、副本/发版链/VM 批间暂停句 |
| 候选行标记「发版基线」 | **已落地**：`DescribeRollbackPlan` API 层按 `LastRelease.application_release_id` → stage.baseline 标注 `is_release_baseline`；对照页 Tag |
| 计划句分型 | **已落地**：纯配置 / 仅 digest / 全量换版用不同中文 |
| `LastReleaseOutcomeFromDeploy` 旧数据兼容 | 保留，不删 |

**§10.3 第二轮审查项已全部落地；仍冻结不发明 Recovery / 平台回滚大盘 / breakglass 豁免封网。**
