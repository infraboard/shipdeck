# 蓝绿分批：副本驱动自动权重

> **状态：落地中（核心后端 + 引导/本批 UI 已接；HPA 钉住与容量下限延期）**  
> **归属**：`ReleaseSession(session_type=blue_green)` + `traffic` APISIX 执行面  
> **关联**：[../DESIGN.md](../DESIGN.md) §1.5、[../traffic/DESIGN.md](../traffic/DESIGN.md) §3.5、本目录 [README.md](./README.md)

## 0. 问题与目标

### 0.1 现状裂缝

| 层 | 文档原意 | 实际表现 |
|----|----------|----------|
| 引导 | 对侧 +N → 观察 → 主侧 -N | 落到「快速部署 · 滚动」，无本批 N |
| 流量 | 两侧挂同一 LB，流量随实例自然分配 | 网关常为 100/0，新侧 +N 仍 0% 接流 |
| 操作 | 人控容量 | 人还要手动 `switch_traffic`，步骤多且易在满载旧侧上 -N |

### 0.2 一句话方案

**人只控副本（本批 +N / -N）；平台在新/旧侧 Ready 变化后，按就绪副本占比自动写网关权重。蓝绿会话中用户不手填切流百分比。**

---

## 1. 归属与非目标

| 层 | 职责 |
|----|------|
| 发布会话 | 主入口：本批扩对侧 / 缩主侧；引导与门禁 |
| traffic | 按就绪副本计算权重 → `SetWeights`；记 TrafficOp |
| 部署单元 | `desired/ready_replicas` 真相源；`backend_ref` 为槽位稳定节点（勿用会断的 port-forward 当生产入口） |
| 金丝雀会话 | **不**走本方案；仍人控 `promote_weight` |
| HPA | 本期不自动改 HPA；文档约定会话窗口内钉住副本（见 §6） |

**非目标（本期不做）**

- 按 QPS/错误率自动爬坡或自动回滚  
- 从 Pod IP 自动灌 Upstream（仍用 `backend_ref`；通常指向每槽 Service）  
- 蓝绿会话内开放用户手调权重（金丝雀专属）  
- 自动暂停集群 HPA 对象（仅产品约定 + 门禁）

---

## 2. 角色定义

泳道内固定两个 serving 槽（`blue`/`green` 或等价）：

| 角色 | 判定 | 本场允许的容量动作 |
|------|------|-------------------|
| **主版本侧（primary）** | 会话开始时 `is_active` / 当前接流侧；承接旧版本 | 只允许 **-N**（或最后一次性缩到 0）；**禁止扩容** |
| **对侧（opposite）** | 另一侧；升本场目标版本 | 允许 **+N**；异常可 **-N** 撤回本批；办结前不要求用户切流 |

会话创建时记下：

- `progress.baseline_primary_slot_role`：开场主版本侧（旧侧）slot_role；**容量 +N/-N 以此为准，不随权重翻转改写**
- `progress.baseline_primary_replicas`：开场主侧期望副本 **B**；同时作为 **总量下界** 与 **对侧上界**（见 §4.0）

`active_slot_role` 仍表示**当前接流更多的一侧**（办结 / 观测），与 baseline 解耦。

---

## 3. 权重公式（定稿）

仅统计 **Ready** 副本（未 Ready 不计）：

```text
sum = ready_opposite + ready_primary
if sum == 0:
  // 无就绪实例：保持或落到「全量主侧」安全默认
  w_opposite, w_primary = 0, 100
else:
  w_opposite = round(ready_opposite * 100 / sum)   // 0..100
  w_primary  = 100 - w_opposite
```

说明：

- 原 10 主侧、对侧 +1 且均 Ready → 约 **9%**（产品可展示「约按新实例占比」；与「1/10=10%」同量级）。  
- 每槽一个 `backend_ref`（多为该槽 Service）时：APISIX 按**槽权重**分流，槽内再由 Service 打到 Pod → 与就绪占比一致时，单 Pod 负载大致均匀。  
- **禁止**在蓝绿分批中维持「对侧 Ready>0 但权重仍为 0」的暗启动默认（暗启动若需要，另开会话备注/开关；默认关闭）。

写入网关后：

