# 全链路发布编排（ReleaseProgram）

> **定位**：比 `ReleaseSession` 高一级的产品实体，用于 **同一环境、多服务、共享染色 tag** 的全链路灰度/金丝雀/蓝绿。  
> **与现有实现**：原 `DyeGroup` MVP 已演进为本模型（P0–P7 已实施）。P7 起移除 `/dye_groups` 与 `dye_group_id` API 别名，见 [MIGRATION.md](../release_program/MIGRATION.md)。  
> **模块 README**：[../release_program/README.md](../release_program/README.md)

---

## 1. 为什么要高一级

| 层级 | 作用域 | 管什么 | 不管什么 |
|------|--------|--------|----------|
| **ReleaseProgram** | 1 环境 × N 服务（链路） | 共享 `release_tag`、成员清单、整体进度、入口网关染色、办结策略 | 单个 unit 怎么 roll、单 lane 权重百分比 |
| **ReleaseSession** | 1 环境 × 1 服务 × 1 泳道 | deploy.roll / 切流 / 调权 / 验证 / 办结 | 跨服务顺序、其他服务的 session |
| **ServiceDeploy / TrafficOp** | 单 unit 或单 lane 一次操作 | 审计原子 | 会话是否该结束 |

**ReleaseSession 不变**：仍是「单服务发布工作台」；全链路只是在它之上加 **编排壳**，避免把多服务逻辑塞进一个 session。

```text
                    ┌─────────────────────────────────────┐
                    │  ReleaseProgram（全链路发布编排）      │
                    │  env + release_tag + 成员 + 总状态   │
                    └──────────────┬──────────────────────┘
           ┌───────────────────────┼───────────────────────┐
           ▼                       ▼                       ▼
   ReleaseSession            ReleaseSession            ReleaseSession
   order-api / lane-a        pay-api / lane-pay        stock-api / lane-s
           │                       │                       │
           ▼                       ▼                       ▼
   ServiceDeploy / TrafficOp  （各会话内人工推进，与 today 相同）
```

---

## 2. 推荐实体：`ReleaseProgram`

### 2.1 核心字段

```go
type ReleaseProgram struct {
    Id            string
    Namespace     string
    EnvironmentId string
    Name          string   // 展示名，如「v2.3.0 全链路灰度」
    ReleaseTag    string   // 全链路唯一染色主键，各 session 共享

    SessionType   SESSION_TYPE // canary | gray | blue_green（成员会话同型）
    Status        PROGRAM_STATUS

    // 成员：每个元素对应 1 个 ReleaseSession
    Members       []ProgramMember

    // 可选：入口服务（仅该 lane 做 sync_gateway_tag，或 Program 级统一入口）
    EntryServiceId string
    EntryLaneId    string

    ArtifactId / ArtifactRef / ArtifactTag  // 默认制品（成员可 override）
    Remark        string
    BlueprintRunId string  // 可选，Pipeline 挂起时关联

    CreateBy / CreateAt / UpdateAt
}

type ProgramMember struct {
    ServiceId   string
    LaneId      string
    SessionId   string              // 创建后回填
    Order       int                 // 推荐发布顺序（0 = 并行）
    Phase       string              // 可选分组：bootstrap | core | edge
    ArtifactTag string              // 可选 per-service 覆盖
    Status      MEMBER_STATUS       // 读时聚合自 session
}
```

### 2.2 状态机（Program 级）

| Status | 含义 |
|--------|------|
| `draft` | 仅保存成员清单，尚未创建 session（可选，便于「先配链路再开跑」） |
| `running` | 各成员 session 至少一个 active，人工推进中 |
| `completed` | 全部成员 session 已办结 |
| `cancelled` / `failed` | 编排终止；触发各 session cancel/fail + 清入口 tag |

**Program 不替代 Session 状态机**：成员仍是 `awaiting_user → completed`；Program 状态由成员 **聚合** 计算。

### 2.3 成员状态（聚合）

```text
pending     → session 未创建
active      → session 进行中
verified    → session.progress.verified
completed   → session completed
failed      → session failed/cancelled
```

---

## 3. 与 ReleaseSession 的分工

