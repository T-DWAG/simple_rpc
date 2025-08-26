# Simple RPC - Linus式设计哲学的Go RPC框架

> "Bad programmers worry about the code. Good programmers worry about data structures." - Linus Torvalds

这是一个遵循Linus Torvalds设计哲学的简单RPC框架：
- **统一数据结构** - 消除特殊情况
- **简单胜过复杂** - 专注核心功能  
- **实用主义** - 解决实际问题

## 🎯 项目特点

### 设计哲学
1. **"好品味"原则** - 统一的消息格式，没有if/else特殊情况
2. **零破坏性** - 向后兼容的协议设计
3. **数据结构优先** - 简单清晰的核心数据结构
4. **Go原生优势** - 充分利用goroutine和channel

### 核心优势
- 📦 **单文件部署** - 所有代码在一个包内，方便理解和修改
- 🚀 **高性能** - 基于TCP长连接，支持并发
- 🎨 **简洁API** - 学习成本低，易于扩展
- 💼 **生产就绪** - 包含完整的文件服务示例

## 🚀 快速开始

### 1. 启动服务器
```bash
# 启动文件服务器
go run *.go server

# 输出: RPC server listening on :8080
```

### 2. 客户端操作
```bash
# 创建测试文件
echo "Hello RPC!" > test.txt

# 上传文件
go run *.go client upload test.txt

# 列出服务器文件
go run *.go client list

# 下载文件
go run *.go client download test.txt

# 删除文件
go run *.go client delete test.txt

# 测试连接
go run *.go client ping
```

## 📚 架构设计

### 核心组件

#### 1. 统一消息格式 (`protocol.go`)
```go
type Message struct {
    ID     string      `json:"id"`     // 消息唯一标识
    Method string      `json:"method"` // 方法名（响应时为空）
    Params interface{} `json:"params"` // 参数（响应时为nil）
    Result interface{} `json:"result"` // 结果（请求时为nil）
    Error  string      `json:"error"`  // 错误信息
}
```

**设计亮点**：
- 请求和响应使用同一个结构体
- 通过`Method`字段区分请求/响应
- 消除了复杂的类型判断逻辑

#### 2. 服务器核心 (`server.go`)
```go
type Server struct {
    handlers map[string]Handler // 方法注册表
    mu       sync.RWMutex       // 并发保护
    addr     string             // 监听地址
    listener net.Listener       // 网络监听器
}
```

**核心流程**：
1. 监听连接 → 2. 读取消息 → 3. 查找处理器 → 4. 执行方法 → 5. 返回结果

#### 3. 客户端核心 (`client.go`)
```go
type Client struct {
    conn   net.Conn   // TCP连接
    mu     sync.Mutex // 写操作保护  
    nextID uint64     // 原子递增ID
    addr   string     // 服务器地址
}
```

**特性**：
- 同步调用模式（简单可靠）
- 自动请求ID生成
- 内置超时控制

## 🛠️ 使用指南

### 创建自定义服务

#### 1. 定义服务结构体
```go
type MathService struct{}

func (m *MathService) Add(params interface{}) (interface{}, error) {
    // 解析参数
    data := params.(map[string]interface{})
    a := data["a"].(float64)
    b := data["b"].(float64)
    
    return a + b, nil
}

func (m *MathService) Multiply(params interface{}) (interface{}, error) {
    data := params.(map[string]interface{})
    a := data["a"].(float64) 
    b := data["b"].(float64)
    
    return a * b, nil
}
```

#### 2. 注册服务
```go
server := NewServer(":8080")
mathService := &MathService{}

// 自动注册所有方法
server.RegisterService("Math", mathService)

// 或手动注册特定方法
server.Register("math.add", mathService.Add)
```

#### 3. 客户端调用
```go
client := NewClient("localhost:8080")
client.Connect()

// 调用方法
params := map[string]interface{}{"a": 10.0, "b": 5.0}
result, err := client.Call("Math.Add", params)
if err != nil {
    log.Fatal(err)
}

fmt.Println("Result:", result) // Output: Result: 15
```

### 错误处理模式

#### 服务端错误处理
```go
func (s *Service) ValidateUser(params interface{}) (interface{}, error) {
    data := params.(map[string]interface{})
    username, ok := data["username"].(string)
    if !ok || username == "" {
        return nil, fmt.Errorf("invalid username")
    }
    
    // 业务逻辑...
    return "valid", nil
}
```

#### 客户端错误检查
```go
result, err := client.Call("Service.ValidateUser", params)
if err != nil {
    // 处理网络错误或远程错误
    if strings.Contains(err.Error(), "remote error") {
        fmt.Println("Business logic error:", err)
    } else {
        fmt.Println("Network error:", err)
    }
    return
}
```

## 🔧 扩展指南

### 1. 添加中间件支持
```go
type Middleware func(Handler) Handler

type Server struct {
    // ... 现有字段
    middlewares []Middleware
}

func (s *Server) Use(middleware Middleware) {
    s.middlewares = append(s.middlewares, middleware)
}

// 认证中间件示例
func AuthMiddleware(next Handler) Handler {
    return func(params interface{}) (interface{}, error) {
        // 验证token
        if !isValidToken(params) {
            return nil, fmt.Errorf("authentication failed")
        }
        return next(params)
    }
}
```

