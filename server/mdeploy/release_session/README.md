# 发布会话（release_session）

人工介入的发布工作区。一条会话 = 一个服务 × 一个环境 × 一张发版单。会话内部按开单时抄下的阶段走：预发（直发到预发槽）→ 灰度白名单验证（已初始化的灰度白名单验证槽 + 网关白名单，已生效且槽可达才进入）→ 正式（直发 / 灰度滚动 / 金丝雀 / 蓝绿分批 / 逐台，多服务可走全链路）。发版单负责「全体结束当前阶段且该用途必选轨已过」才放行下一步。**验证类资源（白名单规则 + 灰度验证槽 + 网关染色）成对活到会话关闭，回收统一在关闭时做**（见下「会话关闭 · 资源回收」）。`session_type` 只表示正式方式，**在开会话时就按正式槽的部署单元档案写入**（`IntendedSessionType` / `ReleaseShape`，显式指定优先；不再等到进入正式才选）；档案本身不明确时才留空、进正式后显式选一次。老会话读时自愈补齐。`phase_hint` 不是阶段。

> **两种「灰度」不要混淆**（用全称，禁止只写「灰度」）：
> - **正式方式 `slot_rollout`（界面标签「灰度滚动」）**：A/B **对等**双槽交替。另一槽先起**完整新版本**，人控权重 0%→100%，旧槽随后缩到 0 退场。办结线是新槽权重 100%。**这是最终发布状态**，真切主流量。
> - **发布阶段 `gray`（界面标签「灰度白名单验证」）**：白名单打**临时验证槽**，不切主流量，只验证候选；由发版策略打开，不能单独新建，**可能回收**。
>
> **界面文案对照**（前后端统一，改一处即改全链路）：
>
> | 概念 | 取值 | 界面文案 |
> |---|---|---|
> | 正式方式 | `slot_rollout` | 灰度滚动 |
> | 正式方式 | `canary` | 金丝雀（`stable` 主版本池 + `canary` 金丝雀验证槽） |
> | 发布阶段 | `gray` | 灰度白名单验证 |
> | 槽位角色 | `slot_a` / `slot_b` | 对等槽 A / 对等槽 B |
> | 槽位角色 | `stable` / `canary` | 稳定主槽 / 金丝雀验证槽 |
> | 槽位角色 | `gray` | 灰度白名单验证槽 |
> | 入口测试 | `ENTRY_TEST_GRAY` | 灰度白名单测试（名单里的请求才进验证槽） |
>
> 阶段中文名（`pre` / `gray` / `formal`）与阶段部署列（`{{ 阶段 }}部署`）一律取自后端 catalog（`release_phases`），前端不再本地维护一份阶段枚举。
>
> `multi_slot` 的槽位角色**语义化**，据此推断无歧义：
> - 金丝雀 `canary`：`stable`（主版本池）+ `canary`（验证槽），两槽**不对等**；权重 `canary=w%`、`stable=100-w%`。
> - 灰度滚动 `slot_rollout`（默认）：`slot_a` + `slot_b`（可续 `slot_c`…），两槽**对等、可交替**；权重记在 lane 级，候选槽由 `deploy.roll` 落在哪一槽动态决定，不假定 `slot_b`。
>
> 档案未声明正式方式时，`multi_slot` **默认 `slot_rollout`（灰度滚动）**，其次 `canary`（金丝雀）；因为灰度滚动「整版先起再接量」比金丝雀更稳，所以作为默认。

### 读路径不得改写终态会话

`DescribeAdmit` 这类**读接口**也会跑灰度槽同步（`syncGrayTagSlot`），所以它必须守卫 `Status.IsActive()`：
终态（已办结 / 已取消 / 已失败）的 `message` / `phase_hint` 是**结论文案**，不能被运行期提示
（如「灰度规则已删除，带标请求不再进入临时槽」）覆盖。
真实踩到：演示商城 `shop-api` 已办结，发版单那一行却显示一句灰度槽提示，读不出「发布成功」。
用例：`impl/gray_close_as_formal_test.go::TestSyncGrayTagSlot_SkipsTerminalSession`。

灰度会话在主版本槽已承接全量流量时办结，必须**落正式**（`closeGrayAsFormal`：阶段 `formal`、类型=正式方式、
`finished_phases` 含 `gray`），否则那一行永远停在「灰度白名单验证」，整个阶段判定被拖回 `gray`。