1. Admin `SetWeights` 成功  
2. 回写各单元 `traffic_binding.is_active`：权重更高的一侧为 active（并列时保留原 active）  
3. 写 TrafficOp（`kind=promote` 或新增 `kind=sync_capacity_weights`），`executed=true`，备注自动同步  
4. 会话 `progress.phase_hint` 更新为「副本驱动权重：对侧 x% / 主侧 y%」

---

## 4. 操作模型与门禁

### 4.0 容量信封（总数与边界 · 定稿）

蓝绿分批的本质是**把开场服务能力从主版本侧迁到对侧**，不是给集群无界扩容。开场钉死容量信封：

| 符号 | 来源 | 含义 |
|------|------|------|
| **B** | `progress.baseline_primary_replicas`（开场主侧 desired；缺省则用 Ready） | 本场「应维持的服务容量」 |

| 边界 | 作用对象 | 规则 |
|------|----------|------|
| **单侧下界** | 任意侧 desired | `≥ 0`；主侧到 0 另受「对侧 ≥ B」约束（见下） |
| **总量下界** | 主侧 -N 之后 | `主侧目标 + 对侧容量 ≥ B`。等价：**本批最多可缩** = `当前主侧 - max(0, B − 对侧容量)`；对侧未盖住 B 时**禁止缩到 0** |
| **对侧上界** | 对侧 +N / 设目标副本 | `对侧 desired ≤ B`（**硬顶**：新侧最多扩到开场服务规模，禁止无休止 +N） |
| **主侧上界** | 主侧 | 禁止扩容（desired 只能降）→ 主侧自然 `≤ B`（开场即 B） |
| **主侧可到 0** | 主侧 -N | **仅当**对侧容量 ≥ B（已覆盖基线）才允许一次性缩空 |

产品叙事（详情/弹窗一句）：

> 开场基线 B 副本：对侧最多扩到 B；缩主侧后双侧合计不低于 B（本批可缩量 ≤ 对侧已覆盖的增量）；主侧缩到 0 **仅当**对侧容量 ≥ B。

**非目标**：不为蓝绿单独做「集群级 maxReplicas」配置入口（避免与规格/HPA 双份维护）。信封只认本场钉死的 B。若开场未能钉 B（异常），门禁回退为「对侧 ≤ 当前主侧容量 headroom」，并在会话 message 提示补钉。

**归属**：信封数字来自会话 progress（开场钉死），UI 只展示与钳制，不在空间/环境再开一份可改松的上限。

### 4.1 推荐节奏

```text
① 对侧部署本场版本并 +N（target_replicas = 当前 + N，且 ≤ B）
② **等待双侧 Ready == Desired**（扩要齐、缩要降完）→ 可点「同步运行态」从集群刷新；平台按 Ready 自动调权
③ 观察（错误率 / 延迟；可反复测网关入口）
④a 异常：对侧 -N（撤本批）→ 自动调权
④b 正常：主侧 -N（或攒多批后一次性缩）→ **再等主侧 Ready 降到 Desired** → 自动调权（合计 Ready ≥ B）
⑤ 主侧 Ready=0 且对侧承接全量（对侧 ≈ B） → 确认验证 → 发布成功
```

### 4.2 硬门禁（`deploy.roll` / 设副本）

| 条件 | 结果 |
|------|------|
| 对主版本侧 **提高** desired | 400：蓝绿分批禁止扩容旧侧 |
| 主侧 **-N** 且对侧 `ready_opposite == 0` | 400：新侧尚未接流就绪，禁止减旧侧容量 |
| 任一侧 `Ready ≠ Desired`（扩未齐 / 缩未降完） | 400：禁止继续 +N / 缩主侧；对侧撤回 -N 仍允许 |
| 主侧 -N 后 `主侧目标 + 对侧 Ready` 低于 B | 400：不低于开场基线总量（只认 Ready） |
| 对侧 **+N** 后 `对侧目标 > B` | 400：对侧不得超过开场基线 B（容量上界） |
| 对侧撤本批 -N（目标 ≥ 0） | 允许 |
| 用户调用 `sync_unit_runtime` | 从集群拉两侧实例 → 回写 Ready/Desired → 再 `SetWeights` |
| 用户调用 `promote_weight` | 蓝绿会话 **拒绝**（改走自动同步） |
| 用户调用 `switch_traffic` | **保留为逃生口**（审批仍在）；引导默认不推；用于纠偏/办结纠错 |

