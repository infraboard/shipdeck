# 发布回滚（Release Rollback）

> **状态：设计定稿（S0–S5 已落地编码）**  
> **日期**：2026-10-01  
> **权威级别**：发布域「往回收」的**产品与 IA 总册**。换版执行细节仍以 [DEPLOY_UNIT_ROLLBACK.md](./DEPLOY_UNIT_ROLLBACK.md) 为准；发版单补救字段以 [apprelease/DESIGN.md](../server/mdeploy/apprelease/DESIGN.md) §4.8 为准。  
> **交叉**：[mdeploy/DESIGN.md](../server/mdeploy/DESIGN.md) §4.7、[release_session/README.md](../server/mdeploy/release_session/README.md)。

---

## 0. 产品语义（先统一心智）

人只认三句话：

```text
1. 这场发布还在进行 → 取消/失败会把流量收回，不能停在中间态
2. 这场发布已经办结 → 还可以在本会话点「回滚」，按本场形态回到开场基线
3. 一张发版单多个服务 → 在发版单「回上一版」里编排；每个服务的形态收口仍进自己的会话
```

**定稿主叙事：「完成的会话允许回滚」。**  
办结不是「会话作废」；办结是「正向段结束」，回滚是同一会话的**第二段生命周期**。  
不另开 `rollback_session` 资源，不另做回滚工作台菜单。

### 0.1 术语对照（禁止混用同一英文词指不同主语）

| 口语 / UI | 资源 | 状态或字段 | 含义 |
|-----------|------|------------|------|
| 会话「回滚中」 | **ReleaseSession** | `status=rolling_back` | 办结后回滚进行中 |
| 会话「已回滚」 | **ReleaseSession** | `status=rolled_back` | 本场已回到开场基线（会话终态） |
| 会话「回滚失败」 | **ReleaseSession** | `status=rollback_failed` | 办结后回滚未完成，可重试 |
| 阶段「回滚中」 | **ReleaseStage** | `status=rolling_back` | 发版单该环境补救进行中 |
| 补救成员「回滚中/已回滚/失败」 | **RemediationMember** | `pending\|rolling\|done\|…` | 编排行进度 |
| 部署「回滚成功」 | **ServiceDeploy** | `status=rollback_success` | 回滚族部署终态（**不是**会话 status） |
| 单元「上次发布=已回滚」 | **DeployUnit.last_release** | `outcome=rolled_back` | 单元摘要，指向最近回滚部署 |
| 发版单关单「已回滚」 | **ApplicationRelease** | `outcome=rolled_back` | 关单结果，不是会话 status |

**「办结」vs「关单」（禁止混用）**：

| 词 | 主语 | 含义 |
|----|------|------|
| **办结** | **ReleaseSession** `complete` → `completed` | 本场正向段结束；**不是**作废；之后仍可路径 B 回滚 |
| **关单** | **ApplicationRelease** → `completed`/`aborted`/`failed` | 发版单结束；**不再新开补救**；已 `in_progress` 的补救可收尾 |
| **补救办结** | Remediation `complete` | 阶段落到 `failed`（正向未通过、已收口），不是会话 `rolled_back` |

**写文档/代码时必须带主语**：写 `session.status=rolled_back`，禁止裸写「rolled_back」让读者猜是会话、单元还是发版单。

### 0.2 与「部署单元版本回滚」的一句话边界

| | **发布回滚**（本文） | **单元版本回滚**（DEPLOY_UNIT_ROLLBACK） |
|--|---------------------|------------------------------------------|
| 用户问题 | 这场发布怎么收回去？ | 这个单元换回哪次成功快照？ |
| 主语 | 会话 / 发版单编排 | 部署单元 |
| 是否选任意历史版 | **否**（只回开场/阶段基线） | **是**（对照页选版） |
| 是否含形态逆放量 | **是**（权/槽/灰度/容量） | 仅适配器可伴随切流，不做人控放量 |

二者可在一次用户动作里衔接（会话回滚步内调用 `RollbackDeployUnit`），但**产品入口与权限叙事不合并**。

---

## 1. 归属层与主入口（IA）

