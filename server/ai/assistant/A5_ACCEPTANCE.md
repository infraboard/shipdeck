# A5 验收：真实工单挂上 session / digest 深链

设计：[AI_INTEGRATION_DESIGN.md](../../../docs/AI_INTEGRATION_DESIGN.md) §9.1 A5

## 契约（工程已交付）

| 字段 | 来源 |
|------|------|
| `ticket_writeback.suggested_change_path` | 首条候选 `/ops/release-sessions/{id}` |
| `ticket_writeback.digest` | 制品 digest（可空，但 path/digest **至少一个**） |
| `ticket_writeback.paste_text` | 一行可贴工单评论 |
| `ticket_writeback.a5_pass` | 契约通过标志（Pack 内） |
| ChatOps `deep_links[]` / `ticket_writeback` | 同构，便于 Bot 回写 |

绝对 URL：`{SHIPDECK_ORIGIN}` + `suggested_change_path`（Origin 由部署决定，控制面不写死域名）。

## 现场签收步骤

1. 准备空间 `ai_reader` Key（[AI_READER_SETUP.md](../AI_READER_SETUP.md)）。  
2. 选定真实告警/工单：记下 `service_id`、`environment_id`、告警时刻。  
3. 调用其一：
   - `POST /assistant/correlate-changes` → 读 `resources.ticket_writeback`
   - `POST /assistant/chatops` → 读顶层 `ticket_writeback`
4. 将 `paste_text` 或 `suggested_change_path` / `digest` 写入工单「疑似变更」。  
5. 浏览器打开 `{ORIGIN}{suggested_change_path}`，确认能看到对应发布会话或制品 digest。  
6. **签收**：工单字段非空且链接可打开 → A5 通过。

无候选时：`empty=true` + `reason`；不算失败契约，需核对服务/环境/时间窗（A1～A2）。

## 自动化（契约冒烟）

```bash
# 需控制面已启动 + Key；无候选时脚本以 SKIP 结束（非 FAIL）
SHIPDECK_BASE_URL=https://devops.example.com \
SHIPDECK_API_KEY=… \
SHIPDECK_NAMESPACE=mobile_app \
SERVICE_ID=… ENVIRONMENT_ID=… \
  ./server/scripts/ai-a5-ticket-writeback.sh
```

单元测试：`go test ./server/ai/assistant/ -run TicketWriteback`

## 通过标准（冻结）

| # | 标准 |
|---|------|
| A5-1 | 响应含 `ticket_writeback`（或 ChatOps 同字段） |
| A5-2 | 有候选时 `a5_pass=true` 且 path 或 digest 非空 |
| A5-3 | 现场工单可打开 session 页 **或** 工单上可见 digest |

P2 工程退出：A5-1/A5-2 由本仓库契约 + 测试覆盖；A5-3 由现场清单签收。
