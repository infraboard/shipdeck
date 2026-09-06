# Agent Metric

Agent **运行实例**指标：上报、入库、查询、过期清理。

- 不是 Agent Gateway。Gateway 是 `flow/agent` 的 L2（连接 / Drain / Presence）。
- Gateway 主机 CPU/内存由 k8s / Prometheus 管，本包不登记。

表名仍为 `devops_node_metrics`（历史表，按 `agent_id`）。
