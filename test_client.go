// 客户端测试程序
package main

import (
	"fmt"
	"log"
	"os"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("=== Simple RPC 客户端测试 ===")
		fmt.Println("用法:")
		fmt.Println("  go run protocol.go client.go test_client.go ping    # 测试ping")  
		fmt.Println("  go run protocol.go client.go test_client.go echo    # 测试echo")
		fmt.Println("  go run protocol.go client.go test_client.go add     # 测试数学运算")
		fmt.Println("  go run protocol.go client.go test_client.go all     # 运行所有测试")
		return
	}

	command := os.Args[1]

	// 连接到服务器
	client := NewClient("localhost:8081")  // 注意端口改为8081
	if err := client.Connect(); err != nil {
		log.Fatalf("❌ 连接失败: %v", err)
	}
	defer client.Close()

	fmt.Println("✅ 成功连接到RPC服务器 localhost:8081")

	switch command {
	case "ping":
		testPing(client)
	case "echo":
		testEcho(client)
	case "add":
		testAdd(client)
	case "all":
		testPing(client)
		testEcho(client) 
		testAdd(client)
		fmt.Println("\n🎉 所有基础测试通过！")
	default:
		fmt.Printf("❌ 未知命令: %s\n", command)
	}
}

func testPing(client *Client) {
	fmt.Println("\n🔄 测试 ping 方法...")
	result, err := client.Call("ping", nil)
	if err != nil {
		log.Printf("❌ Ping 失败: %v", err)
		return
	}
	fmt.Printf("✅ Ping 成功: %v\n", result)
}

func testEcho(client *Client) {
	fmt.Println("\n🔄 测试 echo 方法...")
	message := "Hello Simple RPC!"
	result, err := client.Call("echo", message)
	if err != nil {
		log.Printf("❌ Echo 失败: %v", err)
		return
	}
	fmt.Printf("✅ Echo 成功: 发送 '%s' -> 接收 '%v'\n", message, result)
}

func testAdd(client *Client) {
	fmt.Println("\n🔄 测试 add 方法...")
	params := map[string]interface{}{
		"a": 15.5,
		"b": 24.5,
	}
	result, err := client.Call("add", params)
	if err != nil {
		log.Printf("❌ Add 失败: %v", err) 
		return
	}
	fmt.Printf("✅ Add 成功: %.1f + %.1f = %.1f\n", params["a"], params["b"], result)
}