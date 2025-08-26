# Simple RPC 快速启动指南

> 5分钟快速体验完整的分布式文件系统

## 🚀 一键启动

### Windows 用户
```bash
# 进入项目目录
cd simple_rpc

# 运行一键部署脚本
./deploy_cluster.bat
```

### Linux/macOS 用户
```bash
# 1. 启动注册中心
go run registry.go start_registry.go &

# 2. 启动存储节点（等待3秒）
sleep 3
go run protocol.go server.go client.go fileservice.go registry.go distributed_node.go distributed_node node1 8091 beijing &
go run protocol.go server.go client.go fileservice.go registry.go distributed_node.go distributed_node node2 8092 shanghai &
go run protocol.go server.go client.go fileservice.go registry.go distributed_node.go distributed_node node3 8093 guangzhou &

# 3. 启动负载均衡器（等待2秒）
sleep 2
go run protocol.go server.go client.go fileservice.go registry.go load_balancer.go start_balancer.go &

# 4. 启动Web网关
go run protocol.go server.go client.go fileservice.go web_gateway.go start_web.go &
```

## ✅ 验证服务

启动完成后，访问以下地址：

- **📊 负载均衡器管理**: http://localhost:8084
- **📁 文件管理界面**: http://localhost:8082  
- **🔍 服务注册中心**: http://localhost:9000/nodes

## 🎯 快速测试

### 1. 上传文件
```bash
# 创建测试文件
echo "Hello Simple RPC!" > test.txt

# 通过Web界面上传
curl -X POST -F "file=@test.txt" http://localhost:8082/api/upload
```

### 2. 查看文件
```bash
curl http://localhost:8082/api/files
```

### 3. 下载文件  
```bash
curl -o downloaded.txt http://localhost:8082/api/download/test.txt
cat downloaded.txt
```

## 🔧 故障排查

### 常见问题

**端口占用**：
```bash
netstat -an | findstr "8091 8092 8093 8082 8084 9000"
```

**服务状态检查**：
```bash
curl http://localhost:9000/health
curl http://localhost:8084/api/stats
```

### 重启服务

如遇到连接问题，按以下顺序重启：

1. 停止所有服务（Ctrl+C）
2. 等待5秒
3. 重新运行启动命令

## 📋 端口分配

| 服务 | 端口 | 用途 |
|------|------|------|
| 注册中心 | 9000 | 服务发现 |
| 存储节点1 | 8091 | 北京节点 |
| 存储节点2 | 8092 | 上海节点 |
| 存储节点3 | 8093 | 广州节点 |
| 负载均衡器 | 8084 | 流量调度 |
| Web网关 | 8082 | 用户界面 |

## ⭐ 核心功能

- ✅ 分布式文件存储
- ✅ 智能负载均衡
- ✅ 自动服务发现
- ✅ 实时监控面板
- ✅ 现代化Web界面
- ✅ RESTful API
- ✅ 健康检查机制

## 📖 下一步

- 查看 [PROJECT_DOCUMENTATION.md](PROJECT_DOCUMENTATION.md) 了解详细架构
- 访问管理界面探索更多功能
- 尝试API调用进行集成开发