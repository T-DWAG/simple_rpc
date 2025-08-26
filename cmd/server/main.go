// 文件服务器启动程序
package main

import (
	"log"
	"os"
	"os/signal"
	"syscall"
	
	rpc "simple-rpc"
)

func main() {
	// 创建服务器
	server := rpc.NewServer(":8080")
	
	// 创建文件服务
	fileService := rpc.NewFileService("./files")
	
	// 注册服务
	if err := server.RegisterService("FileService", fileService); err != nil {
		log.Fatalf("Register service: %v", err)
	}
	
	// 也可以手动注册特定方法
	server.Register("ping", func(params interface{}) (interface{}, error) {
		return "pong", nil
	})
	
	// 处理优雅关闭
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
	
	// 启动服务器（在goroutine中）
	go func() {
		if err := server.Start(); err != nil {
			log.Printf("Server error: %v", err)
		}
	}()
	
	// 等待关闭信号
	<-sigChan
	log.Println("Shutting down server...")
	server.Stop()
}