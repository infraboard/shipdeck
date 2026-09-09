# correlate（告警 → 变更）

- IoC：`APP_NAME=ai_correlate`
- HTTP：经 `POST /assistant/correlate-changes`（返回 `alert_change` Pack）
- 匹配：`service_id` / `environment_id` + 时间窗内发布会话；可降级空候选

见 [CORRELATE.md](./CORRELATE.md) 与设计 §9.1。