| 能力 | ReleaseProgram | ReleaseSession |
|------|----------------|----------------|
| 生成 `release_tag` | ✅ 唯一来源 | 继承 Program（`SharedReleaseTag`） |
| `deploy.roll` | ❌ | ✅ |
| `switch_traffic` / `promote_weight` | ❌（可选「建议下一步」） | ✅ |
| `sync_gateway_tag` | ✅ **入口 lane 一次**（或 Program 动作代发） | ✅ 单 session 仍可单独调 |
| `inject_preview` | 可选汇总 API | ✅ 现有 |
| `complete` | ✅ **办结编排**（校验全部成员后批量 complete） | ✅ 办结单服务 |
| Pipeline 挂起 | ✅ `release_program.open`（P3 插件） | ✅ `release_session.open`（现有） |

**原则**：Program 只做 **编排与聚合**；所有部署/切流细节仍在 Session 工作台完成（链接跳转即可）。

---

## 4. 发布顺序与依赖（二期，非 MVP 阻塞）

MVP 可 **并行**（order 全 0）；二期支持：

```text
Phase 1（order=1）: 基础服务 user-api, config-api  → 全部 verified
Phase 2（order=2）: 业务 order-api, pay-api       → 全部 verified
Phase 3（order=3）: 入口 gateway 对应 backend     → promote / switch
```

实现方式（轻量）：

- `ProgramMember.Order` + UI 禁用「未满足前置 verified 的成员」的快捷入口（软约束，不强制 API 拦截）
- 或 `depends_on: [service_id]`（图结构，后期再做）

**不**在 Program 层自动代调 `deploy.roll`——与 mdeploy 定稿一致，人工细节留在 Session。

---

## 5. 入口网关与染色

全链路 **东西向** 靠 `release_tag` + 注册中心透传；**南北向** 只在入口写一次。染色规则属于这次 Program，不属于每个成员会话。

行业上同一件事：MSE 泳道组把匹配条件配在分组上，入口网关匹配一次，下游只透传；Istio 把 header match 放在这次发布的 VirtualService，不放进每个 Deployment。Spinnaker 的流量规则也在编排视图里，不散落到每个 server group。

因此工作台用一张「入口染色」卡看这件事，不在 Hero 上单挂一个同步按钮，也不让用户到每个会话再配一遍。选哪一种策略在独立页里改，卡上只留摘要和「写入入口」。发版单的环境卡只显示这次是不是全链路、染色摘要、有没有切到全量，以及「去全链路」。调权重、切流和名单都不在发版单上改。目录见 [traffic/DYE_STRATEGY.md](../traffic/DYE_STRATEGY.md)。

| 项 | 谁定 | 本页怎么呈现 |
|----|------|----------------|
| Header 名 | 平台，`x-release-tag`（与流量 catalog 一致） | 只读。另起名字会和注册中心、应用透传对不齐 |
| 取值 | 本次 `release_tag` | 只读，可复制 `Header: 值` |
| 写到哪 | 创建时指定的入口成员 | 只读展示。改入口等于换一条路由，不在进行中随手改 |
| 策略 | 这次发布显式选择。未选择则不盖标 | 卡上是摘要。编辑走独立页，不在这张卡里填名单 |
| 何时写入 | 人点「写入入口」，或办结时入口会话仍在则自动写 | 卡上的主操作。还没选策略时不可用 |
| 清理 | 办结 / 取消 | 卡上状态变为已清理 |

用户 Id、IP、User-Agent、租户 Namespace 都只决定要不要盖 `x-release-tag`。盖标记是公共动作，策略不能另起头名。单服务灰度会话里的 Header 白名单仍只服务那一个服务，不写这条全链路标记。

| 策略 | 说明 |
|------|------|
| **Entry 服务** | Program 指定 `entry_service_id` + `entry_lane_id`；`POST …/sync_entry_gateway` 对入口 Session 代发 `sync_gateway_tag` |
| **Per-session** | 不属于全链路的会话仍可单独 `sync_gateway_tag`。全链路成员不再从会话盖标；入口只走工作台的染色计划 |
| **办结清理** | 成员 Session `complete`/`cancel` 时清该 lane 的 `x-release-tag` |

---

## 6. API  sketch

前缀：`/api/devops-server/v1/release_program`（P7 已移除 `dye_groups` 别名）

| 方法 | 路径 | 说明 |
|------|------|------|
| POST | `/release_program` | 创建即 running（生成共享 tag + N 个 Session） |
| GET | `/release_program` | 列表（按 env / status） |
| GET | `/release_program/{id}` | 详情 + 成员矩阵（含 `next_hint`、`complete_block_reason`） |
| POST | `/release_program/{id}/complete` | 办结编排；入口会话仍进行时自动 `sync_gateway_tag`；`force` 跳过未验证 |
| POST | `/release_program/{id}/cancel` | 取消编排 |
| POST | `/release_program/{id}/sync_entry_gateway` | 入口网关染色 |