| 层 | 管什么 | 谁改 | 谁只读 | 主入口 |
|----|--------|------|--------|--------|
| **平台** | 权限 `release:write` / `deploy:rollback`、catalog、执行审批 | 平台治理 | 全员 | catalog / 系统权限 |
| **空间** | 是否允许 `auto_batch` 补救（已有发版策略） | 空间管理员 | 发版人 | 空间交付 → 发版策略 |
| **环境** | 封网/变更窗口拦**换版**步 | 环境策略 | — | 环境管控 |
| **发版单** | 多服务按 `stage.baseline` **编排**；阶段 `rolling_back` | 发版人 | 观察 | 发版单环境卡「回上一版」Hub |
| **发布会话** | **单服务**本场正向 + **办结后回滚**；取消收口；过程时间线 | 发版人 | 观察 | 会话详情主按钮 |
| **部署单元** | **无「可回滚会话」时**的维护换版；回滚族 `ServiceDeploy` 执行 | 运维 | — | 单元独立页「回滚到某版」 |

### 1.1 一职责一入口

| 用户任务 | 主入口 | 其它地方最多 |
|----------|--------|--------------|
| 本场未关：取消/失败并收口切流 | **会话** cancel / fail | 发版单摘要「会话已取消」 |
| 本场已办结：按开场基线收回本服务 | **会话**「回滚」 | 发版单成员行 → 跳会话 |
| 本环境多服务一起回发版前 | **发版单成员服务进度**（阶段卡「回上一版」只负责发起） | 行操作回滚 / 表头「完成补救」；跳**本场会话** |
| 无发版单、且无办结待回滚会话：单单元换历史版 | **单元页**回滚 | — |
| 只看回滚部署是否成功 | **会话**子部署 / 时间线 | 发版单成员列不重复铺回滚部署 |

**禁止**：另开独立「补救表」与成员进度双轨；发版单补救区再复制一整套蓝绿/金丝雀向导；单元页冒充「会话放量撤回」；另做 `rollback_session` 列表页。

### 1.2 入口冲突裁决（写死）

```text
同服务 × 同环境：
  存在 status ∈ {open, awaiting_user, rolling_back} 的会话
    → 单元版本回滚 409；补救成员回滚若未走会话转调亦 409（进行中正向）
  存在 status = completed | rollback_failed 的会话（可回滚且未被后续**正向**发布覆盖）
    → 单服务收回：人应点会话「回滚」；发版单补救转调该会话
    → 单元页「回滚到某版」：仍允许选**任意**历史版（维护），但 UI 提示「本场办结回基线请用会话回滚」
  无上述可回滚会话（含已被后续正向发布覆盖）
    → 单元页是版本换版主入口；发版单补救直接调单元命令（或只切流）
```

**覆盖判定**：仅同单元上、本场之后的 `forward`+`success` 算覆盖。补救/单元产生的 `rollback_*` **不算**覆盖，否则补救第一轮单元回滚会把自己踢出路径 B。

发版单补救 **in_progress** 与会话 **rolling_back** 同时存在时：以补救编排为锁；会话 rollback 仅允许被补救转调或与补救同一成员串行，禁止用户两边同时点。

---

## 2. 概念边界（禁止混写）

| 人想做 | 是不是「发布回滚」 | 走哪 |
|--------|-------------------|------|
| 会话进行中：金丝雀权收回、蓝绿切回开场槽、灰度删规则 | **是（中途收口）** | 会话 cancel/fail（先 `RestoreBaselineServing` 再关单） |
| 会话已 `completed`：本服务回到**本场开场基线** | **是（办结后回滚）** | 会话 `POST .../rollback` |
| 发版单阶段：多个服务按冻结基线回 | **是（编排）** | 发版单补救；成员优先转调会话 rollback，无会话则单元命令 |
| 单元维护：选任意历史成功快照换版 | **否（版本回滚命令）** | `POST /deploy_unit/{id}/rollback` |
| 版本已对、只是流量错槽（会话已 `completed`） | **是（只恢复切流）** | 会话 rollback 的无 Diff 分支；或补救无 Diff 分叉 |
| 会话已 `cancelled`/`failed`，仍有残余不一致 | **补救或单元**，不是会话「回滚」按钮 | 发版单「回上一版」或单元页 |
| 指标自动回滚 | **否** | 非目标 |