### 4.3 与「快速部署」边界（定稿）

| 场景 | 动作 | UI | 后端 |
|------|------|----|------|
| **对侧首次落地本场制品并 +N**（live ≠ 本场） | `deploy.roll` + `target_replicas` | **快速部署**：本场制品钉死 + 本批 N + 策略 | 带制品部署；必要时扩容 |
| **对侧已落地后继续 +N** | `deploy.scale` + `target_replicas` | **副本调整**：只选 N / 目标副本 | `scale_only`：只改副本、清空制品字段 |
| **主侧 -N / 缩到 0** | `deploy.scale` + `target_replicas` | **副本调整**：只选 N / 目标 / 缩到 0 | 同上 |

产品原则：

1. **只有首次对侧升本场版本**才打开快速部署（制品、策略、注入 env 预览）。  
2. **之后每一次 +N / -N** 走 `deploy.scale`，弹窗只含单元摘要 + 容量信封 + 本批副本，**不出现**上线版本 / 滚动策略 / 注入 env。  
3. 容量动作误要求 `artifact_id` 视为落地偏差。

兼容：旧客户端仍可对已落地对侧发 `deploy.roll` + `target_replicas`；服务端仍按 live 判定走 `scale_only`。新 UI 应显式调 `deploy.scale`。

---

## 5. 触发自动调权的时机

| 时机 | 行为 |
|------|------|
| 本场关联的 `ServiceDeploy` → `success` | 读两侧 Ready → `SetWeights` |
| 单元 Ready 变化（deploy sync / 实例同步后）且存在活跃蓝绿会话 | 同上（防抖：权重未变则跳过） |
| 会话页自动轮询 `sync_live`（约 5s） | **统一现场同步**：未终态子部署 `SyncServiceDeploy` + 纠偏 Desired→集群 + 采 Ready + 按 Ready 写权重。触发：进行中部署，或本场任一单元 `Ready ≠ Desired`。页签隐藏暂停；蓝绿段 soft-fail；无 Message 变化不 Save |
| 用户调用 `sync_live` / 「立即同步」 | 与自动同入口；手动兜底 |
| 用户调用 `sync_unit_runtime` / 「同步运行态」 | 仅蓝绿运行态+权重；部分失败硬失败 |
| 用户调用「同步副本权重」（可选） | 手动补偿仅权重 |

失败：不阻断部署成功落库；会话 `message` / TrafficOp 记失败原因；引导提示「权重同步失败，可重试同步」。自动轮询失败不弹窗，下一轮重试。

---

## 6. HPA / 弹性

| 阶段 | 约定 |
|------|------|
| 蓝绿会话 `open` / `awaiting_user` | 两侧副本以会话动作为准；**不要**让 HPA 与 +N/-N 抢 desired |
| 办结 `completed` | 接流侧可恢复 HPA；空闲侧可缩到 0 或保留冷备 |

本期不实现「自动 annotate 暂停 HPA」；门禁与文档约束优先。后续可加：会话创建时打 `mdeploy.blue-green/pinned=true`。

---

## 7. 办结线

`FormalPublishReady(blue_green)`：

- **主路径**：对侧权重 ≈ 100%（或主侧 Ready=0 且对侧 Ready>0），且已 `ack_verify`（若策略要求）  
- `active_slot_role` 应对准接流侧（自动调权时应已维护）  
- **不再**要求用户必须先点过手动 `switch_traffic`，只要网关与副本态已一致

---

## 8. 与金丝雀 / 灰度边界

| 类型 | 流量谁说了算 | 人控什么 |
|------|--------------|----------|
| **蓝绿** | Ready 副本占比 → 自动权重 | 本批 N、观察、是否缩旧 |
| **金丝雀** | 人控 `promote_weight` | 百分比；收尾升主槽、收回 0% |
| **灰度** | 白名单已生效且槽可达才进入临时槽。完成灰度后规则已删除才能进正式。不切主流量 | 在会话里填这次的值；模式和 key 在网关上。见 gateway §9 |

禁止同一蓝绿场次再暴露「调权」主按钮，避免两套叙事。

---

## 9. UI / 引导（详情页）

步骤条（修订）：

