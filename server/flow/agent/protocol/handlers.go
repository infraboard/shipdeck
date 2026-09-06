package protocol

import (
	"sync"

	"github.com/infraboard/mcube/v2/ioc/config/log"
)

var (
	//消息处理器 类型 -> 处理器 type -> handler
	messageHandlers map[MessageType]MessageHandler

	mu sync.RWMutex
)

// RegisterMessageHandler 注册消息处理器
func RegisterMessageHandler(msgType MessageType, handler MessageHandler) {
	mu.Lock()
	defer mu.Unlock()

	// 初始化消息处理器
	if messageHandlers == nil {
		messageHandlers = make(map[MessageType]MessageHandler)
	}

	// 如果消息处理器已存在，则覆盖
	if _, ok := messageHandlers[msgType]; ok {
		log.L().Warn().Str("msg_type", string(msgType)).Msg("消息处理器已存在，覆盖")
	}

	// 注册消息处理器
	messageHandlers[msgType] = handler
}

// GetMessageHandler 获取消息处理器
func GetMessageHandler(msgType MessageType) MessageHandler {
	mu.RLock()
	defer mu.RUnlock()
	return messageHandlers[msgType]
}
