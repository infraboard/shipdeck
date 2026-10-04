# 发布会话（release_session）

人工介入的发布工作区。一条会话 = 一个服务 × 一个环境 × 一张发版单。会话内部按开单时抄下的阶段走：预发（直发到预发槽）→ 灰度（临时槽 + 网关白名单，已生效且槽可达才进入，完成灰度后规则删除才能进正式）→ 正式（直发 / 金丝雀 / 蓝绿 / 逐台，多服务可走全链路）。发版单负责「全体结束当前阶段且该用途必选轨已过」才放行下一步。`session_type` 只表示正式方式，在进入正式并开执行时写入；不再有「灰度发布」这种会话类型。`phase_hint` 不是阶段。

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
| 灰度阶段（内部仍用 `gray`） | 写入 / 标记删除网关规则 | 按网关已启用的模式选 key、填这次的值，保存即写入该服务路由上的规则。已生效且槽可达后才进入临时槽。完成灰度、取消或失败时标记删除，已删除后才能进正式。现行代码仍是 `apply_whitelist`。不切主流量 |
| `canary` | `promote_weight` | `0..100`；未传 weight 时 +10%；`0%` 回滚 |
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

切流顺序：**Admin API 成功后再改 `is_active`**。完成灰度、取消或失败会标记删除白名单（失败保留 Id 可重试）。规则要等全部数据面实例确认后才算已删除。临时单元可以随后释放，但已删除后不再接流量。

**取消 / 失败关会话**：先 `RestoreBaselineServing`（金丝雀/灰度切主 → `promote_weight 0%`；蓝绿 → 切回 `baseline_primary_slot_role`），成功后再清白名单并关会话。禁止「会话已关、流量仍停在中间态」。收回失败则整笔取消失败，会话保持活跃以便重试。

**办结后回滚（产品定稿）**：`completed` 会话允许「回滚」到开场基线（`rolling_back` → `rolled_back`）。`completed` **不**挡下一场正向发布；若同单元后续又有成功发布，本会话关闭路径 B（`rollback_available=false`）。API：`POST /release_session/{id}/rollback`。全景与场景矩阵见 [RELEASE_ROLLBACK.md](../../../docs/RELEASE_ROLLBACK.md)。

## 详情页「下一步」引导（按会话类型）

前端 `web/src/utils/releaseSessionNextStep.js` 按 `session_type` 定制步骤条与主按钮，避免五种类型共用直发文案：

| 类型 | 步骤概要 |
|------|----------|
| `direct` | 部署目标版本 → 确认验证 → 发布成功 |
| `canary` | 部署 slot_b → 小流量抽检（约 5%～20%）→ 升级 slot_a → 权重调回 0% → 确认验证 → 发布成功 |
| `blue_green` | 对侧 +N →（自动权重）观察 → 缩主侧 -N（循环）→ 确认验证 → 发布成功 |
| 灰度阶段 | 部署临时验证槽 → 写入白名单并等到已生效且槽可达 → 确认验证 → 完成灰度（标记删除并等到已删除）。不切主流量。正式方式进入正式后再选 |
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
