# 发布会话可见性（办结后仍可读）

> 产品问题：办结后「部署单元 / 部署记录」空白，切流过程与终态不可见。  
> 定稿：2026-09-04 · 对照 Spinnaker Execution / Argo Rollout 详情

## 1. 行业对照

| 产品 | 办结后仍保留 |
|------|--------------|
| Spinnaker Execution | Stage 时间线、artifact、状态终态 |
| Argo Rollouts | Spec/Status + 权重历史 |
| Flagger | Canary 事件与 analysis |
| 本产品应对齐 | **过程时间线 + 流量账本终态 + 单元快照**（不只靠 live 列表） |

## 2. 根因

1. 单元 Tab 只查 **live DeployUnit**；冒烟 cleanup / 灰度临时槽释放后列表为空。  
2. 部署 Tab 只认 `progress.deploy_ids`；纯切流会话从未写 Deploy。  
3. `progress.traffic_op_ids` 已落库，但 **无 TrafficOp 查询 API / 无 UI 时间线**。

## 3. 定稿模型

```text
DescribeReleaseSession 水合：
  traffic_ops[]     ← 按 session 查询账本（权威过程）
  deploys[]         ← deploy_ids ∪ Query(release_session_id)
  progress.unit_snapshots[]  ← 创建/动作/办结时快照（抗删除）

Tab：
  过程（timeline）  默认办结后打开
  部署单元          live ∪ snapshot
  部署记录          deploys[]
```

**不做**：把网关 live observe 当历史真相（办结后路由可能已删）；历史以 TrafficOp 账本为准。

## 4. 验收

- [x] 办结后过程 Tab 可见 switch/promote/whitelist/tag 记录  
- [x] 办结后单元 Tab 至少展示快照（名称/槽位/接流）  
- [x] 账本终态（活跃槽 / 权重）在 Hero/概览可见  
- [x] `make smoke-apisix-session-visibility` PASS  
- [x] 办结会话 Describe 时若仍有 live 单元且无快照，补采并写回 `unit_snapshots`
- [x] 办结空横幅：无流水线/无账本摘要时不展示；有则展示一行终态摘要 +「查看发布过程」
- [x] 列表行进度列展示账本摘要（切流/部署/快照/权重）
- [x] `make smoke-apisix-session-visibility-deploy`：deploy.roll + traffic 水合进 Describe
- [x] 无快照空态引导至「过程」Tab；`DESIGN.md` §4.1 交叉引用本页
