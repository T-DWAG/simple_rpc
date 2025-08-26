// Simple RPC 测试程序
package main

import (
	"fmt"
	"log"
	"os"
	"time"
)

func runServer() {
	server := NewServer(":8080")
	
	// 注册简单的测试方法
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
	
	log.Println("Starting RPC server on :8080")
	server.Start()
}

func runClient() {
	// 等待服务器启动
	time.Sleep(1 * time.Second)
	
	client := NewClient("localhost:8080")
	if err := client.Connect(); err != nil {
		log.Fatalf("Connect: %v", err)
	}
	defer client.Close()
	
	// 测试ping
	fmt.Println("Testing ping...")
	result, err := client.Call("ping", nil)
	if err != nil {
		log.Printf("Ping error: %v", err)
	} else {
		fmt.Printf("Ping result: %v\n", result)
	}
	
	// 测试echo
	fmt.Println("Testing echo...")
	result, err = client.Call("echo", "Hello RPC!")
	if err != nil {
		log.Printf("Echo error: %v", err)
	} else {
		fmt.Printf("Echo result: %v\n", result)
	}
	
	// 测试add
	fmt.Println("Testing add...")
	params := map[string]interface{}{"a": 10.0, "b": 5.0}
	result, err = client.Call("add", params)
	if err != nil {
		log.Printf("Add error: %v", err)
	} else {
		fmt.Printf("Add result: %v\n", result)
	}
	
	fmt.Println("All tests completed!")
}

func main() {
	if len(os.Args) > 1 && os.Args[1] == "client" {
		runClient()
	} else {
		runServer()
	}
}