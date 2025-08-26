// 服务注册中心启动程序
package main

import (
	"log"
	"os"
	"os/signal"
	"syscall"
)

func main() {
	// 创建服务注册中心
	registry := NewServiceRegistry(":9000")
	
	// 优雅关闭处理
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
	
	// 启动注册中心
	go func() {
		if err := registry.Start(); err != nil {
			log.Printf("Registry error: %v", err)
		}
	}()
	
	// 等待关闭信号
	<-sigChan
	log.Println("Shutting down service registry...")
}