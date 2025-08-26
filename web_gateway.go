// Web网关服务器 - 将HTTP请求转换为RPC调用
// Linus式设计：简单的HTTP到RPC桥接，没有复杂的中间层
package main

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"strings"
)

// WebGateway HTTP到RPC的网关
type WebGateway struct {
	rpcClient *Client
	httpPort  string
}

// NewWebGateway 创建新的Web网关
func NewWebGateway(rpcAddr, httpPort string) *WebGateway {
	client := NewClient(rpcAddr)
	return &WebGateway{
		rpcClient: client,
		httpPort:  httpPort,
	}
}

// Start 启动Web网关服务器
func (w *WebGateway) Start() error {
	// 连接到RPC服务器
	if err := w.rpcClient.Connect(); err != nil {
		return fmt.Errorf("connect to RPC server: %w", err)
	}
	
	// 设置HTTP路由
	http.HandleFunc("/", w.handleStatic)
	http.HandleFunc("/api/ping", w.handlePing)
	http.HandleFunc("/api/files", w.handleFiles)
	http.HandleFunc("/api/upload", w.handleUpload)
	http.HandleFunc("/api/download/", w.handleDownload)
	http.HandleFunc("/api/delete/", w.handleDelete)
	
	log.Printf("Web Gateway starting on http://localhost%s", w.httpPort)
	log.Printf("Connected to RPC server, serving web interface...")
	
	return http.ListenAndServe(w.httpPort, nil)
}

// handleStatic 处理静态文件请求
func (w *WebGateway) handleStatic(writer http.ResponseWriter, request *http.Request) {
	if request.URL.Path == "/" {
		w.serveHTML(writer)
		return
	}
	
	// 处理其他静态资源
	http.NotFound(writer, request)
}

