// Package auth
// @Copyright  Copyright (c) 2025 YC
// @Author  YC <411249048@qq.com>
// @License MIT
package auth_test

import (
	"context"
	"fmt"
	"gbsgf/internal/library/auth"
	"testing"
	"time"
)

func Test_Auth(t *testing.T) {
	// 配置AK/SK
	ak := "test-access-key"
	sk := "test-secret-key"
	akToSK := map[string]string{
		ak: sk,
	}

	// 启动服务器
	server := auth.NewServer(akToSK, 30000) // 允许30秒的时间偏差
	if err := server.Start(":8080"); err != nil && err != context.Canceled {
		fmt.Printf("服务器启动失败: %v\n", err)
		return
	}

	// 等待服务器启动
	time.Sleep(1 * time.Second)

	// 创建客户端并发送请求
	client := auth.NewClient(ak, sk, "http://localhost:8080")

	// 设置请求参数
	method := "POST"
	path := "/api/example"
	headers := map[string]string{
		"Header-A": "A",
		"Header-B": "B",
	}
	params := map[string]string{
		"qa":     "a",
		"qb":     "B",
		"a-body": "a",
		"x-body": "x",
	}
	body := []byte("这是请求体内容")

	// 发送请求
	response, err := client.SendRequest(method, path, headers, params, body)
	if err != nil {
		fmt.Printf("请求失败: %v\n", err)
	} else {
		fmt.Printf("服务器响应: %s\n", response)
	}

	server.Stop()
	fmt.Println("程序已退出")
}