### 2.1 两种基线（必须同时理解）

| | **会话开场基线** | **发版单 `stage.baseline`** |
|--|------------------|----------------------------|
| 何时钉 | 创建会话时抄阶段 baseline + 钉接流槽/权/蓝绿主侧副本 B | `open-execution` 前 CaptureBaseline |
| 内容 | 槽、权、容量 B、本场目标制品、可选 `baseline_service_deploy_id` | 每成员 `baseline_service_deploy_id` + 槽 |
| 办结后会话回滚目标 | **切流/容量以会话开场为准** | **换版指针优先阶段 baseline 该服务行**；会话未抄到则回退读阶段 baseline |
| 补救编排目标 | — | **只认阶段 baseline** |

**冲突裁决（钉死）**：

1. **换哪版制品**：`stage.baseline.members[service].baseline_service_deploy_id`（若空则会话开场记下的 deploy id；再空则不可回滚换版，只允许切流收口）。  
2. **切回哪槽/什么权**：会话 `progress.baseline_primary_slot_role` / 开场权 0 约定。  
3. **旧会话（无开场基线字段）**：`rollback_available=false`；disabled 原因「本场未记录开场基线，请用发版单回上一版或单元页」；补救仍可用阶段 baseline。

---

## 3. 会话状态机（含办结后回滚）

```text
open / awaiting_user
    │
    ├── complete  → completed
    │                 │
    │                 └── rollback → rolling_back → rolled_back
    │                                    └──（步失败）→ rollback_failed（可再 POST rollback）
    │
    ├── cancel →（先收口接流）→ cancelled     ← 不再提供「回滚」主按钮
    └── fail   →（先收口接流）→ failed        ← 同上
```

| `ReleaseSession.status` | 含义 | 主按钮 |
|-------------------------|------|--------|
| `completed` | 正向办结成功 | **回滚** |
| `rolling_back` | 办结后回滚进行中（**计入活跃锁**） | 观察 / 看回滚部署 |
| `rolled_back` | 已按开场基线收回（本场终态） | 只读 |
| `rollback_failed` | 回滚未完成 | **重试回滚** |
| `cancelled` / `failed` | 中途结束（取消时已应收口） | 无「回滚」；残余走补救/单元 |

**谁算 IsActive（并发锁）**：`open` | `awaiting_user` | `rolling_back`。  
仅上述状态 **409** 拦：同单元新开正向会话、单元版本回滚、非转调的补救成员回滚。

**`completed` / `rollback_failed` 不挡下一场正向发布（钉死）**：

```text
正常 CD：v1.1 会话 completed → 新建发版单发 v1.2 → 允许
禁止：把「未 rolled_back」当成活跃锁，否则每场成功发布都要先回滚才能发下一场（破坏连续交付）
```

**旧会话「回滚」何时失效（覆盖规则）**：

```text
同 deploy_unit：若之后又有成功的正向部署 / 新会话办结
  → 旧会话 rollback_available=false
  → disabled 原因：「后续发布已覆盖本场，请用发版单回上一版或单元选版」
  → 避免按过期开场基线把更新的线上版本拽回去
```

判定「被覆盖」初版：同单元存在 `create_at` 更晚且 `status∈{success,rollback_success}` 的部署，或存在更晚创建且已 `completed|rolling_back|rolled_back|rollback_failed` 的会话。细则可收紧，语义不变。

**Catalog**：会话状态补 `rolling_back` / `rolled_back` / `rollback_failed`；`completed` hint =「正向已办结，可回滚到开场基线（未被后续发布覆盖时）」。

---

## 4. 四条执行路径

### 4.1 路径 A — 中途收口（cancel / fail）

**场景**：灰度已 50%、金丝雀半权、蓝绿分批中途 —— 用户点取消。

```text
1. RestoreBaselineServing（多槽→weight 0；蓝绿→baseline_primary_slot）
2. 对齐 is_active / 写 TrafficOp（挂 release_session_id）
3. 灰度：markDelete 白名单 + 清 tag + 可释放临时槽
4. 会话 → cancelled | failed
5. 过程事件：abort_restore / whitelist_deleted / …
```

