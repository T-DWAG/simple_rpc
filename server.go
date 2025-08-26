// RPC Server - Linus式实现
// 设计原则：简单直接，使用Go的goroutine天然优势
package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net"
	"reflect"
	"sync"
	"time"
)

// Handler 方法处理函数签名
// 统一签名：(params interface{}) (result interface{}, error)
type Handler func(params interface{}) (interface{}, error)

// Server RPC服务器
// 核心数据结构：方法注册表 + 连接管理
type Server struct {
	handlers map[string]Handler // 方法注册表
	mu       sync.RWMutex       // 保护handlers的并发访问
	addr     string             // 监听地址
	listener net.Listener       // 网络监听器
}

// NewServer 创建新的RPC服务器
func NewServer(addr string) *Server {
	return &Server{
		handlers: make(map[string]Handler),
		addr:     addr,
	}
}

// Register 注册方法处理器
// 遵循"no special cases"原则：所有方法都有相同的签名
func (s *Server) Register(method string, handler Handler) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.handlers[method] = handler
}

// RegisterService 自动注册服务对象的所有导出方法
// Go的反射 - 但只在注册时使用，运行时零开销
func (s *Server) RegisterService(serviceName string, service interface{}) error {
	serviceValue := reflect.ValueOf(service)
	serviceType := serviceValue.Type()

	// 只处理指针类型
	if serviceType.Kind() != reflect.Ptr {
		return fmt.Errorf("service must be a pointer")
	}

	// 遍历所有导出方法
	for i := 0; i < serviceType.NumMethod(); i++ {
		method := serviceType.Method(i)
		methodName := fmt.Sprintf("%s.%s", serviceName, method.Name)
		
		// 创建方法包装器
		s.Register(methodName, s.createMethodWrapper(serviceValue, method))
	}

	return nil
}

// createMethodWrapper 创建方法包装器
// 处理Go方法到统一Handler签名的转换
func (s *Server) createMethodWrapper(serviceValue reflect.Value, method reflect.Method) Handler {
	return func(params interface{}) (interface{}, error) {
		// 构建方法调用参数
		args := []reflect.Value{serviceValue} // 第一个参数是接收者

		// 如果方法需要参数，需要进行类型转换
		if method.Type.NumIn() > 1 {
			paramType := method.Type.In(1)
			
			// 将interface{}转换为正确的类型
			if params != nil {
				// 通过JSON进行类型转换（简单但有效）
				paramBytes, _ := json.Marshal(params)
				paramValue := reflect.New(paramType).Interface()
				json.Unmarshal(paramBytes, paramValue)
				args = append(args, reflect.ValueOf(paramValue).Elem())
			} else {
				// 如果参数为nil，创建零值
				args = append(args, reflect.Zero(paramType))
			}
		}

		// 调用方法
		results := method.Func.Call(args)

		// 处理返回值 (result, error)
		if len(results) == 1 {
			// 只有一个返回值，假设是error
			if err, ok := results[0].Interface().(error); ok && err != nil {
				return nil, err
			}
			return results[0].Interface(), nil
		}

		if len(results) == 2 {
			result := results[0].Interface()
			if results[1].IsNil() {
				return result, nil
			}
			if err, ok := results[1].Interface().(error); ok {
				return result, err
			}
		}

		return nil, fmt.Errorf("invalid method signature")
	}
}

// Start 启动服务器
// "Keep it simple" - 标准的TCP服务器模式
func (s *Server) Start() error {
	listener, err := net.Listen("tcp", s.addr)
	if err != nil {
		return fmt.Errorf("listen on %s: %w", s.addr, err)
	}

	s.listener = listener
	log.Printf("RPC server listening on %s", s.addr)

	for {
		conn, err := listener.Accept()
		if err != nil {
			log.Printf("accept connection: %v", err)
			continue
		}

		// 每个连接一个goroutine - Go的天然优势
		go s.handleConnection(conn)
	}
}

// Stop 停止服务器
func (s *Server) Stop() error {
	if s.listener != nil {
		return s.listener.Close()
	}
	return nil
}

// handleConnection 处理客户端连接
// 简单的请求-响应循环，没有复杂的状态管理
func (s *Server) handleConnection(conn net.Conn) {
	defer conn.Close()
	
	// 设置超时
	conn.SetDeadline(time.Now().Add(5 * time.Minute))

	for {
		// 读取请求
		msg, err := ReadMessage(conn)
		if err != nil {
			log.Printf("read message: %v", err)
			break
		}

		// 重置超时
		conn.SetDeadline(time.Now().Add(5 * time.Minute))

		// 处理请求
		response := s.handleRequest(msg)

		// 发送响应
		if err := SendMessage(conn, response); err != nil {
			log.Printf("send response: %v", err)
			break
		}
	}
}

// handleRequest 处理单个请求
// 核心逻辑：方法查找 -> 调用 -> 返回结果
func (s *Server) handleRequest(req *Message) *Message {
	if !req.IsRequest() {
		return req.CreateResponse(nil, fmt.Errorf("not a request"))
	}

	// 查找处理器
	s.mu.RLock()
	handler, exists := s.handlers[req.Method]
	s.mu.RUnlock()

	if !exists {
		return req.CreateResponse(nil, fmt.Errorf("method not found: %s", req.Method))
	}

	// 调用处理器
	result, err := handler(req.Params)
	return req.CreateResponse(result, err)
}