### 老数据（概念统一前）纠正规则

概念统一前建的会话 / 账本留有对等槽名，纠正规则是**按泳道语义翻译**（`slot_rollout` 泳道保持不动）：

| 位置 | 规则 |
|---|---|
| `progress.unit_snapshots[].slot_role` | 等于单元档案当前的 `slot_role` |
| `progress.active_slot_role` / `baseline_primary_slot_role` / `candidate_slot_role` | 金丝雀泳道 `slot_a→stable`、`slot_b→canary`。**忠实于当时记录的那只单元**，不把 `baseline_primary` 强改成 `stable`（那会改写历史事实） |
| `progress.phase_hint` 里的槽名 | 同上（界面按 `session_type` 翻译角色，canary 会话里的 `slot_b` 会显示成「对等槽 B」✗） |
| `mdeploy_traffic_ops.from_slot_role` / `to_slot_role` | 金丝雀泳道同上；`slot_rollout` 泳道保留 `slot_a/slot_b`。`message` 是适配器当时的原始审计串，**不改写** |
| 终态会话的 `message` / `phase_hint` | 归一为结论文案（已办结 / 已取消 / 发布失败） |
| 已办结却 `release_phase` 为空 | 补 `formal`（类型本就等于正式方式）。**不动 `finished_phases`**（老会话没记结束线，不臆造）；取消 / 失败保持空，不可证就不写 |
| 正式阶段会话类型与本泳道单元档案 `intended_session_type` 冲突 | **以档案为准**（档案定型、会话跟随）。守卫：只对 `formal` 阶段生效（`pre`/`gray` 的类型就是阶段本身），且本泳道单元必须一致声明同一个非空类型 |
| **对等双槽被错标成金丝雀**（泳道 serving 单元名字是 `...-slot-a`/`...-slot-b`，档案却写 `stable`/`canary` + `intended_session_type=canary`） | 按**名字**（唯一权威事实源）整组对齐回 `slot_rollout`：单元 `slot_role` ← 名字后缀、`intended_session_type=slot_rollout`；会话的 `formal_session_type` → `slot_rollout`，**`session_type` 只在正式阶段改**（pre/gray 的类型就是阶段本身）；标量与快照角色按别名映射；`traffic_ops` from/to 同映射。**必须显式点名泳道**（人判断谁是对等双槽，脚本不猜 ✗）；不能只改单元：`slot_rollout` + `stable/canary` 会被 `normalizeMultiSlotIntent` 拒绝 ✗，而 `UpdateDeployUnit` 的同泳道兄弟校验让"逐个改"必然死锁 ✗ ⇒ 只能整组纠正 |

落库脚本：`server/scripts/release_concept_backfill.py`（默认 dry-run，`--apply` 才写；`--app <发版单>` 只审一单）。
对等双槽错标纠正单独走 `--realign-rollout-lanes <lane,lane>`（**只跑这条规则**，不与全库概念漂移扫混跑 ✗）：

    MYSQL_PWD=*** python3 server/scripts/release_concept_backfill.py \
        --realign-rollout-lanes demo-payment-prod-serving,demo-gateway-prod-full-link --apply

蓝绿 / 金丝雀的切流与验证在正式阶段的动作里完成；Pipeline 只负责开会话并等待办结。

流量执行面见 [../traffic/DESIGN.md](../traffic/DESIGN.md)；网关登记见 [../gateway/DESIGN.md](../gateway/DESIGN.md)。  
**蓝绿副本驱动自动权重**：[BLUE_GREEN_CAPACITY_TRAFFIC.md](./BLUE_GREEN_CAPACITY_TRAFFIC.md)（核心路径已落地；缩主侧保留旧镜像）。

## 流量相关动作