收口失败 → **整笔 cancel/fail 失败**，会话保持活跃。禁止「会话已关、流量仍 50/50」。  
蓝绿中途：至少接流正确；容量逆收能做则做（S3），做不到在事件里写明「容量未收回，请会话外处理」。

### 4.2 路径 B — 办结后回滚（产品主叙事）

**场景**：`completed`（或 `rollback_failed`），线上已是本场版本，要回到开场基线。

```text
POST /release_session/{id}/rollback
  前置：status=completed|rollback_failed
       rollback_available=true（有开场基线或可回退到阶段 baseline；且未被后续发布覆盖）
       无同单元进行中部署；调用方 release:write
       换版步另校验 deploy:rollback + 窗口/审批（与单元命令同一套，禁止双标准）

status → rolling_back

按 session_type（及 release_phase）逆流程：

  canary / 灰度切主后
    → PromoteWeight(0) + 主槽 is_active
    → 有制品/配置 Diff → RollbackDeployUnit(to=基线 deploy)
    → 过程事件 + 子部署（release_session_id=本会话）

  blue_green
    → 切回开场主侧（SwitchTraffic 或按 Ready 收权）
    → 按开场容量信封逆扩缩（分步可观察；S3）
    → 有 Diff → RollbackDeployUnit
    → 过程事件

  direct / sequential
    → 有 Diff → RollbackDeployUnit；无 Diff → 直接成功

  gray（仅白名单、未切主）
    → 规则应已删；无 Diff → 直接成功

成功 → rolled_back；步失败 → rollback_failed（保留已产生的 TrafficOp/Deploy 供链接）
```

**Diff 分叉**（与 DEPLOY_UNIT_ROLLBACK §0.2 同构；**接流槽 live 制品**相对基线，禁止只看旁路槽最新成功部署）：

| 相对基线 | 动作 |
|----------|------|
| 制品或配置有 Diff | 先恢复切流（若需要），再 `RollbackDeployUnit`（目标尽量 remap 到接流槽同制品成功部署） |
| 无 Diff、切流偏离 | 只 `RestoreBaselineServing` |
| 无 Diff 且切流已齐 | 幂等 → `rolled_back` |
| 误标 `rolled_back` 但接流仍有 Diff | 降为 `rollback_failed`，允许同会话再 `POST /rollback` |

### 4.3 路径 C — 发版单多服务编排（补救）

**场景**：多服务整环境回发版前；或阶段回退要求下游先还原。

```text
发版单「回上一版」→ Remediation（manual | auto_batch）
  每个成员：
    若存在可回滚会话（completed|rollback_failed）→ 转调路径 B
    否则 → Diff 分叉：RestoreBaselineServing ± RollbackDeployUnit
  读时对账：rollback_success → 成员 done，回填 service_deploy_id
  成员服务进度：发布状态=补救态；行操作=回滚/重试/只恢复切流；表头=完成补救
  CompleteRemediation → 阶段 status：rolling_back → failed
       （定稿保持 failed，与现网一致；表示「本环境正向未通过、已补救收口」）
  发版单关单可选 outcome=rolled_back
```

**补救不是第二套页面**。发起用环境卡「回上一版」弹窗；执行与收口全部在「成员服务进度」。形态步骤仍在会话。

### 4.4 路径 D — 单元维护换版

无「可回滚会话」、无活跃会话锁时：单元页选历史成功快照。  
有活跃锁（含 `rolling_back`）→ 409。

---

## 5. 观察面（状态必须一致）

### 5.1 硬规则

1. **`ServiceDeploy.status=rollback_success` 与补救/会话「回滚失败」禁止长期并存。**  
   读时对账：指向基线的成功回滚部署 → 成员 `done` / 会话可升 `rolled_back`，并回填部署 Id。  
