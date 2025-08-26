// 服务注册中心 - 分布式系统的核心组件
// Linus式设计：简单但完整的服务发现机制
package main

import (
	"fmt"
	"log"
	"net/http"
	"sync"
	"time"
	"encoding/json"
)

// ServiceNode 服务节点信息
type ServiceNode struct {
	ID       string    `json:"id"`       // 节点唯一标识
	Address  string    `json:"address"`  // 节点地址 (host:port)
	Health   string    `json:"health"`   // 健康状态: healthy, unhealthy
	LastPing time.Time `json:"last_ping"` // 最后心跳时间
	Load     int       `json:"load"`     // 当前负载 (0-100)
	Region   string    `json:"region"`   // 数据中心区域
}

// ServiceRegistry 服务注册中心
type ServiceRegistry struct {
	nodes     map[string]*ServiceNode // nodeID -> ServiceNode
	mu        sync.RWMutex           // 读写锁保护
	httpPort  string                 // HTTP服务端口
}

// NewServiceRegistry 创建服务注册中心
func NewServiceRegistry(httpPort string) *ServiceRegistry {
	registry := &ServiceRegistry{
		nodes:    make(map[string]*ServiceNode),
		httpPort: httpPort,
	}
	
	// 启动健康检查协程
	go registry.healthChecker()
	
	return registry
}

// Start 启动注册中心HTTP服务
func (r *ServiceRegistry) Start() error {
	// 注册HTTP路由
	http.HandleFunc("/register", r.handleRegister)     // 节点注册
	http.HandleFunc("/discover", r.handleDiscover)     // 服务发现
	http.HandleFunc("/heartbeat", r.handleHeartbeat)   // 心跳检测
	http.HandleFunc("/nodes", r.handleNodes)           // 节点列表
	http.HandleFunc("/health", r.handleHealth)         // 健康检查
	
	log.Printf("🔍 Service Registry starting on http://localhost%s", r.httpPort)
	log.Printf("📋 Available endpoints:")
	log.Printf("   POST /register   - Register new service node")
	log.Printf("   GET  /discover   - Discover available nodes")
	log.Printf("   POST /heartbeat  - Send heartbeat")
	log.Printf("   GET  /nodes      - List all nodes")
	log.Printf("   GET  /health     - Registry health check")
	
	return http.ListenAndServe(r.httpPort, nil)
}

// handleRegister 处理节点注册
func (r *ServiceRegistry) handleRegister(w http.ResponseWriter, req *http.Request) {
	r.setJSONHeaders(w)
	
	if req.Method != "POST" {
		r.writeError(w, http.StatusMethodNotAllowed, "只支持POST方法")
		return
	}
	
	var node ServiceNode
	if err := json.NewDecoder(req.Body).Decode(&node); err != nil {
		r.writeError(w, http.StatusBadRequest, "解析注册信息失败: "+err.Error())
		return
	}
	
	// 设置节点状态
	node.Health = "healthy"
	node.LastPing = time.Now()
	if node.Load == 0 {
		node.Load = 10 // 默认负载
	}
	if node.Region == "" {
		node.Region = "default"
	}
	
	// 注册节点
	r.mu.Lock()
	r.nodes[node.ID] = &node
	r.mu.Unlock()
	
	log.Printf("✅ Node registered: %s (%s) in region %s", node.ID, node.Address, node.Region)
	
	r.writeJSON(w, map[string]interface{}{
		"message": fmt.Sprintf("Node %s registered successfully", node.ID),
		"status":  "ok",
		"node":    node,
	})
}

// handleDiscover 处理服务发现请求
func (r *ServiceRegistry) handleDiscover(w http.ResponseWriter, req *http.Request) {
	r.setJSONHeaders(w)
	
	region := req.URL.Query().Get("region")
	
	r.mu.RLock()
	var availableNodes []*ServiceNode
	for _, node := range r.nodes {
		// 只返回健康的节点
		if node.Health == "healthy" {
			// 如果指定了region，只返回对应region的节点
			if region == "" || node.Region == region {
				availableNodes = append(availableNodes, node)
			}
		}
	}
	r.mu.RUnlock()
	
	// 按负载排序（简单实现）
	r.sortByLoad(availableNodes)
	
	r.writeJSON(w, map[string]interface{}{
		"nodes":  availableNodes,
		"count":  len(availableNodes),
		"status": "ok",
	})
}