| 会话类型 | 动作 | 说明 |
|----------|------|------|
| `blue_green` | 首次 `deploy.roll`；之后 `deploy.scale` + `target_replicas` | **主路径**：对侧首次落地用部署；后续 +N/-N 用副本调整。Ready 后平台按就绪占比自动 `SetWeights`。容量信封 B=`baseline_primary_replicas`：对侧 ≤ B，缩主侧后合计 ≥ B，单侧 ≥ 0 |
| `blue_green` | `sync_capacity_weights` | 手动补偿：按 Ready 再写网关权重 |
| `blue_green` | `sync_unit_runtime` | 手动兜底：仅蓝绿段（实例 Ready/Desired + 权重）；部分失败硬失败 |
| *（所有活跃类型）* | `sync_live` | **统一现场同步**（自动轮询主入口）：子部署 Sync **⊃** 蓝绿运行态/权重（soft-fail）或本场单元实例 |
| `blue_green` | `switch_traffic` | **逃生/纠偏**（须审批）；引导默认不主推 |
| `blue_green` | ~~`promote_weight`~~ | **拒绝**；权重不由人手填 |
| 灰度白名单验证阶段（内部仍用 `gray`） | 写入 / 标记删除网关规则 | 按网关已启用的模式选 key、填这次的值，保存即写入该服务路由上的规则。已生效且槽可达后才进入灰度白名单验证槽。**验证完成后不再提前删规则** —— 规则与验证槽成对活到会话关闭；关闭时由 `reclaimSessionResources` 一起回收。不切主流量 |
| `canary` | `promote_weight` | `0..100`；未传 weight 时 +10%；`0%` 回滚 |
| `slot_rollout` | `deploy.roll` + `promote_weight` + `deploy.scale` | A/B 交替：另一槽先 `deploy.roll` 起完整版本；`promote_weight` 0%→100%；旧槽 `deploy.scale` 缩到 0。办结要求权重 100% |
| canary/gray/blue_green | `sync_gateway_tag` | 旧动作：无条件注入 `x-release-tag`。新写入停用，盖标只走网关规则（gateway §9） |

### 现场同步模型（统一入口）

分层（外层包含内层）：

```
sync_live
  ├─ SyncServiceDeploy（本场未终态子部署）
  └─ 运行态
       ├─ blue_green → sync_unit_runtime 同构段（Desired 纠偏 + Ready + 权重；自动路径 soft-fail）
       └─ 其它类型 → 本场 DeployUnit SyncServiceInstances
            └─ sync_capacity_weights（仅权重；手动补偿）
```

| 层 | 职责 |
|----|------|
| **后端 `sync_live`** | 子部署 Sync + 单元运行态；蓝绿权重失败不阻断整次；Message/LastAction 无变化则不 Save |
| **前端 `useSessionLiveSync`** | 活跃会话且（进行中部署 **或** 本场任一侧 Ready≠Desired）约 5s 轮询；页签隐藏暂停；沉降后停。泳道会话 `loadLaneUnits` **按 lane 拉全侧**，禁止因 `deploy_unit_id` 早退只剩单卡 |
| **引导「立即同步」** | 调 `sync_live`（与自动同入口）；泳道「同步运行态」仍为蓝绿专用硬失败兜底 |

部署单元详情页的单次同步仍走实例 Sync；**本场多单元现场态以会话页 `sync_live` 为唯一自动模型**。

切流顺序：**Admin API 成功后再改 `is_active`**。规则要等全部数据面实例确认后才算已删除。临时单元可以随后释放，但已删除后不再接流量。

**取消 / 失败关会话**：先 `RestoreBaselineServing`（金丝雀/灰度切主 → `promote_weight 0%`；蓝绿 → 切回 `baseline_primary_slot_role`），成功后再回收验证类资源并关会话。禁止「会话已关、流量仍停在中间态」。收回失败则整笔取消失败，会话保持活跃以便重试。

**办结后回滚（产品定稿）**：`completed` 会话允许「回滚」到开场基线（`rolling_back` → `rolled_back`）。`completed` **不**挡下一场正向发布；若同单元后续又有成功发布，本会话关闭路径 B（`rollback_available=false`）。API：`POST /release_session/{id}/rollback`。全景与场景矩阵见 [RELEASE_ROLLBACK.md](../../../docs/RELEASE_ROLLBACK.md)。

## 会话关闭 · 资源回收（统一入口）

> 来源：真实问题反馈 —— 旧逻辑在**灰度阶段做完**就标记删除白名单规则（`holdGrayUntilRuleDeleted`），
> 灰度验证槽却继续以 1 副本在跑 ⇒「规则没了、槽还在占算力」。用户原话：
> **"你把白名单删除了，灰度的部署还运行着这不是浪费资源吗？"**

### 规矩（硬约束）

