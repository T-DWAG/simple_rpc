// Simple RPC Protocol - Linus式设计哲学
// 核心原则：统一的数据结构，零特殊情况，Go原生特性
package main

import (
	"bytes"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"io"
	"net"
)

// Message 统一的RPC消息格式 - 请求和响应都用这个结构
// 消除特殊情况：所有消息都有相同的字段结构
type Message struct {
	ID     string      `json:"id"`           // 消息唯一标识
	Method string      `json:"method"`       // 方法名（响应时为空）
	Params interface{} `json:"params"`       // 参数（响应时为nil）
	Result interface{} `json:"result"`       // 结果（请求时为nil）
	Error  string      `json:"error,omitempty"` // 错误信息
}

// IsRequest 判断是否为请求消息
func (m *Message) IsRequest() bool {
	return m.Method != ""
}

// CreateResponse 基于请求创建响应 - 保持ID一致
func (m *Message) CreateResponse(result interface{}, err error) *Message {
	resp := &Message{
		ID:     m.ID,
		Method: "", // 响应的Method为空
		Result: result,
	}
	if err != nil {
		resp.Error = err.Error()
	}
	return resp
}

// ToBytes 序列化为字节流 - 长度前缀 + JSON数据
// 协议格式: [4字节长度][JSON数据]
func (m *Message) ToBytes() ([]byte, error) {
	jsonData, err := json.Marshal(m)
	if err != nil {
		return nil, fmt.Errorf("marshal message: %w", err)
	}

	buf := new(bytes.Buffer)
	// 写入长度（大端序）
	if err := binary.Write(buf, binary.BigEndian, uint32(len(jsonData))); err != nil {
		return nil, fmt.Errorf("write length: %w", err)
	}
	// 写入JSON数据
	buf.Write(jsonData)
	
	return buf.Bytes(), nil
}

// ReadMessage 从连接读取完整消息
// 这里体现了Go的简洁性 - 没有复杂的缓冲区管理
func ReadMessage(conn net.Conn) (*Message, error) {
	// 读取长度
	var length uint32
	if err := binary.Read(conn, binary.BigEndian, &length); err != nil {
		return nil, fmt.Errorf("read length: %w", err)
	}

	// 读取消息体
	jsonData := make([]byte, length)
	if _, err := io.ReadFull(conn, jsonData); err != nil {
		return nil, fmt.Errorf("read message body: %w", err)
	}

	// 反序列化
	var msg Message
	if err := json.Unmarshal(jsonData, &msg); err != nil {
		return nil, fmt.Errorf("unmarshal message: %w", err)
	}

	return &msg, nil
}

// SendMessage 向连接发送消息
func SendMessage(conn net.Conn, msg *Message) error {
	data, err := msg.ToBytes()
	if err != nil {
		return fmt.Errorf("serialize message: %w", err)
	}

	if _, err := conn.Write(data); err != nil {
		return fmt.Errorf("write message: %w", err)
	}

	return nil
}