// serveHTML 提供HTML界面
func (w *WebGateway) serveHTML(writer http.ResponseWriter) {
	writer.Header().Set("Content-Type", "text/html; charset=utf-8")
	
	html := `<!DOCTYPE html>
<html lang="zh-CN">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>Simple RPC 分布式文件系统</title>
    <style>
        * { margin: 0; padding: 0; box-sizing: border-box; }
        body { 
            font-family: 'Segoe UI', -apple-system, sans-serif; 
            background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
            min-height: 100vh;
            padding: 20px;
        }
        .container { 
            max-width: 800px; 
            margin: 0 auto; 
            background: white; 
            border-radius: 15px; 
            box-shadow: 0 20px 40px rgba(0,0,0,0.1);
            overflow: hidden;
        }
        .header { 
            background: linear-gradient(135deg, #2c3e50, #3498db); 
            color: white; 
            padding: 30px; 
            text-align: center;
        }
        .header h1 { font-size: 2.2em; margin-bottom: 10px; }
        .header p { opacity: 0.9; font-size: 1.1em; }
        .content { padding: 30px; }
        .section { margin-bottom: 30px; }
        .section h3 { 
            color: #2c3e50; 
            margin-bottom: 15px; 
            font-size: 1.3em;
            display: flex;
            align-items: center;
        }
        .section h3::before {
            content: '';
            width: 4px;
            height: 20px;
            background: #3498db;
            margin-right: 10px;
            border-radius: 2px;
        }
        
        /* 上传区域 */
        .upload-area {
            border: 2px dashed #3498db;
            border-radius: 10px;
            padding: 40px;
            text-align: center;
            background: #f8f9ff;
            transition: all 0.3s ease;
            cursor: pointer;
        }
        .upload-area:hover { 
            border-color: #2c3e50; 
            background: #e8f4fd; 
        }
        .upload-area.dragover { 
            border-color: #27ae60; 
            background: #d5f4e6; 
        }
        .upload-icon { font-size: 3em; color: #3498db; margin-bottom: 15px; }
        
        /* 文件列表 */
        .file-list {
            background: #f8f9fa;
            border-radius: 10px;
            padding: 20px;
            max-height: 400px;
            overflow-y: auto;
        }
        .file-item {
            display: flex;
            align-items: center;
            padding: 15px;
            background: white;
            margin-bottom: 10px;
            border-radius: 8px;
            box-shadow: 0 2px 5px rgba(0,0,0,0.1);
            transition: transform 0.2s ease;
        }
        .file-item:hover { transform: translateY(-2px); }
        .file-icon { font-size: 1.5em; margin-right: 15px; }
        .file-info { flex: 1; }
        .file-name { font-weight: 600; color: #2c3e50; }
        .file-details { font-size: 0.9em; color: #7f8c8d; margin-top: 5px; }
        
        /* 按钮 */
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
            margin-right: 10px;
        }
        .btn-primary { background: #3498db; color: white; }
        .btn-primary:hover { background: #2980b9; transform: translateY(-1px); }
        .btn-success { background: #27ae60; color: white; }
        .btn-success:hover { background: #219a52; }
        .btn-danger { background: #e74c3c; color: white; }
        .btn-danger:hover { background: #c0392b; }
        
        /* 状态信息 */
        .status {
            padding: 15px;
            border-radius: 8px;
            margin: 15px 0;
            font-weight: 500;
        }
        .status.success { background: #d5f4e6; color: #27ae60; border-left: 4px solid #27ae60; }
        .status.error { background: #ffeaea; color: #e74c3c; border-left: 4px solid #e74c3c; }
        .status.info { background: #e8f4fd; color: #3498db; border-left: 4px solid #3498db; }
        
        /* 响应式 */
        @media (max-width: 600px) {
            .container { margin: 10px; }
            .content { padding: 20px; }
            .header { padding: 20px; }
            .header h1 { font-size: 1.8em; }
        }
    </style>
</head>
<body>
    <div class="container">
        <div class="header">
            <h1>🚀 Simple RPC 分布式文件系统</h1>
            <p>Linus式设计哲学 • 简单但强大的分布式存储</p>
        </div>
        
        <div class="content">
            <!-- 系统状态 -->
            <div class="section">
                <h3>系统状态</h3>
                <div id="status" class="status info">
                    连接中...
                </div>
            </div>
            
            <!-- 文件上传 -->
            <div class="section">
                <h3>文件上传</h3>
                <div class="upload-area" id="uploadArea">
                    <div class="upload-icon">📁</div>
                    <h4>拖拽文件到此处或点击选择</h4>
                    <p style="margin-top: 10px; color: #7f8c8d;">支持任意格式文件</p>
                    <input type="file" id="fileInput" style="display: none;" multiple>
                </div>
            </div>
            
            <!-- 文件列表 -->
            <div class="section">
                <h3>文件管理</h3>
                <button class="btn btn-primary" onclick="refreshFiles()">🔄 刷新列表</button>
                <div id="fileList" class="file-list" style="margin-top: 15px;">
                    <div style="text-align: center; padding: 20px; color: #7f8c8d;">
                        加载中...
                    </div>
                </div>
            </div>
        </div>
    </div>

    <script>
        // 全局状态
        let isConnected = false;
        
        // 初始化
        document.addEventListener('DOMContentLoaded', function() {
            checkConnection();
            setupUpload();
            refreshFiles();
        });
        
        // 检查连接状态
        async function checkConnection() {
            try {
                const response = await fetch('/api/ping');
                const data = await response.json();
                
                if (response.ok && data.result === 'pong') {
                    isConnected = true;
                    showStatus('✅ RPC服务器连接正常', 'success');
                } else {
                    throw new Error('Ping failed');
                }
            } catch (error) {
                isConnected = false;
                showStatus('❌ 无法连接到RPC服务器', 'error');
            }
        }
        
        // 显示状态信息
        function showStatus(message, type) {
            const statusEl = document.getElementById('status');
            statusEl.textContent = message;
            statusEl.className = 'status ' + type;
        }
        
        // 设置文件上传
        function setupUpload() {
            const uploadArea = document.getElementById('uploadArea');
            const fileInput = document.getElementById('fileInput');
            
            // 点击上传区域
            uploadArea.addEventListener('click', () => fileInput.click());
            
            // 文件选择
            fileInput.addEventListener('change', handleFiles);
            
            // 拖拽上传
            uploadArea.addEventListener('dragover', (e) => {
                e.preventDefault();
                uploadArea.classList.add('dragover');
            });
            
            uploadArea.addEventListener('dragleave', () => {
                uploadArea.classList.remove('dragover');
            });
            
            uploadArea.addEventListener('drop', (e) => {
                e.preventDefault();
                uploadArea.classList.remove('dragover');
                handleFiles({ target: { files: e.dataTransfer.files } });
            });
        }
        
        // 处理文件上传
        async function handleFiles(event) {
            const files = event.target.files;
            if (!files.length) return;
            
            for (let file of files) {
                await uploadFile(file);
            }
            
            // 重置文件输入
            document.getElementById('fileInput').value = '';
            
            // 刷新文件列表
            refreshFiles();
        }
        
        // 上传单个文件
        async function uploadFile(file) {
            showStatus('📤 正在上传: ' + file.name, 'info');
            
            try {
                const formData = new FormData();
                formData.append('file', file);
                
                const response = await fetch('/api/upload', {
                    method: 'POST',
                    body: formData
                });
                
                const data = await response.json();
                
                if (response.ok) {
                    showStatus('✅ ' + data.message, 'success');
                } else {
                    throw new Error(data.error || '上传失败');
                }
            } catch (error) {
                showStatus('❌ 上传失败: ' + error.message, 'error');
            }
        }
        
        // 刷新文件列表
        async function refreshFiles() {
            try {
                const response = await fetch('/api/files');
                const data = await response.json();
                
                if (response.ok) {
                    displayFiles(data.files || []);
                } else {
                    throw new Error(data.error || '获取文件列表失败');
                }
            } catch (error) {
                document.getElementById('fileList').innerHTML = 
                    '<div style="text-align: center; padding: 20px; color: #e74c3c;">❌ ' + error.message + '</div>';
            }
        }
        
        // 显示文件列表
        function displayFiles(files) {
            const fileList = document.getElementById('fileList');
            
            if (!files.length) {
                fileList.innerHTML = '<div style="text-align: center; padding: 20px; color: #7f8c8d;">📁 暂无文件</div>';
                return;
            }
            
            const html = files.map(file => {
                const icon = file.is_dir ? '📁' : '📄';
                const size = formatSize(file.size);
                const date = new Date(file.mod_time).toLocaleString('zh-CN');
                
                return ` + "`" + `
                    <div class="file-item">
                        <div class="file-icon">${icon}</div>
                        <div class="file-info">
                            <div class="file-name">${file.name}</div>
                            <div class="file-details">${size} • ${date}</div>
                        </div>
                        <div class="file-actions">
                            <a href="/api/download/${encodeURIComponent(file.name)}" 
                               class="btn btn-success" download>📥 下载</a>
                            <button class="btn btn-danger" 
                                    onclick="deleteFile('${file.name}')">🗑️ 删除</button>
                        </div>
                    </div>
                ` + "`" + `;
            }).join('');
            
            fileList.innerHTML = html;
        }
        
        // 删除文件
        async function deleteFile(filename) {
            if (!confirm('确定要删除文件 "' + filename + '" 吗？')) {
                return;
            }
            
            showStatus('🗑️ 正在删除: ' + filename, 'info');
            
            try {
                const response = await fetch('/api/delete/' + encodeURIComponent(filename), {
                    method: 'DELETE'
                });
                
                const data = await response.json();
                
                if (response.ok) {
                    showStatus('✅ ' + data.message, 'success');
                    refreshFiles();
                } else {
                    throw new Error(data.error || '删除失败');
                }
            } catch (error) {
                showStatus('❌ 删除失败: ' + error.message, 'error');
            }
        }
        
        // 格式化文件大小
        function formatSize(bytes) {
            if (bytes === 0) return '0 B';
            const k = 1024;
            const sizes = ['B', 'KB', 'MB', 'GB'];
            const i = Math.floor(Math.log(bytes) / Math.log(k));
            return parseFloat((bytes / Math.pow(k, i)).toFixed(1)) + ' ' + sizes[i];
        }
    </script>
</body>
</html>`
	
	fmt.Fprint(writer, html)
}

