// 文件服务客户端示例
package main

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"log"
	"os"
	
	rpc "simple-rpc"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Usage:")
		fmt.Println("  go run main.go upload <filename>")
		fmt.Println("  go run main.go download <filename>")
		fmt.Println("  go run main.go list")
		fmt.Println("  go run main.go delete <filename>")
		fmt.Println("  go run main.go ping")
		return
	}

	command := os.Args[1]
	
	// 创建客户端并连接
	client := rpc.NewClient("localhost:8080")
	if err := client.Connect(); err != nil {
		log.Fatalf("Connect: %v", err)
	}
	defer client.Close()

	switch command {
	case "upload":
		if len(os.Args) < 3 {
			log.Fatal("Usage: upload <filename>")
		}
		filename := os.Args[2]
		
		// 读取本地文件
		content, err := os.ReadFile(filename)
		if err != nil {
			log.Fatalf("Read file: %v", err)
		}
		
		// 上传文件
		req := rpc.UploadRequest{
			Filename: filename,
			Content:  base64.StdEncoding.EncodeToString(content),
		}
		
		result, err := client.Call("FileService.Upload", req)
		if err != nil {
			log.Fatalf("Upload: %v", err)
		}
		
		fmt.Println(result)
		
	case "download":
		if len(os.Args) < 3 {
			log.Fatal("Usage: download <filename>")
		}
		filename := os.Args[2]
		
		req := rpc.DownloadRequest{Filename: filename}
		result, err := client.Call("FileService.Download", req)
		if err != nil {
			log.Fatalf("Download: %v", err)
		}
		
		// 解析响应
		jsonData, _ := json.Marshal(result)
		var resp rpc.DownloadResponse
		json.Unmarshal(jsonData, &resp)
		
		// 解码文件内容
		content, err := base64.StdEncoding.DecodeString(resp.Content)
		if err != nil {
			log.Fatalf("Decode content: %v", err)
		}
		
		// 保存到本地
		localFile := "downloaded_" + resp.Filename
		if err := os.WriteFile(localFile, content, 0644); err != nil {
			log.Fatalf("Write file: %v", err)
		}
		
		fmt.Printf("Downloaded %s (%d bytes) to %s\n", resp.Filename, resp.Size, localFile)
		
	case "list":
		result, err := client.Call("FileService.List", nil)
		if err != nil {
			log.Fatalf("List: %v", err)
		}
		
		// 格式化输出
		jsonData, _ := json.Marshal(result)
		var files []rpc.FileInfo
		json.Unmarshal(jsonData, &files)
		
		fmt.Println("Files on server:")
		for _, file := range files {
			fmt.Printf("  %s (%d bytes) %s\n", file.Name, file.Size, file.ModTime.Format("2006-01-02 15:04:05"))
		}
		
	case "delete":
		if len(os.Args) < 3 {
			log.Fatal("Usage: delete <filename>")
		}
		filename := os.Args[2]
		
		req := rpc.DeleteRequest{Filename: filename}
		result, err := client.Call("FileService.Delete", req)
		if err != nil {
			log.Fatalf("Delete: %v", err)
		}
		
		fmt.Println(result)
		
	case "ping":
		result, err := client.Call("ping", nil)
		if err != nil {
			log.Fatalf("Ping: %v", err)
		}
		
		fmt.Println("Server response:", result)
		
	default:
		fmt.Printf("Unknown command: %s\n", command)
	}
}