# Agent 和 Server通信协议定制

JSON: JSON不方便处理二进制数据，比如 文件上传下载, 日志(带颜色), ...

## Protocol 协议设计(二进制协议)

### 3.1 消息结构
```
┌──────────────┬────────────────┬─────────────────┐
│ Fixed Header │  Headers (可选) │  Body (可选)    │
│   40 bytes   │   JSON/Proto   │  Binary/JSON    │
└──────────────┴────────────────┴─────────────────┘
```

### 3.2 Fixed Header (40 bytes)
```go
type MessageHeader struct {
    // 协议标识区 (8 bytes)
    Magic       [4]byte   // "DAGP" (0x4B465058) DevOps Agent Gateway Potocol
    Version     uint8     // 协议版本 (当前固定为1)
    MessageType uint8     // 消息类型（见消息类型表）
    Flags       uint16    // 标志位
    
    // ID区 (16 bytes)
    MessageID   [16]byte  // 消息唯一ID (UUID)
    
    // 载荷区 (8 bytes)
    HeadersLen  uint32    // Headers部分长度（0表示无）
    BodyLen     uint32    // Body部分长度（0表示无）
    
    // 状态与预留区 (8 bytes)
    StatusCode  uint16    // 状态码（HTTP风格，0=无状态）
    Reserved1   uint16    // 预留（未来可用于子类型等）
    Reserved2   uint32    // 预留
}
```

**设计说明**：
- TaskID 不放在固定头部，理由如下：
  1. 并非所有消息都需要（心跳、HTTP代理、指标等不需要）
  2. 与现有 V1 一致，TaskID 都在 Body 中
  3. 精简固定头部，减少 16 字节开销
  4. MessageID 足够用于消息路由和追踪
