// 负载均衡器 - 智能路由和故障转移
// Linus式设计：简单但有效的负载均衡算法
package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"sync"
	"time"
)

// LoadBalancer 负载均衡器
type LoadBalancer struct {
	registryAddr string                // 注册中心地址
	nodes        map[string]*ServiceNode // 缓存的节点信息
	clients      map[string]*Client     // RPC客户端连接池
	currentIndex int                   // 轮询索引
	mu           sync.RWMutex          // 读写锁
	httpPort     string                // HTTP服务端口
}

// NewLoadBalancer 创建负载均衡器
func NewLoadBalancer(registryAddr, httpPort string) *LoadBalancer {
	lb := &LoadBalancer{
		registryAddr: registryAddr,
		nodes:        make(map[string]*ServiceNode),
		clients:      make(map[string]*Client),
		httpPort:     httpPort,
	}
	
	// 启动节点发现协程
	go lb.nodeDiscovery()
	
	return lb
}

// Start 启动负载均衡器
func (lb *LoadBalancer) Start() error {
	// 设置HTTP路由
	http.HandleFunc("/", lb.handleStatic)
	http.HandleFunc("/api/ping", lb.handlePing)
	http.HandleFunc("/api/files", lb.handleFiles)
	http.HandleFunc("/api/upload", lb.handleUpload)
	http.HandleFunc("/api/download/", lb.handleDownload)
	http.HandleFunc("/api/delete/", lb.handleDelete)
	http.HandleFunc("/api/nodes", lb.handleNodes)        // 节点状态
	http.HandleFunc("/api/stats", lb.handleStats)        // 负载统计
	
	log.Printf("⚖️ Load Balancer starting on http://localhost%s", lb.httpPort)
	log.Printf("🔍 Connected to registry: %s", lb.registryAddr)
	log.Printf("📊 Available endpoints:")
	log.Printf("   GET  /              - Web interface")
	log.Printf("   POST /api/upload    - Upload file (load balanced)")
	log.Printf("   GET  /api/files     - List files (from all nodes)")
	log.Printf("   GET  /api/nodes     - Show node status")
	log.Printf("   GET  /api/stats     - Load balancing stats")
	
	return http.ListenAndServe(lb.httpPort, nil)
}

// nodeDiscovery 节点发现协程
func (lb *LoadBalancer) nodeDiscovery() {
	ticker := time.NewTicker(10 * time.Second) // 每10秒发现一次
	defer ticker.Stop()
	
	for {
		lb.discoverNodes()
		<-ticker.C
	}
}

// discoverNodes 从注册中心发现节点
func (lb *LoadBalancer) discoverNodes() {
	resp, err := http.Get(fmt.Sprintf("http://%s/discover", lb.registryAddr))
	if err != nil {
		// log.Printf("⚠️ Failed to discover nodes: %v", err)
		return
	}
	defer resp.Body.Close()
	
	var result struct {
		Nodes  []*ServiceNode `json:"nodes"`
		Status string         `json:"status"`
	}
	
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		log.Printf("⚠️ Failed to decode discovery result: %v", err)
		return
	}
	
	// 更新节点缓存
	lb.mu.Lock()
	newNodes := make(map[string]*ServiceNode)
	for _, node := range result.Nodes {
		newNodes[node.ID] = node
		
		// 为新节点创建RPC客户端
		if _, exists := lb.clients[node.ID]; !exists {
			client := NewClient(node.Address)
			if err := client.Connect(); err == nil {
				lb.clients[node.ID] = client
				log.Printf("🔌 Connected to node %s (%s)", node.ID, node.Address)
			} else {
				log.Printf("⚠️ Failed to connect to node %s: %v", node.ID, err)
			}
		}
	}
	
	// 关闭不再存在的节点连接
	for nodeID, client := range lb.clients {
		if _, exists := newNodes[nodeID]; !exists {
			client.Close()
			delete(lb.clients, nodeID)
			log.Printf("🔌 Disconnected from node %s", nodeID)
		}
	}
	
	lb.nodes = newNodes
	lb.mu.Unlock()
}

