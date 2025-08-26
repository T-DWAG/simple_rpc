// Web网关启动程序
package main

import (
	"log"
	"os"
	"os/signal"
	"syscall"
)

func main() {
	// 创建Web网关
	gateway := NewWebGateway("localhost:8091", ":8082")
	
	// 优雅关闭处理
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
	
	// 启动Web服务器
	go func() {
		if err := gateway.Start(); err != nil {
			log.Printf("Web gateway error: %v", err)
		}
	}()
	
	// 等待关闭信号
	<-sigChan
	log.Println("Shutting down web gateway...")
}