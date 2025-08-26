// 负载均衡器启动程序
package main

import (
	"log"
	"os"
	"os/signal"
	"syscall"
)

func main() {
	// 创建负载均衡器
	registryAddr := "localhost:9000"
	httpPort := ":8084"
	
	balancer := NewLoadBalancer(registryAddr, httpPort)
	
	// 优雅关闭处理
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
	
	// 启动负载均衡器
	go func() {
		if err := balancer.Start(); err != nil {
			log.Printf("Load balancer error: %v", err)
		}
	}()
	
	// 等待关闭信号
	<-sigChan
	log.Println("Shutting down load balancer...")
}