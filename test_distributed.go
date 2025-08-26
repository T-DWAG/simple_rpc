// 分布式系统测试程序
package main

import (
	"encoding/base64"
	"fmt"
	"log"
	"os"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("使用方法: go run *.go test_distributed <test_name>")
		fmt.Println("测试:")
		fmt.Println("  distribute_files  - 测试文件分布到不同节点")
		fmt.Println("  test_failover    - 测试故障转移")
		fmt.Println("  show_cluster     - 显示集群状态")
		return
	}
	
	testName := os.Args[1]
	
	switch testName {
	case "distribute_files":
		testDistributeFiles()
	case "test_failover":
		testFailover()
	case "show_cluster":
		showClusterStatus()
	default:
		fmt.Printf("未知测试: %s\n", testName)
	}
}

// testDistributeFiles 测试文件分布到不同节点
func testDistributeFiles() {
	fmt.Println("🌐 测试分布式文件存储...")
	
	// 定义节点信息
	nodes := []struct{
		name string
		addr string
		file string
		content string
	}{
		{"北京节点", "localhost:8091", "beijing_data.txt", "这是北京节点的数据"},
		{"上海节点", "localhost:8092", "shanghai_data.txt", "这是上海节点的数据"},
		{"广州节点", "localhost:8093", "guangzhou_data.txt", "这是广州节点的数据"},
	}
	
	// 向每个节点上传不同的文件
	for _, node := range nodes {
		fmt.Printf("\n📤 向%s上传文件...\n", node.name)
		
		client := NewClient(node.addr)
		if err := client.Connect(); err != nil {
			log.Printf("❌ 连接%s失败: %v", node.name, err)
			continue
		}
		defer client.Close()
		
		// 上传文件
		req := UploadRequest{
			Filename: node.file,
			Content:  base64.StdEncoding.EncodeToString([]byte(node.content)),
		}
		
		result, err := client.Call("FileService.Upload", req)
		if err != nil {
			log.Printf("❌ 上传到%s失败: %v", node.name, err)
			continue
		}
		
		fmt.Printf("✅ %s: %v\n", node.name, result)
	}
	
	fmt.Println("\n📋 检查每个节点的文件...")
	
	// 检查每个节点的文件
	for _, node := range nodes {
		fmt.Printf("\n📁 %s的文件列表:\n", node.name)
		
		client := NewClient(node.addr)
		if err := client.Connect(); err != nil {
			log.Printf("❌ 连接%s失败: %v", node.name, err)
			continue
		}
		defer client.Close()
		
		result, err := client.Call("FileService.List", nil)
		if err != nil {
			log.Printf("❌ 获取%s文件列表失败: %v", node.name, err)
			continue
		}
		
		// 简单显示结果
		if fileList, ok := result.([]interface{}); ok {
			for _, file := range fileList {
				fmt.Printf("  📄 %v\n", file)
			}
		} else {
			fmt.Printf("  📄 %v\n", result)
		}
	}
	
	fmt.Println("\n🎉 分布式文件存储测试完成!")
	fmt.Println("💡 每个节点都有自己独立的文件存储")
}

// testFailover 测试故障转移 (模拟)
func testFailover() {
	fmt.Println("⚡ 测试故障转移...")
	fmt.Println("💡 要完整测试故障转移，请手动关闭一个节点进程")
	fmt.Println("   然后观察注册中心和负载均衡器的行为")
}

// showClusterStatus 显示集群状态
func showClusterStatus() {
	fmt.Println("📊 分布式集群状态:")
	fmt.Println("🔍 服务注册中心: http://localhost:9000")
	fmt.Println("⚖️ 负载均衡器: http://localhost:8084") 
	fmt.Println("🏢 存储节点:")
	fmt.Println("   • 北京节点: localhost:8091")
	fmt.Println("   • 上海节点: localhost:8092")
	fmt.Println("   • 广州节点: localhost:8093")
}