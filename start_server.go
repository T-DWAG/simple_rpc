// 单独的服务器启动程序
package main

import (
	"log"
	"os"
	"os/signal"
	"syscall"
)

func main() {
	// 创建服务器
	server := NewServer(":8081")
	
	// 创建文件服务
	fileService := NewFileService("./files")
	
	// 注册服务
	if err := server.RegisterService("FileService", fileService); err != nil {
		log.Fatalf("Register service: %v", err)
	}
	
	// 注册基础方法
	server.Register("ping", func(params interface{}) (interface{}, error) {
		return "pong", nil
	})
	
	server.Register("echo", func(params interface{}) (interface{}, error) {
		return params, nil
	})
	
	server.Register("add", func(params interface{}) (interface{}, error) {
		data := params.(map[string]interface{})
		a := data["a"].(float64)
		b := data["b"].(float64)
		return a + b, nil
	})
	
	// 优雅关闭处理
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
	
	go func() {
		log.Println("RPC server starting on :8081")
		log.Println("Available methods: ping, echo, add, FileService.Upload, FileService.Download, FileService.List, FileService.Delete")
		if err := server.Start(); err != nil {
			log.Printf("Server error: %v", err)
		}
	}()
	
	<-sigChan
	log.Println("Shutting down server...")
	server.Stop()
}