### 2. 添加连接池支持
```go
type ClientPool struct {
    clients chan *Client
    addr    string
    size    int
}

func NewClientPool(addr string, size int) *ClientPool {
    pool := &ClientPool{
        clients: make(chan *Client, size),
        addr:    addr,
        size:    size,
    }
    
    // 预创建连接
    for i := 0; i < size; i++ {
        client := NewClient(addr)
        client.Connect()
        pool.clients <- client
    }
    
    return pool
}

func (p *ClientPool) Call(method string, params interface{}) (interface{}, error) {
    client := <-p.clients
    defer func() { p.clients <- client }()
    
    return client.Call(method, params)
}
```

### 3. 添加服务发现
```go
type ServiceRegistry struct {
    services map[string][]string // serviceName -> [address1, address2]
    mu       sync.RWMutex
}

func (r *ServiceRegistry) Register(serviceName, address string) {
    r.mu.Lock()
    defer r.mu.Unlock()
    r.services[serviceName] = append(r.services[serviceName], address)
}

func (r *ServiceRegistry) Discover(serviceName string) string {
    r.mu.RLock()
    defer r.mu.RUnlock()
    
    addresses := r.services[serviceName]
    if len(addresses) == 0 {
        return ""
    }
    
    // 简单轮询
    return addresses[rand.Intn(len(addresses))]
}
```

### 4. 协议版本兼容
```go
type Message struct {
    Version string      `json:"version,omitempty"` // 协议版本
    ID      string      `json:"id"`
    Method  string      `json:"method"`
    Params  interface{} `json:"params"`
    Result  interface{} `json:"result"`
    Error   string      `json:"error,omitempty"`
}

// 在handleRequest中检查版本兼容性
func (s *Server) handleRequest(req *Message) *Message {
    if req.Version != "" && !s.isVersionSupported(req.Version) {
        return req.CreateResponse(nil, fmt.Errorf("unsupported version: %s", req.Version))
    }
    // 继续处理...
}
```

## 🧪 测试建议

### 单元测试示例
```go
func TestMessageSerialization(t *testing.T) {
    msg := &Message{
        ID:     "123",
        Method: "test",
        Params: map[string]string{"key": "value"},
    }
    
    data, err := msg.ToBytes()
    assert.NoError(t, err)
    
    // 测试往返序列化
    decoded, err := ReadMessageFromBytes(data)
    assert.NoError(t, err)
    assert.Equal(t, msg.ID, decoded.ID)
    assert.Equal(t, msg.Method, decoded.Method)
}
```

### 集成测试
```go
func TestFileServiceIntegration(t *testing.T) {
    // 启动测试服务器
    server := NewServer(":0") // 随机端口
    fileService := NewFileService(t.TempDir())
    server.RegisterService("FileService", fileService)
    
    go server.Start()
    defer server.Stop()
    
    // 测试客户端调用
    client := NewClient(server.Addr().String())
    client.Connect()
    defer client.Close()
    
    // 测试上传
    req := UploadRequest{
        Filename: "test.txt",
        Content:  base64.StdEncoding.EncodeToString([]byte("test content")),
    }
    
    result, err := client.Call("FileService.Upload", req)
    assert.NoError(t, err)
    assert.Contains(t, result.(string), "uploaded successfully")
}
```

## 📈 性能调优

### 1. 连接复用
- 客户端使用长连接，避免频繁建连
- 服务端设置合理的连接超时时间

### 2. 消息大小限制
```go
const MaxMessageSize = 64 * 1024 * 1024 // 64MB

func ReadMessage(conn net.Conn) (*Message, error) {
    var length uint32
    if err := binary.Read(conn, binary.BigEndian, &length); err != nil {
        return nil, err
    }
    
    if length > MaxMessageSize {
        return nil, fmt.Errorf("message too large: %d bytes", length)
    }
    // ... 继续处理
}
```

### 3. 并发控制
```go
type Server struct {
    // ... 现有字段
    maxConcurrent int
    semaphore     chan struct{}
}

func (s *Server) handleConnection(conn net.Conn) {
    s.semaphore <- struct{}{} // 获取信号量
    defer func() { <-s.semaphore }() // 释放信号量
    
    // ... 处理连接
}
```

## 🔍 故障排查

### 常见问题

1. **连接超时**
   - 检查网络连通性
   - 调整客户端超时设置
   - 验证服务器监听地址

2. **方法未找到**
   - 确认方法名大小写
   - 检查服务注册是否成功
   - 验证方法签名符合规范

3. **序列化错误**
   - 确保参数可JSON序列化
   - 检查结构体字段标签
   - 避免循环引用

### 调试模式
```go
// 添加调试日志
func (s *Server) handleRequest(req *Message) *Message {
    log.Printf("[DEBUG] Handling request: %s", req.Method)
    
    start := time.Now()
    defer func() {
        log.Printf("[DEBUG] Request %s took %v", req.Method, time.Since(start))
    }()
    
    // ... 处理逻辑
}
```

## 🎓 学习价值

这个项目展现了以下软件工程原则：

1. **KISS原则** - 保持简单愚蠢
2. **单一职责** - 每个组件职责清晰  
3. **开闭原则** - 对扩展开放，对修改关闭
4. **依赖倒置** - 面向接口编程
5. **组合优于继承** - 使用结构体组合

## 📝 总结

这个Simple RPC框架体现了Linus Torvalds的核心设计思想：
- 通过统一的数据结构消除特殊情况
- 优先考虑数据流和结构设计
- 保持代码简单但不简陋
- 专注解决实际问题

**适用场景**：
- 微服务内部通信
- 分布式系统组件交互  
- 学习RPC原理和Go并发编程
- 快速原型开发

**不适用场景**：
- 需要复杂认证授权的场景
- 超大规模高并发（建议使用gRPC）
- 需要复杂路由和负载均衡

记住Linus的话："Talk is cheap. Show me the code." 这个项目就是最好的证明。