// selectNode 选择最优节点 (负载最小的节点)
func (lb *LoadBalancer) selectNode() (*ServiceNode, *Client, error) {
	lb.mu.RLock()
	defer lb.mu.RUnlock()
	
	if len(lb.nodes) == 0 {
		return nil, nil, fmt.Errorf("no available nodes")
	}
	
	// 选择负载最小的健康节点
	var bestNode *ServiceNode
	var bestClient *Client
	minLoad := 101 // 大于最大负载值
	
	for nodeID, node := range lb.nodes {
		if node.Health == "healthy" && node.Load < minLoad {
			if client, exists := lb.clients[nodeID]; exists {
				bestNode = node
				bestClient = client
				minLoad = node.Load
			}
		}
	}
	
	if bestNode == nil {
		return nil, nil, fmt.Errorf("no healthy nodes available")
	}
	
	return bestNode, bestClient, nil
}

// selectNodeRoundRobin 轮询选择节点
func (lb *LoadBalancer) selectNodeRoundRobin() (*ServiceNode, *Client, error) {
	lb.mu.Lock()
	defer lb.mu.Unlock()
	
	if len(lb.nodes) == 0 {
		return nil, nil, fmt.Errorf("no available nodes")
	}
	
	// 获取健康节点列表
	var healthyNodes []*ServiceNode
	var healthyClients []*Client
	
	for nodeID, node := range lb.nodes {
		if node.Health == "healthy" {
			if client, exists := lb.clients[nodeID]; exists {
				healthyNodes = append(healthyNodes, node)
				healthyClients = append(healthyClients, client)
			}
		}
	}
	
	if len(healthyNodes) == 0 {
		return nil, nil, fmt.Errorf("no healthy nodes available")
	}
	
	// 轮询选择
	selectedIndex := lb.currentIndex % len(healthyNodes)
	lb.currentIndex++
	
	return healthyNodes[selectedIndex], healthyClients[selectedIndex], nil
}

// handlePing 处理ping请求 (路由到任意节点)
func (lb *LoadBalancer) handlePing(w http.ResponseWriter, r *http.Request) {
	lb.setJSONHeaders(w)
	
	node, client, err := lb.selectNode()
	if err != nil {
		lb.writeError(w, http.StatusServiceUnavailable, "No available nodes: "+err.Error())
		return
	}
	
	result, err := client.Call("ping", nil)
	if err != nil {
		lb.writeError(w, http.StatusInternalServerError, fmt.Sprintf("RPC call to %s failed: %v", node.ID, err))
		return
	}
	
	lb.writeJSON(w, map[string]interface{}{
		"result":    result,
		"node_id":   node.ID,
		"node_addr": node.Address,
		"status":    "ok",
	})
}

// handleFiles 处理文件列表请求 (聚合所有节点)
func (lb *LoadBalancer) handleFiles(w http.ResponseWriter, r *http.Request) {
	lb.setJSONHeaders(w)
	
	lb.mu.RLock()
	allFiles := make([]map[string]interface{}, 0)
	
	// 从所有健康节点获取文件列表
	for nodeID, node := range lb.nodes {
		if node.Health == "healthy" {
			if client, exists := lb.clients[nodeID]; exists {
				result, err := client.CallWithTimeout("FileService.List", nil, 5*time.Second)
				if err != nil {
					log.Printf("⚠️ Failed to get files from node %s: %v", nodeID, err)
					continue
				}
				
				// 解析文件列表
				if fileList, ok := result.([]interface{}); ok {
					for _, file := range fileList {
						if fileMap, ok := file.(map[string]interface{}); ok {
							// 添加节点信息
							fileMap["node_id"] = nodeID
							fileMap["node_region"] = node.Region
							allFiles = append(allFiles, fileMap)
						}
					}
				}
			}
		}
	}
	lb.mu.RUnlock()
	
	lb.writeJSON(w, map[string]interface{}{
		"files":  allFiles,
		"count":  len(allFiles),
		"status": "ok",
	})
}

// handleUpload 处理文件上传 (负载均衡)
func (lb *LoadBalancer) handleUpload(w http.ResponseWriter, r *http.Request) {
	lb.setJSONHeaders(w)
	
	if r.Method != "POST" {
		lb.writeError(w, http.StatusMethodNotAllowed, "只支持POST方法")
		return
	}
	
	// 选择最优节点
	node, _, err := lb.selectNode()
	if err != nil {
		lb.writeError(w, http.StatusServiceUnavailable, "No available nodes: "+err.Error())
		return
	}
	
	// 解析上传文件
	err = r.ParseMultipartForm(32 << 20) // 32MB
	if err != nil {
		lb.writeError(w, http.StatusBadRequest, "解析上传数据失败: "+err.Error())
		return
	}
	
	_, header, err := r.FormFile("file")
	if err != nil {
		lb.writeError(w, http.StatusBadRequest, "获取上传文件失败: "+err.Error())
		return
	}
	
	// TODO: 实现完整的上传逻辑
	
	lb.writeJSON(w, map[string]interface{}{
		"message":   fmt.Sprintf("文件 %s 已准备上传到节点 %s", header.Filename, node.ID),
		"node_id":   node.ID,
		"node_addr": node.Address,
		"status":    "ok",
	})
}

