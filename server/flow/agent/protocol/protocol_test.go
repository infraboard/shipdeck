package protocol

import (
	"bytes"
	"compress/gzip"
	"encoding/json"
	"io"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// ==================== Header Tests ====================

func TestMessageHeaderEncodeAndDecode(t *testing.T) {
	header := NewMessageHeader(MSG_TYPE_TASK_RUN)
	header.SetFlag(FLAG_JSON_BODY)
	header.SetFlag(FLAG_NEED_ACK)
	header.HeadersLen = 100
	header.BodyLen = 500
	header.StatusCode = 200
	reqID := uuid.New()
	header.SetRequestID(reqID)

	// 编码
	data := header.Encode()
	assert.Equal(t, HeaderSize, len(data))

	// 解码
	decoded, err := DecodeHeader(data)
	require.NoError(t, err)

	// 验证
	assert.Equal(t, header.Version, decoded.Version)
	assert.Equal(t, header.MessageType, decoded.MessageType)
	assert.Equal(t, header.Flags, decoded.Flags)
	assert.Equal(t, header.MessageID, decoded.MessageID)
	assert.Equal(t, header.HeadersLen, decoded.HeadersLen)
	assert.Equal(t, header.BodyLen, decoded.BodyLen)
	assert.Equal(t, header.StatusCode, decoded.StatusCode)
	assert.Equal(t, header.RequestID, decoded.RequestID)
	assert.Equal(t, reqID.String(), decoded.GetRequestID())
}

func TestMessageHeaderValidate(t *testing.T) {
	tests := []struct {
		name    string
		setup   func(*MessageHeader)
		wantErr bool
	}{
		{
			name:    "valid header",
			setup:   func(h *MessageHeader) {},
			wantErr: false,
		},
		{
			name: "invalid magic",
			setup: func(h *MessageHeader) {
				h.Magic[0] = 0xFF
			},
			wantErr: true,
		},
		{
			name: "invalid version",
			setup: func(h *MessageHeader) {
				h.Version = 99
			},
			wantErr: true,
		},
		{
			name: "invalid message type",
			setup: func(h *MessageHeader) {
				h.MessageType = 0xFF
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			header := NewMessageHeader(MSG_TYPE_HEARTBEAT)
			tt.setup(header)

			err := header.Validate()
			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

func TestMessageHeaderFlags(t *testing.T) {
	header := NewMessageHeader(MSG_TYPE_TASK_RUN)

	// 测试设置标志位
	assert.False(t, header.HasFlag(FLAG_JSON_BODY))
	header.SetFlag(FLAG_JSON_BODY)
	assert.True(t, header.HasFlag(FLAG_JSON_BODY))

	// 测试清除标志位
	header.ClearFlag(FLAG_JSON_BODY)
	assert.False(t, header.HasFlag(FLAG_JSON_BODY))

	// 测试多个标志位
	header.SetFlag(FLAG_JSON_BODY)
	header.SetFlag(FLAG_NEED_ACK)
	assert.True(t, header.HasFlag(FLAG_JSON_BODY))
	assert.True(t, header.HasFlag(FLAG_NEED_ACK))
	assert.False(t, header.HasFlag(FLAG_COMPRESSED))
}

func TestMessageHeaderGetSetMessageID(t *testing.T) {
	header := NewMessageHeader(MSG_TYPE_TASK_RUN)

	// 测试获取MessageID
	id1 := header.GetMessageID()
	assert.NotEmpty(t, id1)

	// 测试设置MessageID
	newID := uuid.New()
	header.SetMessageID(newID)
	id2 := header.GetMessageID()
	assert.Equal(t, newID.String(), id2)
}

func TestMessageHeaderGetSetRequestID(t *testing.T) {
	header := NewMessageHeader(MSG_TYPE_TASK_RUN)
	assert.Empty(t, header.GetRequestID())

	rid := uuid.New()
	header.SetRequestID(rid)
	assert.Equal(t, rid.String(), header.GetRequestID())
}

func TestMessageHeaderTotalSize(t *testing.T) {
	header := NewMessageHeader(MSG_TYPE_TASK_RUN)
	header.HeadersLen = 100
	header.BodyLen = 500

	totalSize := header.TotalSize()
	assert.Equal(t, uint32(HeaderSize+100+500), totalSize)
}

// ==================== Message Tests ====================

func TestMessageEncodeAndDecode(t *testing.T) {
	msg := NewMessage(MSG_TYPE_TASK_RUN)
	msg.Header.SetFlag(FLAG_JSON_BODY)

	body := map[string]any{
		"task_id": "test-task-123",
		"action":  "run_task",
	}

	err := msg.SetJSONBody(body)
	require.NoError(t, err)

	// 编码
	data, err := msg.Encode()
	require.NoError(t, err)
	assert.Greater(t, len(data), HeaderSize)

	// 解码
	decoded, err := DecodeMessage(data)
	require.NoError(t, err)

	// 验证
	assert.Equal(t, msg.Header.MessageType, decoded.Header.MessageType)
	assert.Equal(t, msg.Header.Flags, decoded.Header.Flags)
	assert.Equal(t, msg.Header.BodyLen, decoded.Header.BodyLen)

	// 验证Body内容
	var decodedBody map[string]any
	err = decoded.GetJSONBody(&decodedBody)
	require.NoError(t, err)
	assert.Equal(t, "test-task-123", decodedBody["task_id"])
	assert.Equal(t, "run_task", decodedBody["action"])
}

func TestMessageSetGetJSONBody(t *testing.T) {
	msg := NewMessage(MSG_TYPE_TASK_RESULT)

	bodyData := map[string]interface{}{
		"status":  "success",
		"message": "Task completed",
		"data": map[string]interface{}{
			"count": 42,
		},
	}

	err := msg.SetJSONBody(bodyData)
	require.NoError(t, err)
	assert.True(t, msg.Header.HasFlag(FLAG_JSON_BODY))
	assert.Greater(t, msg.Header.BodyLen, uint32(0))

	var decoded map[string]interface{}
	err = msg.GetJSONBody(&decoded)
	require.NoError(t, err)
	assert.Equal(t, "success", decoded["status"])
	assert.Equal(t, "Task completed", decoded["message"])
}

func TestDecodeMessageInvalidData(t *testing.T) {
	// 数据太短
	_, err := DecodeMessage([]byte{0x01, 0x02})
	assert.Error(t, err)

	// 无效的魔数
	invalidHeader := NewMessageHeader(MSG_TYPE_HEARTBEAT)
	invalidHeader.Magic[0] = 0xFF
	data := invalidHeader.Encode()
	_, err = DecodeMessage(data)
	assert.Error(t, err)
}

// ==================== Type Tests ====================

func TestIsValidMessageType(t *testing.T) {
	validTypes := []MessageType{
		MSG_TYPE_HEARTBEAT,
		MSG_TYPE_AUTH,
		MSG_TYPE_TASK_RUN,
		MSG_TYPE_TASK_RESULT,
		MSG_TYPE_TASK_LOG,
		MSG_TYPE_AGENT_METRIC,
	}

	for _, msgType := range validTypes {
		assert.True(t, IsValidMessageType(msgType), "Type %d should be valid", msgType)
	}

	// 测试无效类型
	assert.False(t, IsValidMessageType(MessageType(0xFF)))
	assert.False(t, IsValidMessageType(MessageType(0x99)))
}

// ==================== Edge Cases ====================

func TestMessageWithEmptyBody(t *testing.T) {
	msg := NewMessage(MSG_TYPE_HEARTBEAT)

	data, err := msg.Encode()
	require.NoError(t, err)
	assert.Equal(t, HeaderSize, len(data))

	decoded, err := DecodeMessage(data)
	require.NoError(t, err)
	assert.Equal(t, uint32(0), decoded.Header.BodyLen)
	assert.Empty(t, decoded.Body)
}

func TestMessageWithLargeBody(t *testing.T) {
	msg := NewMessage(MSG_TYPE_TASK_LOG)

	// 创建大Body
	largeData := make([]byte, 100000) // 100KB
	for i := range largeData {
		largeData[i] = byte(i % 256)
	}
	msg.SetBinaryBody(largeData)

	// 编码解码
	data, err := msg.Encode()
	require.NoError(t, err)

	decoded, err := DecodeMessage(data)
	require.NoError(t, err)
	assert.Equal(t, largeData, decoded.Body)
}

func TestDecodeHeaderTooShort(t *testing.T) {
	_, err := DecodeHeader([]byte{0x01, 0x02, 0x03})
	assert.Error(t, err)
}

func TestMessageEncodeWithNoHeadersNoBody(t *testing.T) {
	msg := NewMessage(MSG_TYPE_HEARTBEAT)

	data, err := msg.Encode()
	require.NoError(t, err)
	assert.Equal(t, HeaderSize, len(data))
}

// ==================== Compression Tests ====================

func TestMessageWithGzipCompression(t *testing.T) {
	msg := NewMessage(MSG_TYPE_TASK_LOG)

	// 创建可压缩的重复数据
	repeatableData := make([]byte, 10000)
	for i := range repeatableData {
		repeatableData[i] = 'A' // 重复字符,便于压缩
	}

	// 手动压缩数据
	var buf bytes.Buffer
	gw := gzip.NewWriter(&buf)
	_, err := gw.Write(repeatableData)
	require.NoError(t, err)
	err = gw.Close()
	require.NoError(t, err)

	// 设置压缩后的数据
	msg.SetBinaryBody(buf.Bytes())
	msg.Header.SetFlag(FLAG_COMPRESSED)

	// 验证压缩后的数据小于原始数据
	assert.Less(t, len(msg.Body), len(repeatableData), "压缩后的数据应该更小")

	// 编码
	data, err := msg.Encode()
	require.NoError(t, err)

	// 解码
	decoded, err := DecodeMessage(data)
	require.NoError(t, err)
	assert.True(t, decoded.Header.HasFlag(FLAG_COMPRESSED))

	// 手动解压验证
	gr, err := gzip.NewReader(bytes.NewReader(decoded.Body))
	require.NoError(t, err)
	decompressed, err := io.ReadAll(gr)
	require.NoError(t, err)
	gr.Close()

	assert.Equal(t, repeatableData, decompressed)
}

func TestMessageWithGzipCompressionJSONBody(t *testing.T) {
	msg := NewMessage(MSG_TYPE_TASK_RESULT)

	// 创建较大的JSON数据
	largeJSON := map[string]interface{}{
		"result": "success",
		"data":   make([]string, 1000),
	}
	for i := range 1000 {
		largeJSON["data"].([]string)[i] = "This is a test message for compression"
	}

	// 序列化JSON
	jsonData, err := json.Marshal(largeJSON)
	require.NoError(t, err)

	// 手动压缩数据
	var buf bytes.Buffer
	gw := gzip.NewWriter(&buf)
	_, err = gw.Write(jsonData)
	require.NoError(t, err)
	err = gw.Close()
	require.NoError(t, err)

	// 设置压缩后的数据
	msg.Body = buf.Bytes()
	msg.Header.BodyLen = uint32(len(buf.Bytes()))
	msg.Header.SetFlag(FLAG_JSON_BODY)
	msg.Header.SetFlag(FLAG_COMPRESSED)

	// 验证压缩效果
	assert.Less(t, len(buf.Bytes()), len(jsonData), "压缩后应该更小")

	// 编码
	data, err := msg.Encode()
	require.NoError(t, err)

	// 解码
	decoded, err := DecodeMessage(data)
	require.NoError(t, err)

	// 使用GetJSONBody自动解压
	var decodedJSON map[string]interface{}
	err = decoded.GetJSONBody(&decodedJSON)
	require.NoError(t, err)
	assert.Equal(t, "success", decodedJSON["result"])
	assert.Len(t, decodedJSON["data"], 1000)
}

// ==================== Large Message Tests ====================

func TestMessageWithVeryLargeBody(t *testing.T) {
	msg := NewMessage(MSG_TYPE_TASK_LOG)

	// 创建2MB的数据
	largeData := make([]byte, 2*1024*1024)
	for i := range largeData {
		largeData[i] = byte(i % 256)
	}
	msg.SetBinaryBody(largeData)

	// 编码
	data, err := msg.Encode()
	require.NoError(t, err)

	// 解码
	decoded, err := DecodeMessage(data)
	require.NoError(t, err)
	assert.Equal(t, largeData, decoded.Body)
	assert.Equal(t, uint32(len(largeData)), decoded.Header.BodyLen)
}

func TestMessageWithVeryLargeBodyCompressed(t *testing.T) {
	msg := NewMessage(MSG_TYPE_TASK_LOG)

	// 创建5MB的可压缩数据
	largeData := make([]byte, 5*1024*1024)
	for i := range largeData {
		largeData[i] = byte(i%10 + 'A') // 有限重复模式,可压缩
	}

	// 手动压缩
	var buf bytes.Buffer
	gw := gzip.NewWriter(&buf)
	_, err := gw.Write(largeData)
	require.NoError(t, err)
	err = gw.Close()
	require.NoError(t, err)

	// 设置压缩后的数据
	compressedData := buf.Bytes()
	msg.SetBinaryBody(compressedData)
	msg.Header.SetFlag(FLAG_COMPRESSED)

	// 验证压缩效果
	compressionRatio := float64(len(compressedData)) / float64(len(largeData))
	t.Logf("压缩比: %.2f%% (原始: %d bytes, 压缩后: %d bytes)",
		compressionRatio*100, len(largeData), len(compressedData))
	assert.Less(t, compressionRatio, 0.5, "压缩比应小于50%")

	// 编码
	data, err := msg.Encode()
	require.NoError(t, err)

	// 解码
	decoded, err := DecodeMessage(data)
	require.NoError(t, err)

	// 手动解压验证
	gr, err := gzip.NewReader(bytes.NewReader(decoded.Body))
	require.NoError(t, err)
	decompressed, err := io.ReadAll(gr)
	require.NoError(t, err)
	gr.Close()

	assert.Equal(t, largeData, decompressed)
}

// ==================== Concurrent Tests ====================

func TestMessageConcurrentEncoding(t *testing.T) {
	const goroutines = 100
	const iterations = 100

	done := make(chan bool, goroutines)
	errors := make(chan error, goroutines*iterations)

	for g := 0; g < goroutines; g++ {
		go func(id int) {
			for i := 0; i < iterations; i++ {
				msg := NewMessage(MSG_TYPE_TASK_RUN)
				body := map[string]interface{}{
					"goroutine": id,
					"iteration": i,
				}
				if err := msg.SetJSONBody(body); err != nil {
					errors <- err
					continue
				}

				data, err := msg.Encode()
				if err != nil {
					errors <- err
					continue
				}

				// 验证编码结果
				if len(data) < HeaderSize {
					errors <- assert.AnError
				}
			}
			done <- true
		}(g)
	}

	// 等待所有goroutine完成
	for i := 0; i < goroutines; i++ {
		<-done
	}

	close(errors)
	errorCount := 0
	for err := range errors {
		t.Errorf("并发编码错误: %v", err)
		errorCount++
	}
	assert.Equal(t, 0, errorCount, "不应该有任何错误")
}

func TestMessageConcurrentDecoding(t *testing.T) {
	// 准备测试数据
	messages := make([][]byte, 100)
	for i := range messages {
		msg := NewMessage(MSG_TYPE_TASK_RESULT)
		body := map[string]interface{}{
			"id":     i,
			"result": "success",
		}
		_ = msg.SetJSONBody(body)
		data, _ := msg.Encode()
		messages[i] = data
	}

	const goroutines = 50
	done := make(chan bool, goroutines)
	errors := make(chan error, goroutines*len(messages))

	for g := 0; g < goroutines; g++ {
		go func() {
			for _, data := range messages {
				decoded, err := DecodeMessage(data)
				if err != nil {
					errors <- err
					continue
				}

				var body map[string]interface{}
				if err := decoded.GetJSONBody(&body); err != nil {
					errors <- err
					continue
				}

				if body["result"] != "success" {
					errors <- assert.AnError
				}
			}
			done <- true
		}()
	}

	// 等待所有goroutine完成
	for i := 0; i < goroutines; i++ {
		<-done
	}

	close(errors)
	errorCount := 0
	for err := range errors {
		t.Errorf("并发解码错误: %v", err)
		errorCount++
	}
	assert.Equal(t, 0, errorCount, "不应该有任何错误")
}

func TestMessageConcurrentMixed(t *testing.T) {
	const goroutines = 50
	done := make(chan bool, goroutines)
	errors := make(chan error, goroutines*10)

	for g := 0; g < goroutines; g++ {
		go func(id int) {
			// 编码
			msg := NewMessage(MSG_TYPE_TASK_LOG)
			body := map[string]interface{}{
				"goroutine": id,
				"log":       "test log message",
			}
			if err := msg.SetJSONBody(body); err != nil {
				errors <- err
			}

			data, err := msg.Encode()
			if err != nil {
				errors <- err
			}

			// 解码
			decoded, err := DecodeMessage(data)
			if err != nil {
				errors <- err
			}

			var decodedBody map[string]interface{}
			if err := decoded.GetJSONBody(&decodedBody); err != nil {
				errors <- err
			}

			if decodedBody["goroutine"].(float64) != float64(id) {
				errors <- assert.AnError
			}

			done <- true
		}(g)
	}

	// 等待所有goroutine完成
	for i := 0; i < goroutines; i++ {
		<-done
	}

	close(errors)
	errorCount := 0
	for err := range errors {
		t.Errorf("并发混合操作错误: %v", err)
		errorCount++
	}
	assert.Equal(t, 0, errorCount, "不应该有任何错误")
}

// ==================== Benchmarks ====================

func BenchmarkMessageHeaderEncode(b *testing.B) {
	header := NewMessageHeader(MSG_TYPE_TASK_RUN)
	header.SetFlag(FLAG_JSON_BODY)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = header.Encode()
	}
}

func BenchmarkMessageHeaderDecode(b *testing.B) {
	header := NewMessageHeader(MSG_TYPE_TASK_RUN)
	data := header.Encode()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = DecodeHeader(data)
	}
}

func BenchmarkMessageEncode(b *testing.B) {
	msg := NewMessage(MSG_TYPE_TASK_RUN)
	body := map[string]interface{}{
		"task_id": "test-task",
		"action":  "run",
	}
	_ = msg.SetJSONBody(body)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = msg.Encode()
	}
}

func BenchmarkMessageDecode(b *testing.B) {
	msg := NewMessage(MSG_TYPE_TASK_RUN)
	body := map[string]interface{}{
		"task_id": "test-task",
		"action":  "run",
	}
	_ = msg.SetJSONBody(body)
	data, _ := msg.Encode()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = DecodeMessage(data)
	}
}
