package protocol

import (
	"encoding/binary"
	"fmt"

	"github.com/google/uuid"
)

const (
	MagicNumber     uint32 = 0x44414750 // "DAGP" (0x44414750) DevOps Agent Gateway Potocol
	ProtocolVersion uint8  = 2
	HeaderSize             = 56
)

// 消息头 56 bytes
type MessageHeader struct {
	// 协议标识区 (8 bytes)
	// "DAGP" (0x44414750) DevOps Agent Gateway Potocol
	Magic [4]byte
	// 协议版本 (1 byte)
	Version uint8
	// 消息类型 (1 byte)
	MessageType uint8
	// 标志位 (2 bytes)
	Flags uint16
	// 消息ID (16 bytes)
	MessageID [16]byte
	// 头部长度 (4 bytes)
	HeadersLen uint32
	// 体长度 (4 bytes)
	BodyLen uint32
	// 状态码 (2 bytes)
	StatusCode uint16
	// 请求/链路 ID (16 bytes)，可与 MessageID 区分用于关联上下游
	RequestID [16]byte
	// 预留 (2 bytes)
	Reserved1 uint16
	// 预留 (4 bytes)
	Reserved2 uint32
}

func (h *MessageHeader) GetMessageType() MessageType {
	return MessageType(h.MessageType)
}

func NewMessageHeader(msgType MessageType) *MessageHeader {
	header := &MessageHeader{
		Version:     ProtocolVersion,
		MessageType: uint8(msgType),
		MessageID:   uuid.New(),
	}
	binary.BigEndian.PutUint32(header.Magic[:], MagicNumber)
	return header
}

// 40 bytes 编码
func (h *MessageHeader) Encode() []byte {
	buf := make([]byte, HeaderSize)
	copy(buf[0:4], h.Magic[:])
	buf[4] = h.Version
	buf[5] = h.MessageType
	binary.BigEndian.PutUint16(buf[6:8], h.Flags)
	copy(buf[8:24], h.MessageID[:])
	binary.BigEndian.PutUint32(buf[24:28], h.HeadersLen)
	binary.BigEndian.PutUint32(buf[28:32], h.BodyLen)
	binary.BigEndian.PutUint16(buf[32:34], h.StatusCode)
	copy(buf[34:50], h.RequestID[:])
	binary.BigEndian.PutUint16(buf[50:52], h.Reserved1)
	binary.BigEndian.PutUint32(buf[52:56], h.Reserved2)
	return buf
}

// 56 bytes 解码
func DecodeHeader(data []byte) (*MessageHeader, error) {
	if len(data) < HeaderSize {
		return nil, fmt.Errorf("data too short")
	}
	header := &MessageHeader{}
	copy(header.Magic[:], data[0:4])
	header.Version = data[4]
	header.MessageType = data[5]
	header.Flags = binary.BigEndian.Uint16(data[6:8])
	copy(header.MessageID[:], data[8:24])
	header.HeadersLen = binary.BigEndian.Uint32(data[24:28])
	header.BodyLen = binary.BigEndian.Uint32(data[28:32])
	header.StatusCode = binary.BigEndian.Uint16(data[32:34])
	copy(header.RequestID[:], data[34:50])
	header.Reserved1 = binary.BigEndian.Uint16(data[50:52])
	header.Reserved2 = binary.BigEndian.Uint32(data[52:56])
	return header, nil
}

func (h *MessageHeader) Validate() error {
	magic := binary.BigEndian.Uint32(h.Magic[:])
	if magic != MagicNumber {
		return fmt.Errorf("invalid magic")
	}
	if h.Version != ProtocolVersion {
		return fmt.Errorf("unsupported version")
	}
	if !IsValidMessageType(MessageType(h.MessageType)) {
		return fmt.Errorf("invalid message type")
	}
	return nil
}

func (h *MessageHeader) GetMessageID() string {
	id, _ := uuid.FromBytes(h.MessageID[:])
	return id.String()
}

func (h *MessageHeader) SetMessageID(id uuid.UUID) {
	copy(h.MessageID[:], id[:])
}

func (h *MessageHeader) GetRequestID() string {
	var z [16]byte
	if h.RequestID == z {
		return ""
	}
	id, err := uuid.FromBytes(h.RequestID[:])
	if err != nil {
		return ""
	}
	return id.String()
}

func (h *MessageHeader) SetRequestID(id uuid.UUID) {
	copy(h.RequestID[:], id[:])
}

func (h *MessageHeader) HasFlag(flag Flag) bool {
	return (h.Flags & uint16(flag)) != 0
}

func (h *MessageHeader) SetFlag(flag Flag) {
	h.Flags |= uint16(flag)
}

func (h *MessageHeader) ClearFlag(flag Flag) {
	h.Flags &^= uint16(flag)
}

func (h *MessageHeader) TotalSize() uint32 {
	return uint32(HeaderSize) + h.HeadersLen + h.BodyLen
}
