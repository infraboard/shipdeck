# 消息处理

```go
// 注册消息处理器
// conn.RegisterMessageHandler(agent.MESSAGE_TYPE_AGENT_METRIC, NewMetricResponseHandler(i.log))
// conn.RegisterMessageHandler(agent.MESSAGE_TYPE_TASK_RESULT, i.taskDispatcher)
// conn.RegisterMessageHandler(agent.MESSAGE_TYPE_TASK_LOG, i.taskDispatcher)
// conn.RegisterMessageHandler(agent.MESSAGE_TYPE_TASK_CONFIRM, i.taskDispatcher)
```