// handlePing 处理ping请求
func (w *WebGateway) handlePing(writer http.ResponseWriter, request *http.Request) {
	w.setJSONHeaders(writer)
	
	result, err := w.rpcClient.Call("ping", nil)
	if err != nil {
		w.writeError(writer, http.StatusInternalServerError, "RPC call failed: "+err.Error())
		return
	}
	
	w.writeJSON(writer, map[string]interface{}{
		"result": result,
		"status": "ok",
	})
}

// handleFiles 处理文件列表请求
func (w *WebGateway) handleFiles(writer http.ResponseWriter, request *http.Request) {
	w.setJSONHeaders(writer)
	
	result, err := w.rpcClient.Call("FileService.List", nil)
	if err != nil {
		w.writeError(writer, http.StatusInternalServerError, "获取文件列表失败: "+err.Error())
		return
	}
	
	w.writeJSON(writer, map[string]interface{}{
		"files": result,
		"status": "ok",
	})
}

// handleUpload 处理文件上传
func (w *WebGateway) handleUpload(writer http.ResponseWriter, request *http.Request) {
	w.setJSONHeaders(writer)
	
	if request.Method != "POST" {
		w.writeError(writer, http.StatusMethodNotAllowed, "只支持POST方法")
		return
	}
	
	// 解析multipart form
	err := request.ParseMultipartForm(32 << 20) // 32MB
	if err != nil {
		w.writeError(writer, http.StatusBadRequest, "解析上传数据失败: "+err.Error())
		return
	}
	
	file, header, err := request.FormFile("file")
	if err != nil {
		w.writeError(writer, http.StatusBadRequest, "获取上传文件失败: "+err.Error())
		return
	}
	defer file.Close()
	
	// 读取文件内容
	content, err := io.ReadAll(file)
	if err != nil {
		w.writeError(writer, http.StatusInternalServerError, "读取文件内容失败: "+err.Error())
		return
	}
	
	// 构建RPC请求
	req := UploadRequest{
		Filename: header.Filename,
		Content:  base64.StdEncoding.EncodeToString(content),
	}
	
	// 调用RPC服务
	result, err := w.rpcClient.Call("FileService.Upload", req)
	if err != nil {
		w.writeError(writer, http.StatusInternalServerError, "上传失败: "+err.Error())
		return
	}
	
	w.writeJSON(writer, map[string]interface{}{
		"message": result,
		"status":  "ok",
	})
}

