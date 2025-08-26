// 分布式存储节点 - 支持服务注册和健康检查
// Linus式设计：每个节点独立运行，通过注册中心协调
package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"
)

// DistributedNode 分布式存储节点
type DistributedNode struct {
	nodeID        string      // 节点唯一标识
	rpcPort       string      // RPC服务端口
	region        string      // 所属区域
	dataDir       string      // 数据存储目录
	registryAddr  string      // 注册中心地址
	server        *Server     // RPC服务器
	fileService   *FileService // 文件服务
	isRunning     bool        // 运行状态
}

// NewDistributedNode 创建分布式节点
func NewDistributedNode(nodeID, rpcPort, region, registryAddr string) *DistributedNode {
	dataDir := fmt.Sprintf("./data/node_%s", nodeID)
	
	return &DistributedNode{
		nodeID:       nodeID,
		rpcPort:      rpcPort,
		region:       region,
		dataDir:      dataDir,
		registryAddr: registryAddr,
	}
}

// Start 启动分布式节点
func (dn *DistributedNode) Start() error {
	// 创建数据目录
	if err := os.MkdirAll(dn.dataDir, 0755); err != nil {
		return fmt.Errorf("create data directory: %w", err)
	}
	
	// 创建RPC服务器
	dn.server = NewServer(dn.rpcPort)
	dn.fileService = NewFileService(dn.dataDir)
	
	// 注册文件服务
	if err := dn.server.RegisterService("FileService", dn.fileService); err != nil {
		return fmt.Errorf("register file service: %w", err)
	}
	
	// 注册基础服务
	dn.server.Register("ping", func(params interface{}) (interface{}, error) {
		return "pong", nil
	})
	
	dn.server.Register("node_info", func(params interface{}) (interface{}, error) {
		return map[string]interface{}{
			"node_id": dn.nodeID,
			"region":  dn.region,
			"data_dir": dn.dataDir,
			"uptime": "运行正常",
			"load": dn.getCurrentLoad(),
		}, nil
	})
	
	// 启动RPC服务器
	go func() {
		log.Printf("🚀 Node %s starting RPC server on %s", dn.nodeID, dn.rpcPort)
		if err := dn.server.Start(); err != nil {
			log.Printf("RPC server error: %v", err)
		}
	}()
	
	// 等待RPC服务器启动
	time.Sleep(1 * time.Second)
	
	// 注册到注册中心
	if err := dn.registerToRegistry(); err != nil {
		log.Printf("⚠️ Failed to register to registry: %v", err)
		// 不返回错误，节点可以独立运行
	}
	
	dn.isRunning = true
	
	// 启动心跳协程
	go dn.startHeartbeat()
	
	log.Printf("✅ Distributed node %s (%s) started successfully", dn.nodeID, dn.region)
	
	// 优雅关闭处理
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
	<-sigChan
	
	dn.Stop()
	return nil
}

// Stop 停止节点
func (dn *DistributedNode) Stop() {
	dn.isRunning = false
	if dn.server != nil {
		dn.server.Stop()
	}
	log.Printf("📴 Node %s stopped", dn.nodeID)
}

// registerToRegistry 向注册中心注册
func (dn *DistributedNode) registerToRegistry() error {
	nodeInfo := ServiceNode{
		ID:      dn.nodeID,
		Address: "localhost" + dn.rpcPort,
		Region:  dn.region,
		Load:    dn.getCurrentLoad(),
	}
	
	jsonData, err := json.Marshal(nodeInfo)
	if err != nil {
		return fmt.Errorf("marshal node info: %w", err)
	}
	
	resp, err := http.Post(
		fmt.Sprintf("http://%s/register", dn.registryAddr),
		"application/json",
		bytes.NewBuffer(jsonData),
	)
	if err != nil {
		return fmt.Errorf("register request: %w", err)
	}
	defer resp.Body.Close()
	
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("register failed with status: %d", resp.StatusCode)
	}
	
	log.Printf("📝 Node %s registered to registry successfully", dn.nodeID)
	return nil
}

// startHeartbeat 启动心跳
func (dn *DistributedNode) startHeartbeat() {
	ticker := time.NewTicker(15 * time.Second) // 每15秒发送心跳
	defer ticker.Stop()
	
	for dn.isRunning {
		select {
		case <-ticker.C:
			dn.sendHeartbeat()
		}
	}
}

// sendHeartbeat 发送心跳
func (dn *DistributedNode) sendHeartbeat() {
	heartbeat := map[string]interface{}{
		"node_id": dn.nodeID,
		"load":    dn.getCurrentLoad(),
	}
	
	jsonData, err := json.Marshal(heartbeat)
	if err != nil {
		log.Printf("⚠️ Marshal heartbeat failed: %v", err)
		return
	}
	
	resp, err := http.Post(
		fmt.Sprintf("http://%s/heartbeat", dn.registryAddr),
		"application/json",
		bytes.NewBuffer(jsonData),
	)
	if err != nil {
		// log.Printf("⚠️ Heartbeat failed: %v", err)
		return // 静默失败，避免日志刷屏
	}
	defer resp.Body.Close()
}

// getCurrentLoad 获取当前负载
func (dn *DistributedNode) getCurrentLoad() int {
	// 简单的负载计算：基于CPU使用率和文件数量
	
	// 获取文件数量
	fileCount := dn.getFileCount()
	
	// 简单的负载算法
	load := 10 + (fileCount * 5) // 基础负载10 + 每个文件增加5
	if load > 100 {
		load = 100
	}
	
	return load
}

// getFileCount 获取存储的文件数量
func (dn *DistributedNode) getFileCount() int {
	count := 0
	filepath.Walk(dn.dataDir, func(path string, info os.FileInfo, err error) error {
		if err == nil && !info.IsDir() {
			count++
		}
		return nil
	})
	return count
}

// 节点启动函数
func startDistributedNode(nodeID, port, region string) {
	registryAddr := "localhost:9000" // 注册中心地址
	
	node := NewDistributedNode(nodeID, ":"+port, region, registryAddr)
	
	log.Printf("🌟 Starting distributed storage node...")
	log.Printf("   Node ID: %s", nodeID)
	log.Printf("   RPC Port: %s", port)  
	log.Printf("   Region: %s", region)
	log.Printf("   Data Directory: %s", node.dataDir)
	log.Printf("   Registry: %s", registryAddr)
	
	if err := node.Start(); err != nil {
		log.Fatalf("Failed to start node: %v", err)
	}
}

// 主函数 - 根据命令行参数启动不同的节点
func main() {
	if len(os.Args) < 4 {
		fmt.Println("使用方法: go run *.go distributed_node <node_id> <port> <region>")
		fmt.Println("示例:")
		fmt.Println("  go run *.go distributed_node node1 8091 beijing")
		fmt.Println("  go run *.go distributed_node node2 8092 shanghai") 
		fmt.Println("  go run *.go distributed_node node3 8093 guangzhou")
		return
	}
	
	if os.Args[1] != "distributed_node" {
		fmt.Printf("未知命令: %s\n", os.Args[1])
		return
	}
	
	nodeID := os.Args[2]
	port := os.Args[3]
	region := os.Args[4]
	
	startDistributedNode(nodeID, port, region)
}