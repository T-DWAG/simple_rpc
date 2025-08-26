// RPC Client - Linus式实现
// 设计原则：专注核心功能，避免过度抽象
package main

import (
	"fmt"
	"net"
	"sync"
	"sync/atomic"
	"time"
)

// Client RPC客户端
// 核心：一个连接 + 请求ID生成 + 同步调用
type Client struct {
	conn   net.Conn
	mu     sync.Mutex  // 保护连接的并发写入
	nextID uint64      // 原子递增的请求ID
	addr   string      // 服务器地址
}

// NewClient 创建新的RPC客户端
func NewClient(addr string) *Client {
	return &Client{
		addr: addr,
	}
}

// Connect 连接到服务器
func (c *Client) Connect() error {
	conn, err := net.DialTimeout("tcp", c.addr, 5*time.Second)
	if err != nil {
		return fmt.Errorf("connect to %s: %w", c.addr, err)
	}
	
	c.conn = conn
	return nil
}

// Close 关闭连接
func (c *Client) Close() error {
	if c.conn != nil {
		return c.conn.Close()
	}
	return nil
}

// Call 同步调用远程方法
// 签名简单：方法名 + 参数 -> 结果 + 错误
func (c *Client) Call(method string, params interface{}) (interface{}, error) {
	if c.conn == nil {
		return nil, fmt.Errorf("not connected")
	}

	// 生成唯一请求ID
	id := atomic.AddUint64(&c.nextID, 1)
	
	// 创建请求
	req := &Message{
		ID:     fmt.Sprintf("%d", id),
		Method: method,
		Params: params,
	}

	// 发送请求（需要加锁，防止并发写入）
	c.mu.Lock()
	err := SendMessage(c.conn, req)
	c.mu.Unlock()
	
	if err != nil {
		return nil, fmt.Errorf("send request: %w", err)
	}

	// 设置读取超时
	c.conn.SetReadDeadline(time.Now().Add(30 * time.Second))
	defer c.conn.SetReadDeadline(time.Time{}) // 清除超时

	// 接收响应
	resp, err := ReadMessage(c.conn)
	if err != nil {
		return nil, fmt.Errorf("read response: %w", err)
	}

	// 验证响应ID
	if resp.ID != req.ID {
		return nil, fmt.Errorf("response ID mismatch: got %s, want %s", resp.ID, req.ID)
	}

	// 检查错误
	if resp.Error != "" {
		return nil, fmt.Errorf("remote error: %s", resp.Error)
	}

	return resp.Result, nil
}

// CallWithTimeout 带超时的调用
func (c *Client) CallWithTimeout(method string, params interface{}, timeout time.Duration) (interface{}, error) {
	if c.conn == nil {
		return nil, fmt.Errorf("not connected")
	}

	// 使用channel实现超时控制
	type result struct {
		data interface{}
		err  error
	}

	done := make(chan result, 1)

	go func() {
		data, err := c.Call(method, params)
		done <- result{data, err}
	}()

	select {
	case res := <-done:
		return res.data, res.err
	case <-time.After(timeout):
		return nil, fmt.Errorf("call timeout after %v", timeout)
	}
}

// Ping 测试连接是否正常
func (c *Client) Ping() error {
	_, err := c.CallWithTimeout("ping", nil, 5*time.Second)
	return err
}