// handleHeartbeat 处理心跳请求
func (r *ServiceRegistry) handleHeartbeat(w http.ResponseWriter, req *http.Request) {
	r.setJSONHeaders(w)
	
	if req.Method != "POST" {
		r.writeError(w, http.StatusMethodNotAllowed, "只支持POST方法")
		return
	}
	
	var heartbeat struct {
		NodeID string `json:"node_id"`
		Load   int    `json:"load"`
	}
	
	if err := json.NewDecoder(req.Body).Decode(&heartbeat); err != nil {
		r.writeError(w, http.StatusBadRequest, "解析心跳数据失败: "+err.Error())
		return
	}
	
	r.mu.Lock()
	if node, exists := r.nodes[heartbeat.NodeID]; exists {
		node.LastPing = time.Now()
		node.Load = heartbeat.Load
		node.Health = "healthy" // 收到心跳说明节点健康
	}
	r.mu.Unlock()
	
	r.writeJSON(w, map[string]string{
		"status": "ok",
		"message": "Heartbeat received",
	})
}

// handleNodes 返回所有节点信息
func (r *ServiceRegistry) handleNodes(w http.ResponseWriter, req *http.Request) {
	r.setJSONHeaders(w)
	
	r.mu.RLock()
	allNodes := make([]*ServiceNode, 0, len(r.nodes))
	healthyCount := 0
	unhealthyCount := 0
	
	for _, node := range r.nodes {
		allNodes = append(allNodes, node)
		if node.Health == "healthy" {
			healthyCount++
		} else {
			unhealthyCount++
		}
	}
	r.mu.RUnlock()
	
	r.writeJSON(w, map[string]interface{}{
		"nodes":           allNodes,
		"total_count":     len(allNodes),
		"healthy_count":   healthyCount,
		"unhealthy_count": unhealthyCount,
		"status":          "ok",
	})
}

// handleHealth 注册中心健康检查
func (r *ServiceRegistry) handleHealth(w http.ResponseWriter, req *http.Request) {
	r.setJSONHeaders(w)
	
	r.mu.RLock()
	nodeCount := len(r.nodes)
	r.mu.RUnlock()
	
	r.writeJSON(w, map[string]interface{}{
		"status":    "healthy",
		"timestamp": time.Now(),
		"uptime":    "运行正常",
		"nodes":     nodeCount,
	})
}

// healthChecker 健康检查协程
func (r *ServiceRegistry) healthChecker() {
	ticker := time.NewTicker(30 * time.Second) // 每30秒检查一次
	defer ticker.Stop()
	
	for range ticker.C {
		r.checkNodeHealth()
	}
}

// checkNodeHealth 检查节点健康状态
func (r *ServiceRegistry) checkNodeHealth() {
	now := time.Now()
	timeout := 60 * time.Second // 60秒无心跳视为不健康
	
	r.mu.Lock()
	for nodeID, node := range r.nodes {
		if now.Sub(node.LastPing) > timeout {
			if node.Health == "healthy" {
				log.Printf("⚠️ Node %s (%s) marked as unhealthy - no heartbeat for %v", 
					nodeID, node.Address, now.Sub(node.LastPing))
				node.Health = "unhealthy"
			}
		}
	}
	r.mu.Unlock()
}

// sortByLoad 按负载排序节点（简单冒泡排序）
func (r *ServiceRegistry) sortByLoad(nodes []*ServiceNode) {
	n := len(nodes)
	for i := 0; i < n-1; i++ {
		for j := 0; j < n-i-1; j++ {
			if nodes[j].Load > nodes[j+1].Load {
				nodes[j], nodes[j+1] = nodes[j+1], nodes[j]
			}
		}
	}
}

// 辅助方法
func (r *ServiceRegistry) setJSONHeaders(w http.ResponseWriter) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
}

func (r *ServiceRegistry) writeJSON(w http.ResponseWriter, data interface{}) {
	json.NewEncoder(w).Encode(data)
}

func (r *ServiceRegistry) writeError(w http.ResponseWriter, status int, message string) {
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(map[string]string{
		"error":  message,
		"status": "error",
	})
}