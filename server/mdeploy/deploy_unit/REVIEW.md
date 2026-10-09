# DeployUnit 设计完整性 Review

对照行业实践（K8s Deployment / Argo Rollouts / Flagger / 蓝绿泳道）与本站运维路径，结论：**载体模型与发布档案已基本闭环**；缺口主要在「文档滞后、创建期引导弱、办结后可见性依赖会话账本」。

## 1. 已完备（可直接用）

| 能力 | 行业对齐 | 站内落点 |
|------|----------|----------|
| 长期管理对象 ≠ 一次 Deploy | Deployment 资源 vs ReplicaSet/Job | `DeployUnit` + `phase`/`status` 正交双维 |
| 发布档案（容量 × 形态 × 槽位） | Rollouts blueGreen / canary steps | `capacity_class` / `release_shape` / `slot_role` / `lane_id` |
| 泳道完整性（会话门禁） | 成对环境再切流 | `ValidateLaneIntegrity`；会话创建时强校验 |
| 流量记账 vs 切流执行 | Service / Ingress 与切流分离 | `traffic_binding` + Traffic / Session |
| Catalog 单源 | 字典不下沉前端硬编码 | `GET /deploy_unit/catalog` |
| 默认流量面 | 边缘网关为主 | `DefaultTrafficBinding` → `apisix`（serving） |

## 2. 用户视角缺口 → 强化项

| 问题 | 用户体感 | 处理 |
|------|----------|------|
| 可先建半条蓝绿泳道 | 详情页看不出「还缺对端」，到开会话才报错 | Describe/Query `lane_integrity`；详情告警 +「补齐对端」 |
| DESIGN §3.8 仍写「待落地」 | 研发误判未实现 | 改为已落地索引 |
| §5.2 默认仍写 `lb` | 与代码 `apisix` 不一致 | 文档改为 apisix |
| Catalog tooltip 仍写「P1 人工切流」 | 会话切流已可用 | 更新文案 |
| 孤儿 `DeployUnitBlueGreenWizardPage.vue` | 路由已 redirect，易混淆 | **已删除**；`/create/blue-green` redirect → CreateK8s |
| 创建期不强制成对 | 与「先建一侧再扩」行业习惯一致 | **保持**创建宽松 + 会话/详情提示 |
| 「补齐对端」进错向导 | VM 蓝绿不在选项里，按钮显示「创建 0 个」 | 半泳道补齐模式 + VM 支持蓝绿/金丝雀/灰度；只建 missing |
| 补齐页环境/服务空白 | 仍要手选，易中断 | 预填并锁定环境/应用/服务/泳道；抄网关与 VM 架构 |
| 列表无泳道提示 / 多余「详情」 | 扫一眼看不出半泳道 | 「泳道未齐」+「补齐」；去掉详情按钮 |

## 3. 刻意不做（边界）

- 创建时强制 blue+green 原子事务（降低灵活度）。
- Flagger 式自动爬坡（见 DESIGN §6）。
- 把历史切流塞进 DeployUnit 本体（账本在 ReleaseSession / TrafficOp）。

## 4. 主流使用场景（联调清单）

1. **直发 / single**：建单元 → 部署 → 观测 phase。  
2. **蓝绿**：半泳道 `lane_integrity.complete=false` → 补齐 → Session switch → complete。  
3. **金丝雀 multi_slot**：`stable` + `canary`（不对等）→ promote_weight → 回退。  
3b. **灰度滚动 multi_slot**：`slot_a` + `slot_b`（对等交替）→ promote_weight 0%→100% → 旧槽缩 0。  
4. **灰度白名单验证 gray**：validation + whitelist → switch → complete。  
5. **办结可见性**：Describe 仍有 traffic_ops / unit_snapshots。  
6. **网关面**：gateway register/probe + traffic observe。  
7. **ReleaseProgram / AppRelease**：共享 tag 入口染色 + 发版单 full_link。

脚本：`make smoke-deploy-unit-lane` + `make smoke-mdeploy-mainstream`。

## 5. 进度

- [x] Describe `lane_integrity` + 详情告警  
- [x] 创建向导半泳道补齐（只建 missing；VM 含蓝绿等）  
- [x] 补齐预填：环境/服务/泳道锁定 + 网关/架构抄自对端  
- [x] 列表 `lane_integrity` +「泳道未齐」/「补齐」  
- [x] 文档 / catalog 对齐  
- [x] 删除孤儿蓝绿向导页  
- [x] 主流 smoke（含 program / apprelease）  
- [x] 浏览器走查（预填锁定 →「创建 1 个单元」）