// handleDownload 处理文件下载
func (w *WebGateway) handleDownload(writer http.ResponseWriter, request *http.Request) {
	filename := strings.TrimPrefix(request.URL.Path, "/api/download/")
	if filename == "" {
		http.Error(writer, "文件名不能为空", http.StatusBadRequest)
		return
	}
	
	// 调用RPC服务下载文件
	req := DownloadRequest{Filename: filename}
	result, err := w.rpcClient.Call("FileService.Download", req)
	if err != nil {
		http.Error(writer, "下载失败: "+err.Error(), http.StatusInternalServerError)
		return
	}
	
	// 解析响应
	jsonData, _ := json.Marshal(result)
	var resp DownloadResponse
	json.Unmarshal(jsonData, &resp)
	
	// 解码文件内容
	content, err := base64.StdEncoding.DecodeString(resp.Content)
	if err != nil {
		http.Error(writer, "解码文件内容失败: "+err.Error(), http.StatusInternalServerError)
		return
	}
	
	// 设置下载响应头
	writer.Header().Set("Content-Disposition", "attachment; filename=\""+resp.Filename+"\"")
	writer.Header().Set("Content-Type", "application/octet-stream")
	writer.Header().Set("Content-Length", fmt.Sprintf("%d", len(content)))
	
	// 发送文件内容
	writer.Write(content)
}

// handleDelete 处理文件删除
func (w *WebGateway) handleDelete(writer http.ResponseWriter, request *http.Request) {
	w.setJSONHeaders(writer)
	
	if request.Method != "DELETE" {
		w.writeError(writer, http.StatusMethodNotAllowed, "只支持DELETE方法")
		return
	}
	
	filename := strings.TrimPrefix(request.URL.Path, "/api/delete/")
	if filename == "" {
		w.writeError(writer, http.StatusBadRequest, "文件名不能为空")
		return
	}
	
	// 调用RPC服务删除文件
	req := DeleteRequest{Filename: filename}
	result, err := w.rpcClient.Call("FileService.Delete", req)
	if err != nil {
		w.writeError(writer, http.StatusInternalServerError, "删除失败: "+err.Error())
		return
	}
	
	w.writeJSON(writer, map[string]interface{}{
		"message": result,
		"status":  "ok",
	})
}

// 辅助方法
func (w *WebGateway) setJSONHeaders(writer http.ResponseWriter) {
	writer.Header().Set("Content-Type", "application/json")
	writer.Header().Set("Access-Control-Allow-Origin", "*")
	writer.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
	writer.Header().Set("Access-Control-Allow-Headers", "Content-Type")
}

func (w *WebGateway) writeJSON(writer http.ResponseWriter, data interface{}) {
	json.NewEncoder(writer).Encode(data)
}

func (w *WebGateway) writeError(writer http.ResponseWriter, status int, message string) {
	writer.WriteHeader(status)
	json.NewEncoder(writer).Encode(map[string]string{
		"error": message,
		"status": "error",
	})
}