> `draft` → `start`、追加成员 API 为二期产品化项；当前创建即开跑。

ReleaseSession 扩展（已有）：

- `progress.release_program_id`
- 详情页链到 Program 工作台

---

## 7. 页面信息架构

```text
运维部署
├── 全链路发布（ReleaseProgram 列表）     ← 新的一级菜单
│   ├── 新建：选环境 → 选成员（服务+泳道）→ 会话类型 → 创建
│   └── 详情工作台（Hero + 成员矩阵）
│       ├── 入口染色卡：策略摘要、标记、入口、状态、写入入口
│       └── 染色策略（独立页）：下拉选策略，保存后回到工作台再写入
│       ├── 总览：整体进度与办结门禁
│       ├── 成员表：服务 | 泳道 | Session 状态 | 验证 | 快捷跳转 Session
│       └── Hero 只留编排终态：办结 / 强制办结 / 取消
└── 发布会话（ReleaseSession 列表）       ← 现有，单服务
    └── 详情：顶部显示「所属全链路发布 xxx」链接
```

**成员矩阵** 是全链路的核心视图（比 today 的 DyeGroup 表多：顺序、阶段、verified、最近 deploy）。

---

## 8. 与 Pipeline 的关系（三期）

| Pipeline 步骤 | 行为 |
|---------------|------|
| `release_session.open` | 现有：开 **单服务** 会话 |
| `release_program.open` | 新开：按模板/参数创建 Program + members，挂起至 `program.completed` |

Blueprint 可维护 **链路模板**（成员 service_id 列表 + 默认 lane 命名规则），Program 创建时实例化。

---

## 9. 从 DyeGroup MVP 演进

| 现状 `DyeGroup` | 目标 `ReleaseProgram` |
|-----------------|----------------------|
| 创建即建 session | 可选 `draft` → `start` 两阶段 |
| 无列表 API | 列表 + 筛选 |
| 无 Program 级 complete | 批量办结 + 清 tag |
| `dye_group_id` on session | `release_program_id`（兼容别名） |
| 路由 `/dye-groups/*` | `/release-programs/*`（旧路由 deprecated 一版） |

**迁移（已完成）**：数据表 `mdeploy_release_programs`；Session 字段 `release_program_id`（读时暴露 `dye_group_id` 别名）；前端 `/release-programs/*`。

---

## 10. 实施分期建议

| 阶段 | 内容 |
|------|------|
| **P0（已有）** | DyeGroup：多 session + 共享 tag + 简单详情 |
| **P1（已实施）** | 重命名为 ReleaseProgram；列表页 + 详情矩阵；`release_program_id`；Program complete/cancel |
| **P2（已实施）** | Entry 网关 `sync_entry_gateway`；成员 order/phase；办结前全 verified 校验 |
| **P3（已实施）** | Pipeline `release_program_open` 插件；链路模板 `release_full_link_pipeline.template.json` |
| **P4（已实施）** | catalog `link_templates`；任务详情 ↔ Program 互链；创建页模板填充；强制办结 UI |
| **P5（已实施）** | 前端 `ReleaseProgramCreatePage` 正式命名；移除废弃 DyeGroup 页面 |
| **P6（已实施）** | 租户级链路模板 CRUD；catalog `link_templates` 改 DB |
| **P7（已实施）** | 移除 `/dye_groups`、`dye_group_id` API 别名（breaking） |
| **P8（已实施）** | 办结时入口会话仍进行则自动注入 x-release-tag；成员已办结不卡；成员 `next_hint`；Program×APISIX 冒烟；清 tag PATCH 修复 |

---

## 11. 命名建议（评审拍板）

| 候选 | 中文 | 说明 |
|------|------|------|
| **ReleaseProgram** | 全链路发布 / 发布编排 | 推荐：与 ReleaseSession 对称，层级清晰 |
| LinkRelease | 链路发布 | 偏业务口语 |
| DyeGroup | 染色组 | 已实现 MVP；偏技术 tag，不适合做一级菜单名 |

产品菜单建议：**全链路发布**；代码实体：**ReleaseProgram**；discovery 包内保留 tag 注入逻辑，Program 编排可独立 `release_program` 模块或放在 `mdeploy/release_program`。
