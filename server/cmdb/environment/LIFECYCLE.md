# 环境生命周期状态机

> CMDB Environment 的**生产周期**说明。环境是部署入口，状态变更影响面大，必须按本状态机执行，禁止跳步、禁止语义含糊的「停用」。

## 1. 设计原则

1. **先筹备、再服役**：环境不是创建即可用，需经过 `setup` 完成公共设施与准入准备。
2. **生命周期 ≠ 运行健康**：机房抖动、容量紧张属于运行降级（health），不占用本生命周期枚举。
3. **每态写清四件事**：能否新建部署、存量是否仍跑、底层资源是否释放、能否回退。
4. **资源释放只发生在明确节点**：`retired`（已关闭）默认**不释放**资源；`archived`（已归档）表示已释放或平台不再托管。
5. **状态转移由后端强制校验**，前端仅展示合法下一跳。

## 2. 主状态机

```text
        ┌─────────┐  筹备完成                    ┌─────────┐
        │  setup  │ ───────────────────────────► │ active  │
        │ 筹备中  │                              │  可用   │
        └────┬────┘                              └────┬────┘
             │ 筹备放弃                                │ 填公告 + migrate_to + sunset_at
             │ （保留资源）                             ▼
             │                                   ┌────────────┐
             │                    取消退役 ◄──── │ sunsetting │
             │                                   │ 即将关闭   │
             │                                   └─────┬──────┘
             │                                         │ 确认关闭
             ▼                                         ▼
        ┌─────────┐  ◄────── 误关挽回 ────────  ┌────────────┐
        │ retired │                             │  retired   │
        │ 已关闭  │  （与上为同一状态）          │  已关闭    │
        └────┬────┘                             └─────┬──────┘
             │ 资源已回收确认                           │
             └──────────────────┬──────────────────────┘
                                ▼
                          ┌────────────┐
                          │  archived  │
                          │  已归档    │
                          └─────┬──────┘
                                │ 可选硬删除
                                ▼
                             deleted
```

简化主路径：

```text
setup → active → sunsetting → retired → archived
```

### 状态编码与文案

| 编码 | UI 文案 | 一句话 |
|------|---------|--------|
| `setup` | 筹备中 | 公共设施/准入准备中；**不可正式部署** |
| `active` | 可用 | 正常服役，可部署 |
| `sunsetting` | 即将关闭 | 过渡期：强提示迁移；**资源未释放** |
| `retired` | 已关闭 | 禁止部署；**资源默认仍保留，待回收** |
| `archived` | 已归档 | 只读历史；**资源已释放或不再托管** |

### 历史别名（兼容读入，写入归一）

| 旧值 | 归一为 |
|------|--------|
| `deprecating` | `sunsetting` |
| `disabled` | `retired` |

新建环境默认状态：`setup`。

## 3. 能力矩阵

| 能力 | setup | active | sunsetting | retired | archived |
|------|:-----:|:------:|:----------:|:-------:|:--------:|
| 列表可见 | ✅ | ✅ | ✅（醒目标签） | ✅ | 默认可筛 |
| 可选为正式部署目标 | ❌ | ✅ | ✅（公告提示） | ❌ | ❌ |
| 调试 / 联调（若 AllowDebug） | 建议仅此 | ✅ | 按策略 | ❌ | ❌ |
| 存量负载继续跑 | —（尚未服役） | ✅ | ✅ | ✅（冻结） | ❌ |
| 编辑公共设施 / 运行平台 | ✅ | ✅ | ✅ | 只读为主 | ❌ |
| **底层资源释放** | 筹备中 | — | ❌ | **❌ 默认不释放** | **✅** |
| 回退 | — | → setup | → active | → sunsetting | ❌ |

### `deprecation_policy`（仅 sunsetting 生效）

| 值 | 含义 |
|----|------|
| `warn` | 仅提示，仍允许部署（默认） |
| `block_new` | 禁止新建部署 |
| `block_all` | 禁止一切部署 |

## 4. 合法转移

| From → To | 条件 |
|-----------|------|
| `setup` → `active` | 筹备完成，可正式接收部署 |
| `setup` → `retired` | 筹备放弃，保留已创建资源便于清理 |
| `active` → `setup` | 退回筹备（误开服役 / 尚未就绪） |
| `active` → `sunsetting` | 必填 Markdown 公告、`migrate_to`；建议填 `sunset_at` |
| `sunsetting` → `active` | 取消退役 |
| `sunsetting` → `retired` | 确认逻辑下线；**不释放资源** |
| `retired` → `sunsetting` | 误关挽回；须仍具备公告与 migrate_to |
| `retired` → `archived` | `resource_release_status` 为 `released` 或 `external` |
| `archived` → * | **禁止**状态回退 |

**禁止跳步**：例如 `setup` → `sunsetting`，`active` → `retired` / `archived`。

同状态更新（仅改其它字段）始终允许。

## 5. 资源释放模型

| 字段 | 说明 |
|------|------|
| `resource_release_status` | `none` / `pending` / `released` / `external` |
| `resource_released_at` | 释放完成时间 |
| `resource_release_note` | 工单号 / 备注 |

1. `setup` / `active` / `sunsetting` / `retired` + `none|pending`：资源仍在或回收中。  
2. 回收完成 → `released`（或 `external`）→ 进入 `archived`。  
3. 归档后平台只保留元数据与公告/迁移记录。

## 6. 与运行「降级」的边界

```text
lifecycle : setup | active | sunsetting | retired | archived
health    : healthy | degraded | unavailable   ← 可选第二维，不混入 status
```

## 7. 产品操作指引

1. **创建环境**：默认 `筹备中`，完成集群/网络/凭证/准入后再切到 `可用`。  
2. **计划下线**：`可用` → `即将关闭`，写清 Markdown 公告与迁移目标。  
3. **过渡期结束**：`即将关闭` → `已关闭`（资源仍在）。  
4. **回收完成**：确认释放状态后 `已关闭` → `已归档`。  
5. **筹备放弃**：`筹备中` → `已关闭`，再回收归档。  
6. **误操作**：`即将关闭` 可回 `可用`；`已关闭` 可回 `即将关闭`。