2. **凡产生回滚部署，必须有链接**：挂在**本场会话**子部署 / 时间线；**不**在发版单成员「发布状态」列再铺「回滚部署」。  
3. **过程时间线在会话**：正向 + 收口/回滚同一条轴。  
4. **发版单成员「发布状态」**：补救态或会话回滚态优先于正向「已成功」；灰度/正式行都盖（overlay 不限 formal）。  
5. **补救操作面唯一**：行操作回滚 / 表头「完成补救」；不另开补救表。  
6. **同阶段只允许一条进行中补救**：再点「回上一版」→ 400，去成员行重试/完成。

### 5.2 展示映射（发版单成员列）

**观察期** = 本阶段存在 `status∈{pending,in_progress}` 的补救单，或阶段 `status=rolling_back`。
仅此窗口用回滚脸盖住「发布状态 / 制品部署」列。

**补救办结后**：`member_executions` **不再** overlay 该补救；回滚只留在 `remediations[]` / 事件 / 会话详情。

**打回后再访本阶段**：视为**新一轮正向发布**（清执行面含补救引用与成员当前会话指针；**终止**该阶段及下游活跃补救为 `aborted`；绑定/基线保留）。
- 接流槽已是本轮绑定制品 → 免发 / 已对齐，可保留上次会话，不必凑数再发。
- 绑定已换且未到接流槽 → 重置发布脸为未开，等本轮去发布；旧会话的已成功 / 已取消 / 已回滚不算本轮。
水合 overlay 仅当阶段仍为 `rolling_back` 且补救活跃。

| 来源态 | 展示 |
|--------|------|
| 观察期 · 补救 rolling / 会话 rolling_back | 回滚中 + **本场会话**链接；行操作「回滚中…」；观察进会话 |
| 观察期 · 补救 failed / 会话 rollback_failed | 回滚失败 + 本场会话；行操作「重试回滚」 |
| 观察期 · 补救 done\|verified / 会话 rolled_back | 已回滚 + 本场会话（回滚部署只在会话详情） |
| 观察期 · 补救 skipped | 已与基线一致（无 Diff 且接流已对齐时不占行操作） |
| 观察期 · 制品列 | 「已回基线 / 仍为本发版」= 接流槽相对基线 / 本发版 |
| 非观察期 · 制品列 | 「已部署接流」= 接流槽已是**本发版绑定制品**；「未到集群」= 尚未落到接流槽（与是否曾回滚无关） |
| 非观察期 · 发布状态 | 不粘历史「已回滚」；按 live 对齐 / 未开 / 可去发布 |

---

## 6. 场景覆盖矩阵

| # | 场景 | 路径 | 期望 |
|---|------|------|------|
| 1 | 灰度验证后 promote 50%，点取消 | A | 权回 0%、cancelled，不残留 50/50 |
| 2 | 金丝雀办结后回旧版 | B | 权 0% + 换基线制品 → session `rolled_back` |
| 3 | 蓝绿分批中途取消 | A | 至少接流回开场主侧 |
| 4 | 蓝绿办结后回滚 | B | 切流 + 逆扩缩 + 必要时换版 |
| 5 | 直发办结后回滚 | B | RollbackDeployUnit，子部署挂会话 |
| 6 | 多服务发版单整环境回上一版 | C→B | 编排转调会话；状态与部署对账 |
| 7 | 阶段回退但下游仍挂本单版本 | C 先于 retreat | 先补救办结再退焦点 |
| 8 | 补救 failed 但部署已 rollback_success | 对账 | 刷新后 done + 链接 |
| 9 | 无 Diff 只错流 | B/C | 只切流，不造假部署 |
| 10 | 无会话单单元换版 | D | 单元页 |
| 11 | 正向进行中点单元回滚 | — | 409 |
| 12 | Program 多成员 | C + 各 B | Program 不代调权 |
| 13 | 旧会话无开场基线 | — | 会话不可 rollback；补救/单元兜底 |
| 14 | completed 后再开同单元下一场正向（新发版单） | — | **允许**；旧会话若被覆盖则不可再路径 B |
| 15 | completed 未覆盖时点会话回滚 | B | 回到**本场**开场基线 |

---

## 7. API 草案

