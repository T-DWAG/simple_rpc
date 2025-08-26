@echo off
echo ========================================
echo  🚀 Simple RPC 分布式集群部署脚本
echo ========================================
echo.

echo 📋 部署计划:
echo   • 服务注册中心 (端口 9000)
echo   • 存储节点1 - 北京 (端口 8091) 
echo   • 存储节点2 - 上海 (端口 8092)
echo   • 存储节点3 - 广州 (端口 8093)  
echo   • 负载均衡器 (端口 8080)
echo.

echo 🔍 启动服务注册中心...
start "Registry" cmd /k "cd /d %~dp0 && go run registry.go start_registry.go"
timeout /t 3 /nobreak >nul

echo 🏢 启动存储节点 - 北京...
start "Node-Beijing" cmd /k "cd /d %~dp0 && go run protocol.go server.go client.go fileservice.go distributed_node.go distributed_node node1 8091 beijing"
timeout /t 2 /nobreak >nul

echo 🏢 启动存储节点 - 上海...  
start "Node-Shanghai" cmd /k "cd /d %~dp0 && go run protocol.go server.go client.go fileservice.go distributed_node.go distributed_node node2 8092 shanghai"
timeout /t 2 /nobreak >nul

echo 🏢 启动存储节点 - 广州...
start "Node-Guangzhou" cmd /k "cd /d %~dp0 && go run protocol.go server.go client.go fileservice.go distributed_node.go distributed_node node3 8093 guangzhou" 
timeout /t 2 /nobreak >nul

echo ⚖️ 启动负载均衡器...
start "LoadBalancer" cmd /k "cd /d %~dp0 && go run protocol.go server.go client.go fileservice.go registry.go load_balancer.go start_balancer.go"
timeout /t 3 /nobreak >nul

echo.
echo ✅ 分布式集群启动完成!
echo.
echo 🌐 访问地址:
echo   • 负载均衡器: http://localhost:8080
echo   • 服务注册中心: http://localhost:9000/nodes  
echo   • 北京节点: localhost:8091
echo   • 上海节点: localhost:8092
echo   • 广州节点: localhost:8093
echo.
echo 💡 测试命令:
echo   curl http://localhost:9000/nodes
echo   curl http://localhost:8080/api/nodes
echo   curl http://localhost:8080/api/stats
echo.
pause