# Agent

架构、冷热数据、状态机、故障域与安全见 [DISPATCH_DESIGN.md](./DISPATCH_DESIGN.md)。  
通信帧见 [protocol/README.md](./protocol/README.md)。

| 层 | 职责 | 数据 |
|----|------|------|
| Inventory | 档案 CRUD | MySQL |
| Presence | 在线会话、容量、调度索引 | Redis |
| Agent Gateway | WebSocket 连接（L2 进程，不是节点档案） | 进程内存 |
| Agent Metric | 运行实例指标上报 | `flow/agent_metric` |
| Dispatch | 点对点投递 + ACK | Fabric |
| Schedule | 选 Agent | 只读 Presence |
| Orchestration | 任务状态机 | MySQL Task |

状态机见 §4。容量排队见 §6.5。上下线见 §6.6。取消见 §6.7。实施阶段见 §20。
