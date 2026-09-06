package protocol

import (
	"bytes"
	"compress/gzip"
	"encoding/json"
	"fmt"
	"io"

	"github.com/infraboard/mcube/v2/ioc/config/bus"
)

func NewMessage(msgType MessageType) *Message {
	return &Message{
		Header: NewMessageHeader(msgType),
	}
}

// 消息体
type Message struct {
	// 消息头
	Header *MessageHeader
	// 消息头数据(JSON格式)
	Headers json.RawMessage
	// 消息体(二进制格式)
	Body []byte
}

func (e *Message) ToBusEvent(topic string) *bus.Event {
	data, _ := json.Marshal(e)
	return &bus.Event{
		Subject: topic,
		Data:    data,
	}
}

func (m *Message) GetMessageID() string {
	return m.Header.GetMessageID()
}

func (m *Message) GetRequestID() string {
	return m.Header.GetRequestID()
}

func (m *Message) GetMessageType() MessageType {
	return m.Header.GetMessageType()
}

func (m *Message) SetJSONBody(v any) error {
	data, err := json.Marshal(v)
	if err != nil {
		return err
	}
	m.Body = data
	m.Header.BodyLen = uint32(len(data))
	m.Header.SetFlag(FLAG_JSON_BODY)
	return nil
}

func (m *Message) SetBinaryBody(data []byte) {
	m.Body = data
	m.Header.BodyLen = uint32(len(data))
	m.Header.SetFlag(FLAG_BINARY_BODY)
}

func (m *Message) SetHeaders(v any) error {
	data, err := json.Marshal(v)
	if err != nil {
		return err
	}
	m.Headers = data
	m.Header.HeadersLen = uint32(len(data))
	return nil
}

func (m *Message) GetJSONBody(v any) error {
	if !m.Header.HasFlag(FLAG_JSON_BODY) {
		return fmt.Errorf("body is not JSON format")
	}
	body := m.Body
	if m.Header.HasFlag(FLAG_COMPRESSED) {
		r, err := gzip.NewReader(bytes.NewReader(body))
		if err != nil {
			return err
		}
		defer r.Close()
		body, err = io.ReadAll(r)
		if err != nil {
			return err
		}
	}
	return json.Unmarshal(body, v)
}

func (m *Message) GetHeaders(v any) error {
	if len(m.Headers) == 0 {
		return fmt.Errorf("no headers present")
	}
	return json.Unmarshal(m.Headers, v)
}

func (m *Message) Encode() ([]byte, error) {
	headerBytes := m.Header.Encode()
	totalSize := HeaderSize + len(m.Headers) + len(m.Body)
	buf := make([]byte, 0, totalSize)
	buf = append(buf, headerBytes...)
	if len(m.Headers) > 0 {
		buf = append(buf, m.Headers...)
	}
	if len(m.Body) > 0 {
		buf = append(buf, m.Body...)
	}
	return buf, nil
}

func DecodeMessage(data []byte) (*Message, error) {
	if len(data) < HeaderSize {
		return nil, fmt.Errorf("data too short")
	}
	header, err := DecodeHeader(data[:HeaderSize])
	if err != nil {
		return nil, err
	}
	if err := header.Validate(); err != nil {
		return nil, err
	}
	msg := &Message{Header: header}
	offset := HeaderSize
	if header.HeadersLen > 0 {
		if len(data) < offset+int(header.HeadersLen) {
			return nil, fmt.Errorf("insufficient data for headers")
		}
		msg.Headers = data[offset : offset+int(header.HeadersLen)]
		offset += int(header.HeadersLen)
	}
	if header.BodyLen > 0 {
		if len(data) < offset+int(header.BodyLen) {
			return nil, fmt.Errorf("insufficient data for body")
		}
		msg.Body = data[offset : offset+int(header.BodyLen)]
	}
	return msg, nil
}
