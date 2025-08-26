// 文件服务客户端测试
package main

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"log"
	"os"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("=== Simple RPC 分布式文件服务演示 ===")
		fmt.Println("用法:")
		fmt.Println("  go run protocol.go client.go fileservice.go file_client.go upload <filename>   # 上传文件")
		fmt.Println("  go run protocol.go client.go fileservice.go file_client.go download <filename> # 下载文件")  
		fmt.Println("  go run protocol.go client.go fileservice.go file_client.go list                # 列出文件")
		fmt.Println("  go run protocol.go client.go fileservice.go file_client.go delete <filename>   # 删除文件")
		fmt.Println("  go run protocol.go client.go fileservice.go file_client.go demo               # 运行完整演示")
		return
	}

	command := os.Args[1]

	// 连接到服务器
	client := NewClient("localhost:8081")
	if err := client.Connect(); err != nil {
		log.Fatalf("❌ 连接失败: %v", err)
	}
	defer client.Close()

	fmt.Println("✅ 成功连接到文件服务器")

	switch command {
	case "upload":
		if len(os.Args) < 3 {
			fmt.Println("❌ 请指定要上传的文件名")
			return
		}
		uploadFile(client, os.Args[2])
		
	case "download":
		if len(os.Args) < 3 {
			fmt.Println("❌ 请指定要下载的文件名")
			return
		}
		downloadFile(client, os.Args[2])
		
	case "list":
		listFiles(client)
		
	case "delete":
		if len(os.Args) < 3 {
			fmt.Println("❌ 请指定要删除的文件名")
			return
		}
		deleteFile(client, os.Args[2])
		
	case "demo":
		runDemo(client)
		
	default:
		fmt.Printf("❌ 未知命令: %s\n", command)
	}
}

func uploadFile(client *Client, filename string) {
	fmt.Printf("\n📤 上传文件: %s\n", filename)
	
	// 读取本地文件
	content, err := os.ReadFile(filename)
	if err != nil {
		log.Printf("❌ 读取文件失败: %v", err)
		return
	}
	
	// 构建上传请求
	req := UploadRequest{
		Filename: filename,
		Content:  base64.StdEncoding.EncodeToString(content),
	}
	
	// 调用远程上传方法
	result, err := client.Call("FileService.Upload", req)
	if err != nil {
		log.Printf("❌ 上传失败: %v", err)
		return
	}
	
	fmt.Printf("✅ %v\n", result)
}

func downloadFile(client *Client, filename string) {
	fmt.Printf("\n📥 下载文件: %s\n", filename)
	
	req := DownloadRequest{Filename: filename}
	result, err := client.Call("FileService.Download", req)
	if err != nil {
		log.Printf("❌ 下载失败: %v", err)
		return
	}
	
	// 解析响应
	jsonData, _ := json.Marshal(result)
	var resp DownloadResponse
	json.Unmarshal(jsonData, &resp)
	
	// 解码文件内容
	content, err := base64.StdEncoding.DecodeString(resp.Content)
	if err != nil {
		log.Printf("❌ 解码内容失败: %v", err)
		return
	}
	
	// 保存到本地
	localFile := "downloaded_" + resp.Filename
	if err := os.WriteFile(localFile, content, 0644); err != nil {
		log.Printf("❌ 写入文件失败: %v", err)
		return
	}
	
	fmt.Printf("✅ 下载成功: %s (%d 字节) -> %s\n", resp.Filename, resp.Size, localFile)
}

func listFiles(client *Client) {
	fmt.Println("\n📋 服务器文件列表:")
	
	result, err := client.Call("FileService.List", nil)
	if err != nil {
		log.Printf("❌ 获取文件列表失败: %v", err)
		return
	}
	
	// 解析文件列表
	jsonData, _ := json.Marshal(result)
	var files []FileInfo
	json.Unmarshal(jsonData, &files)
	
	if len(files) == 0 {
		fmt.Println("  📁 服务器上没有文件")
		return
	}
	
	for _, file := range files {
		icon := "📄"
		if file.IsDir {
			icon = "📁"
		}
		fmt.Printf("  %s %s (%d 字节) %s\n", 
			icon, file.Name, file.Size, file.ModTime.Format("2006-01-02 15:04:05"))
	}
}

func deleteFile(client *Client, filename string) {
	fmt.Printf("\n🗑️  删除文件: %s\n", filename)
	
	req := DeleteRequest{Filename: filename}
	result, err := client.Call("FileService.Delete", req)
	if err != nil {
		log.Printf("❌ 删除失败: %v", err)
		return
	}
	
	fmt.Printf("✅ %v\n", result)
}

func runDemo(client *Client) {
	fmt.Println("\n🚀 开始完整的文件服务演示...")
	
	// 1. 创建测试文件
	testContent := `这是一个测试文件
用于演示Simple RPC分布式文件服务

功能包括:
- 文件上传
- 文件下载  
- 文件列表
- 文件删除

Simple RPC: 让远程调用像本地函数一样简单！
`
	
	testFile := "rpc_demo.txt"
	if err := os.WriteFile(testFile, []byte(testContent), 0644); err != nil {
		log.Printf("❌ 创建测试文件失败: %v", err)
		return
	}
	fmt.Printf("✅ 创建测试文件: %s\n", testFile)
	
	// 2. 上传文件
	uploadFile(client, testFile)
	
	// 3. 列出文件
	listFiles(client)
	
	// 4. 下载文件
	downloadFile(client, testFile)
	
	// 5. 验证下载的文件
	downloadedFile := "downloaded_" + testFile
	downloadedContent, err := os.ReadFile(downloadedFile)
	if err == nil && string(downloadedContent) == testContent {
		fmt.Println("✅ 文件内容验证成功！上传和下载完全一致")
	}
	
	// 6. 删除远程文件
	deleteFile(client, testFile)
	
	// 7. 再次列出文件，确认删除成功
	fmt.Println("\n📋 删除后的文件列表:")
	listFiles(client)
	
	// 8. 清理本地文件
	os.Remove(testFile)
	os.Remove(downloadedFile)
	
	fmt.Println("\n🎉 分布式文件服务演示完成！")
	fmt.Println("💡 这展示了真实的分布式文件系统核心功能")
}