// handleNodes 显示节点状态
func (lb *LoadBalancer) handleNodes(w http.ResponseWriter, r *http.Request) {
	lb.setJSONHeaders(w)
	
	lb.mu.RLock()
	nodeList := make([]*ServiceNode, 0, len(lb.nodes))
	for _, node := range lb.nodes {
		nodeList = append(nodeList, node)
	}
	lb.mu.RUnlock()
	
	lb.writeJSON(w, map[string]interface{}{
		"nodes":  nodeList,
		"count":  len(nodeList),
		"status": "ok",
	})
}

// handleStats 显示负载统计
func (lb *LoadBalancer) handleStats(w http.ResponseWriter, r *http.Request) {
	lb.setJSONHeaders(w)
	
	lb.mu.RLock()
	totalNodes := len(lb.nodes)
	healthyNodes := 0
	totalLoad := 0
	
	for _, node := range lb.nodes {
		if node.Health == "healthy" {
			healthyNodes++
		}
		totalLoad += node.Load
	}
	lb.mu.RUnlock()
	
	avgLoad := 0
	if totalNodes > 0 {
		avgLoad = totalLoad / totalNodes
	}
	
	lb.writeJSON(w, map[string]interface{}{
		"total_nodes":   totalNodes,
		"healthy_nodes": healthyNodes,
		"unhealthy_nodes": totalNodes - healthyNodes,
		"average_load":  avgLoad,
		"total_requests": lb.currentIndex, // 简单的请求计数
		"status":        "ok",
	})
}

// handleStatic, handleDownload, handleDelete 等方法...
// (为简洁起见，这里省略具体实现，可以参考之前的web_gateway.go)
func (lb *LoadBalancer) handleStatic(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path == "/" {
		lb.serveLoadBalancerHTML(w)
		return
	}
	http.NotFound(w, r)
}