1. 对侧首次落地本场制品并 +N（`deploy.roll` · 快速部署）  
2. 观察（权重已按 Ready 自动更新）  
3. 对侧继续 +N / 缩主侧 -N（`deploy.scale` · 副本调整，无制品表单）  
4. 确认验证  
5. 发布成功  

单元卡：

- 展示「入口权重（自动）」与 Ready  
- 对侧未落地：按钮「部署并对侧 +N」→ 快速部署  
- 对侧已落地 / 主侧：按钮「对侧 +N」/「缩主侧 -N」→ 副本调整弹窗  
- 连通测试规则不变：0% 禁用；部分权重标明共享入口  

泳道操作：弱化「切流」为次要/更多；主推 +N/-N 与「同步副本权重」。

---

## 10. 落地完整性评估

| 项 | 完整性 | 说明 |
|----|--------|------|
| 权重公式 | ✅ 已落地 | `BlueGreenWeightsFromReady` + 单测 |
| 自动写网关 | ✅ 已落地 | deploy success → `SyncBlueGreenFromReady` |
| +N/-N 门禁 | ✅ 已落地 | 禁扩旧、禁未就绪缩旧、**容量下限（基线）** |
| `target_replicas` 贯通 | ✅ 已落地 | 会话动作 → SetDesiredReplicas → deploy |
| 缩主侧保留旧镜像 | ✅ 已落地 | primary shrink 不钉本场制品；无 target 禁止升主侧 |
| 开场主侧钉死 | ✅ 已落地 | `baseline_primary_slot_role`；不随权重翻转 |
| 首次部署 vs 副本调整 | ✅ 已落地 | `deploy.roll` 仅首次落地；`deploy.scale` + 简洁 `BlueGreenCapacityPanel` |
| 引导 / 主按钮 | ✅ 已落地 | nextStep + 单元卡双侧 +N/-N（已部署不再「快速部署」）+ 切流纠偏文案 |
| TrafficOp 审计 | ✅ 已落地 | 自动同步记 promote + remark |
| 办结条件 | ✅ 已落地 | `active_slot_role` + **主侧缩空/对侧 Ready** 办结门禁 |
| 逃生 `switch_traffic` | ✅ 保留 | 引导不主推；UI 标「切流纠偏」 |
| Ready 变化二次同步 | ✅ 已落地 | 成功部署后续 sync 追赶 Ready + 防抖 |
| 手动「同步副本权重」 | ✅ 已落地 | `sync_capacity_weights` |
| 容量下限（基线总量） | ✅ 已落地 | `baseline_primary_replicas` = B，缩主侧合计 ≥ B |
| 容量上界（对侧 ≤ B） | ✅ 已落地 | 对侧 +N 硬顶 = B；弹窗钳制 + 后端门禁 |
| HPA 自动钉住 | ⚠️ 延期 | 文档约定；防呆靠门禁 |
| 按 Pod 灌 nodes | ⚠️ 不做 | backend_ref=Service 即可 |
| 指标自动晋升 | ❌ 不做 | 仍人工观察 |

**最优性结论**：在「网关控流、双槽各有 Service」前提下，**副本驱动权重**比「人手切流 + 容量分批」更自洽，也比「拉满再渐进切」更省资源。与金丝雀正交清晰。完整性以门禁 + 自动调权 + 引导三者同时上线为准；只改文案不改网关会继续危险。

---

## 11. 实现清单（顺序）

1. ~~`traffic.BlueGreenWeightsFromReady` + 单测~~  
2. ~~`SyncBlueGreenFromReady`（读单元 Ready → SetWeights → is_active → TrafficOp）~~  
3. ~~`release_session`：`actionDeployRoll` 蓝绿门禁 + `target_replicas` + 缩主侧保旧镜像~~  
4. ~~deploy success 钩子触发同步~~  
5. ~~`FormalPublishReady` / 引导 / README / session_type_guide 对齐~~  
6. ~~前端：本批 +N/-N 面板与 nextStep~~  
7. ~~容量下限、Ready watch 二次同步、手动同步权重~~  
8. （可选后补）HPA pin  

变更日志：2026-09-30 定稿；同日落地核心路径；同日 review 修 baseline/门禁/追赶同步；同日定稿容量信封（对侧上界 = B）。