| 方法 | 路径 | 说明 |
|------|------|------|
| POST | `/release_session/{id}/cancel` | 已有：先收口再关 |
| POST | `/release_session/{id}/fail` | 已有：同上 |
| POST | `/release_session/{id}/rollback` | **新增**：`completed\|rollback_failed` → 办结后回滚 |
| GET | `/release_session/{id}` | `rollback_available`、`rollback_block_reason`、开场基线摘要、过程事件 |
| （既有） | 发版单 remediation / members/.../rollback | 编排；优先转调会话 rollback |
| （既有） | `/deploy_unit/{id}/rollback` | 维护换版 |

权限：入口 `release:write`；换版步 `deploy:rollback` + 与单元命令相同的执行审批/窗口。  
`rollback` body 可选 `remark` only（不选任意历史版——避免和单元对照页抢产品）。

---

## 8. UI 要点

### 8.1 会话详情

- `completed`：主按钮 **回滚**；disabled 必须带原因（`rollback_block_reason`）。  
- `rolling_back` / `rollback_failed` / `rolled_back`：横幅 + 时间线 + 子部署链接。  
- 取消确认：说明先收回接流（已有）。

### 8.2 发版单

- 「回上一版」= 编排 Hub，不内嵌形态表单。  
- 成员「发布状态」只露补救态 + **本场会话**链接；回滚部署在会话详情看。  
- overlay 全阶段。

### 8.3 单元页

- 标题保持「回滚到某版」。  
- 若存在可回滚会话：提示条「本场办结回基线请到发布会话」，不禁用维护选版（除非 409 锁）。

---

## 9. 落地顺序

| 切片 | 内容 | 状态 |
|------|------|------|
| **S0** | 读时对账 + 回滚部署链接 + overlay 全阶段 | **完成** |
| **S1** | cancel/fail 收口接流 | 已落地 |
| **S2** | 会话 `rolling_back`/`rolled_back`/`rollback_failed` + `POST .../rollback`（direct/canary） | **完成** |
| **S3** | 蓝绿办结后回滚（切流 + 逆扩缩） | **完成** |
| **S4** | 补救优先转调会话 rollback；Hub 只摘要 | **完成** |
| **S5** | 全文交叉引用与旧句废止（本文） | **本修订完成** |

---

## 10. 非目标

- 指标/SLO 自动回滚  
- 独立 RollbackSet / Recovery / rollback_session 资源  
- Program 一键全员权重回滚  
- breakglass 豁免封网做换版  
- 会话页做「选任意历史版」对照（那是单元页）  
- 把发版单阶段 status 改成 `rolled_back`（阶段补救结束仍用 `failed`）

---

## 11. 废止与兼容（避免旧文档带偏）

以下表述**废止**，以实现本文为准：

| 旧表述 | 新表述 |
|--------|--------|
| 「办结后会话不再承担回上一版」 | 办结后会话 **承担本服务回开场基线**（路径 B） |
| 「会话已办结 → 只恢复切流只能走发版单补救」 | 优先会话 rollback 无 Diff 分支；补救转调或无会话时补救直做 |
| 「单元页是回滚唯一主入口」 | 单元页是 **版本选版换版** 唯一主入口；**发布收回** 主入口是会话/发版单编排 |
| 「completed 未 rolled_back 禁止同泳道再开正向」 | **废止**。只 `open`/`awaiting_user`/`rolling_back` 占活跃锁；下一场正常发版允许。旧会话被后续成功发布覆盖后关闭路径 B |

实现未上 S2 前：产品文案可先不露「回滚」按钮，但文档已定稿，禁止再按旧句开新 PR。

---

## 12. 修订记录

| 日期 | 说明 |
|------|------|
| 2026-10-02 | 会话详情统一现场同步：`sync_live` 自动轮询；任意本场单元 Ready≠Desired 触发；蓝绿 soft-fail；「立即同步」与自动同入口 |
| 2026-10-01 | 初稿 |
| 2026-10-01 | **评审修订**：术语对照（消歧 session/stage/deploy/AR 的 rolled_back）；办结 vs 关单；入口冲突裁决；基线冲突钉死；**废止**「completed 未回滚禁叠发」（会阻断 CD）；改为「后续发布覆盖 → 旧会话不可路径 B」；补救办结阶段保持 failed；废止旧句清单；S5 文档对齐 |