1. **白名单规则与灰度验证槽成对持有** ✓：阶段推进 `pre → gray → formal` **不再**动白名单、**不再**缩槽。
2. **回收只在会话关闭时发生** ✓：办结 / 取消 / 失败 / 办结后回滚，四路都走**唯一入口**
   `reclaimSessionResources`（`impl/reclaim.go`），不再各自散写（旧实现三份拷贝 ⇒ 改一处不生效 ✗）。
3. **幂等** ✓：重复调用是 no-op；已回收的条目不重复执行。
4. **关闭前必须让用户看见** ✓：`ReleaseSession.ReclaimPlan`（读时计算，`gorm:"-"`）列出要回收的资源与动作，
   详情页在关闭确认框里逐条展示（不再"悄悄删掉"✗）。
5. **回收失败不阻断关闭** ✓：失败写进 `progress.BlockReason`（"有资源没回收干净（可重试）"），
   并保留 Id（`EphemeralGrayUnitId` / `AdmitStatus`）供重试；会话照常关闭。

### 回收清单（`ReclaimPlan`）

| `kind` | 触发条件 | `action` | 说明 |
|---|---|---|---|
| `gray_whitelist` | 会话还有未删除的白名单规则 | `release` | `MarkDeleteAdmitRule` + 撤按 release tag 选槽的路由 |
| `gray_slot` | 会话持有灰度验证槽（`progress.EphemeralGrayUnitId`） | `delete` / `scale_zero` | 带 `mdeploy.ephemeral_gray=true` ⇒ 删；持久槽 ⇒ **缩到 0**（保留档案，下次 `deploy.roll` 靠 `ValidationSlotTargetReplicas` 自动拉起） |
| `gateway_tag` | 本场给网关挂过 `x-release-tag` | `release` | 摘掉全链路标签注入 |

`BuildReclaimPlan(ReclaimFacts)` 是**纯函数**（`model.go`），每一条都有用例钉住（`reclaim_plan_test.go`）：
持久槽绝不出现 `delete`；规则与槽必须成对出现（只撤规则不缩槽正是上面那个问题）。

### 边界（有意不做的）

- **预发验证槽不在这里收**：它归属发版单（`初始化发布槽`），同环境多会话共用；提前缩掉会打断别的会话。
  预发槽的回收属发版单级（待补，与本节同构）。
- **正式流量槽不在这里收**：正式容量归各自的发布方式（蓝绿容量信封 / 灰度滚动旧槽退场）。
- **会话级临时灰度槽的自动创建尚未落地**：字段 `progress.EphemeralGrayUnitId` 目前存的是**持久**灰度槽 Id
  （历史命名遗留）；**形态判断一律以单元标签 `IsEphemeralGrayUnit` 为准**，绝不按字段名推断。


## 详情页「下一步」引导（按会话类型）

前端 `web/src/utils/releaseSessionNextStep.js` 按 `session_type` 定制步骤条与主按钮，避免五种类型共用直发文案：

| 类型 | 步骤概要 |
|------|----------|
| `direct` | 部署目标版本 → 确认验证 → 发布成功 |
| `canary` | 部署 `canary` 验证槽 → 小流量抽检（约 5%～20%）→ 升级 `stable` 主版本池 → 权重调回 0% → 确认验证 → 发布成功 |
| `slot_rollout` | 部署另一对等槽（完整新版本）→ 权重 0%→100% 放量 → 旧槽缩到 0 → 确认验证 → 发布成功。A/B 两轮交替 |
| `blue_green` | 对侧 +N →（自动权重）观察 → 缩主侧 -N（循环）→ 确认验证 → 发布成功 |
| 灰度白名单验证阶段 | 打已初始化的持久灰度槽 → 写入白名单并等到已生效且槽可达 → 确认验证 → 完成灰度（**不撤规则**，规则与槽留到会话关闭统一回收）。不切主流量。正式方式开会话时就已按部署单元档案定下 |
| `sequential` | 启动逐台 → 继续下一批 → 确认验证 → 发布成功 |

选型长文案仍由 catalog `session_type_guides` 下发（创建页）；详情页引导只回答「现在点哪个按钮」。

高危动作（`promote_weight` / `switch_traffic` / `apply_whitelist` 等）走通用执行审批；站内处理入口：**运维部署 → 执行审批**。

## 本地联调

```bash
./server/scripts/apisix-dev-up.sh
# 启动 devops-server 后：
make smoke-apisix-gateway
make smoke-apisix-session-gray       # 白名单 + 切流 + 办结
```