// serveLoadBalancerHTML 提供负载均衡器管理界面
func (lb *LoadBalancer) serveLoadBalancerHTML(w http.ResponseWriter) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	
	html := `<!DOCTYPE html>
<html lang="zh-CN">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>RPC 负载均衡器管理</title>
    <style>
        * { margin: 0; padding: 0; box-sizing: border-box; }
        body { 
            font-family: 'Segoe UI', -apple-system, sans-serif; 
            background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
            min-height: 100vh;
            padding: 20px;
        }
        .container { 
            max-width: 1200px; 
            margin: 0 auto; 
            background: white; 
            border-radius: 15px; 
            box-shadow: 0 20px 40px rgba(0,0,0,0.1);
            overflow: hidden;
        }
        .header { 
            background: linear-gradient(135deg, #ff6b6b, #ee5a24); 
            color: white; 
            padding: 30px; 
            text-align: center;
        }
        .header h1 { font-size: 2.2em; margin-bottom: 10px; }
        .header p { opacity: 0.9; font-size: 1.1em; }
        .content { padding: 30px; }
        .stats-grid {
            display: grid;
            grid-template-columns: repeat(auto-fit, minmax(250px, 1fr));
            gap: 20px;
            margin-bottom: 30px;
        }
        .stat-card {
            background: #f8f9fa;
            border-radius: 10px;
            padding: 25px;
            text-align: center;
            border-left: 5px solid #ff6b6b;
            transition: transform 0.2s ease;
        }
        .stat-card:hover { transform: translateY(-5px); }
        .stat-number { font-size: 2.5em; font-weight: bold; color: #2c3e50; }
        .stat-label { font-size: 1.1em; color: #7f8c8d; margin-top: 5px; }
        .nodes-section {
            background: #f8f9fa;
            border-radius: 10px;
            padding: 25px;
            margin-bottom: 20px;
        }
        .section-title {
            font-size: 1.5em;
            color: #2c3e50;
            margin-bottom: 20px;
            display: flex;
            align-items: center;
        }
        .section-title::before {
            content: '⚖️';
            margin-right: 10px;
        }
        .node-item {
            background: white;
            border-radius: 8px;
            padding: 20px;
            margin-bottom: 15px;
            box-shadow: 0 2px 5px rgba(0,0,0,0.1);
            display: flex;
            justify-content: space-between;
            align-items: center;
        }
        .node-info h3 {
            color: #2c3e50;
            margin-bottom: 8px;
        }
        .node-details {
            color: #7f8c8d;
            font-size: 0.9em;
        }
        .node-status {
            display: flex;
            align-items: center;
            gap: 15px;
        }
        .status-badge {
            padding: 5px 15px;
            border-radius: 20px;
            font-weight: bold;
            font-size: 0.9em;
        }
        .status-healthy { background: #d5f4e6; color: #27ae60; }
        .status-unhealthy { background: #ffeaea; color: #e74c3c; }
        .load-bar {
            width: 80px;
            height: 8px;
            background: #ecf0f1;
            border-radius: 4px;
            overflow: hidden;
        }
        .load-fill {
            height: 100%;
            background: linear-gradient(90deg, #27ae60, #f39c12, #e74c3c);
            transition: width 0.3s ease;
        }
        .controls {
            display: flex;
            gap: 15px;
            flex-wrap: wrap;
        }
        .btn {
            padding: 12px 25px;
            border: none;
            border-radius: 6px;
            cursor: pointer;
            font-size: 14px;
            font-weight: 600;
            transition: all 0.3s ease;
            text-decoration: none;
            display: inline-block;
        }
        .btn-primary { background: #3498db; color: white; }
        .btn-primary:hover { background: #2980b9; transform: translateY(-1px); }
        .btn-success { background: #27ae60; color: white; }
        .btn-success:hover { background: #219a52; }
        .btn-danger { background: #e74c3c; color: white; }
        .btn-danger:hover { background: #c0392b; }
        .refresh-indicator {
            font-size: 0.9em;
            color: #7f8c8d;
            text-align: center;
            margin-top: 20px;
        }
        @media (max-width: 768px) {
            .node-item { flex-direction: column; gap: 15px; }
            .stats-grid { grid-template-columns: 1fr; }
        }
    </style>
</head>
<body>
    <div class="container">
        <div class="header">
            <h1>⚖️ RPC 负载均衡器</h1>
            <p>分布式系统智能流量调度中心</p>
        </div>
        
        <div class="content">
            <!-- 统计概览 -->
            <div class="stats-grid">
                <div class="stat-card">
                    <div class="stat-number" id="totalNodes">-</div>
                    <div class="stat-label">总节点数</div>
                </div>
                <div class="stat-card">
                    <div class="stat-number" id="healthyNodes">-</div>
                    <div class="stat-label">健康节点</div>
                </div>
                <div class="stat-card">
                    <div class="stat-number" id="avgLoad">-</div>
                    <div class="stat-label">平均负载</div>
                </div>
                <div class="stat-card">
                    <div class="stat-number" id="totalRequests">-</div>
                    <div class="stat-label">处理请求</div>
                </div>
            </div>

            <!-- 控制面板 -->
            <div class="controls">
                <button class="btn btn-primary" onclick="refreshData()">🔄 刷新数据</button>
                <button class="btn btn-success" onclick="testConnection()">🏓 测试连接</button>
                <a href="http://localhost:9000/nodes" class="btn btn-primary" target="_blank">📋 注册中心</a>
                <a href="http://localhost:8082" class="btn btn-success" target="_blank">🌐 Web界面</a>
            </div>

            <!-- 节点列表 -->
            <div class="nodes-section">
                <div class="section-title">存储节点状态</div>
                <div id="nodesList">
                    <div style="text-align: center; padding: 40px; color: #7f8c8d;">
                        加载中...
                    </div>
                </div>
            </div>

            <div class="refresh-indicator">
                数据每10秒自动刷新 | 最后更新: <span id="lastUpdate">-</span>
            </div>
        </div>
    </div>

    <script>
        let autoRefreshInterval;
        
        // 页面加载完成后初始化
        document.addEventListener('DOMContentLoaded', function() {
            refreshData();
            startAutoRefresh();
        });

        // 刷新数据
        async function refreshData() {
            await Promise.all([
                loadStats(),
                loadNodes()
            ]);
            updateLastRefreshTime();
        }

        // 加载统计数据
        async function loadStats() {
            try {
                const response = await fetch('/api/stats');
                const data = await response.json();
                
                if (response.ok) {
                    document.getElementById('totalNodes').textContent = data.total_nodes || 0;
                    document.getElementById('healthyNodes').textContent = data.healthy_nodes || 0;
                    document.getElementById('avgLoad').textContent = (data.average_load || 0) + '%';
                    document.getElementById('totalRequests').textContent = data.total_requests || 0;
                } else {
                    console.error('Failed to load stats:', data.error);
                }
            } catch (error) {
                console.error('Error loading stats:', error);
            }
        }

        // 加载节点列表
        async function loadNodes() {
            try {
                const response = await fetch('/api/nodes');
                const data = await response.json();
                
                if (response.ok) {
                    displayNodes(data.nodes || []);
                } else {
                    document.getElementById('nodesList').innerHTML = 
                        '<div style="text-align: center; padding: 20px; color: #e74c3c;">❌ ' + (data.error || '加载失败') + '</div>';
                }
            } catch (error) {
                document.getElementById('nodesList').innerHTML = 
                    '<div style="text-align: center; padding: 20px; color: #e74c3c;">❌ 网络错误: ' + error.message + '</div>';
            }
        }

        // 显示节点列表
        function displayNodes(nodes) {
            const container = document.getElementById('nodesList');
            
            if (!nodes.length) {
                container.innerHTML = '<div style="text-align: center; padding: 20px; color: #7f8c8d;">📭 暂无节点</div>';
                return;
            }

            const html = nodes.map(node => {
                const statusClass = node.health === 'healthy' ? 'status-healthy' : 'status-unhealthy';
                const statusIcon = node.health === 'healthy' ? '✅' : '❌';
                const regionFlag = getRegionFlag(node.region);
                
                return ` + "`" + `
                    <div class="node-item">
                        <div class="node-info">
                            <h3>${regionFlag} ${node.id}</h3>
                            <div class="node-details">
                                地址: ${node.address} | 区域: ${node.region} | 
                                最后心跳: ${formatTime(node.last_ping)}
                            </div>
                        </div>
                        <div class="node-status">
                            <div class="load-bar">
                                <div class="load-fill" style="width: ${node.load}%"></div>
                            </div>
                            <span style="font-size: 0.9em; color: #7f8c8d;">${node.load}%</span>
                            <span class="status-badge ${statusClass}">
                                ${statusIcon} ${node.health}
                            </span>
                        </div>
                    </div>
                ` + "`" + `;
            }).join('');

            container.innerHTML = html;
        }

        // 获取区域旗帜
        function getRegionFlag(region) {
            const flags = {
                'beijing': '🏛️',
                'shanghai': '🏙️', 
                'guangzhou': '🌴',
                'default': '🏢'
            };
            return flags[region] || flags.default;
        }

        // 格式化时间
        function formatTime(timeString) {
            const date = new Date(timeString);
            return date.toLocaleTimeString('zh-CN');
        }

        // 测试连接
        async function testConnection() {
            try {
                const response = await fetch('/api/ping');
                const data = await response.json();
                
                if (response.ok) {
                    alert('✅ 连接测试成功！\n' + 
                          '响应节点: ' + data.node_id + '\n' +
                          '节点地址: ' + data.node_addr);
                } else {
                    alert('❌ 连接测试失败: ' + (data.error || '未知错误'));
                }
            } catch (error) {
                alert('❌ 网络错误: ' + error.message);
            }
        }

        // 开始自动刷新
        function startAutoRefresh() {
            autoRefreshInterval = setInterval(refreshData, 10000); // 10秒刷新一次
        }

        // 停止自动刷新
        function stopAutoRefresh() {
            if (autoRefreshInterval) {
                clearInterval(autoRefreshInterval);
            }
        }

        // 更新最后刷新时间
        function updateLastRefreshTime() {
            document.getElementById('lastUpdate').textContent = new Date().toLocaleTimeString('zh-CN');
        }

        // 页面卸载时清理
        window.addEventListener('beforeunload', stopAutoRefresh);
    </script>
</body>
</html>`;
	
	fmt.Fprint(w, html)
}

func (lb *LoadBalancer) handleDownload(w http.ResponseWriter, r *http.Request) {
	// 实现文件下载逻辑...
}

func (lb *LoadBalancer) handleDelete(w http.ResponseWriter, r *http.Request) {
	// 实现文件删除逻辑...
}

// 辅助方法
func (lb *LoadBalancer) setJSONHeaders(w http.ResponseWriter) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Access-Control-Allow-Origin", "*")
}

func (lb *LoadBalancer) writeJSON(w http.ResponseWriter, data interface{}) {
	json.NewEncoder(w).Encode(data)
}

func (lb *LoadBalancer) writeError(w http.ResponseWriter, status int, message string) {
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(map[string]string{
		"error": message,
		"status": "error",
	})
}