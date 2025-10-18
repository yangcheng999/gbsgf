// Package auth
// @Copyright  Copyright (c) 2025 YC
// @Author  YC <411249048@qq.com>
// @License MIT
package auth

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"sync"
	"time"
)

// 服务端配置
type ServerConfig struct {
	// 存储AK到SK的映射
	AKToSK map[string]string
	// 允许的时间戳偏差（毫秒）
	TimestampMaxDiff int64
	// 存储已使用的Nonce，用于防重放
	UsedNonces map[string]bool
	// 用于保护UsedNonces的互斥锁
	mu sync.Mutex
}

// 服务端
type Server struct {
	config     ServerConfig
	httpServer *http.Server
	wg         sync.WaitGroup
}

// 创建新服务端
func NewServer(akToSK map[string]string, timestampMaxDiff int64) *Server {
	return &Server{
		config: ServerConfig{
			AKToSK:           akToSK,
			TimestampMaxDiff: timestampMaxDiff,
			UsedNonces:       make(map[string]bool),
		},
		httpServer: &http.Server{},
	}
}

// 验证签名中间件
func (s *Server) AuthMiddleware(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// 1. 检查必要的Header
		requiredHeaders := []string{HeaderCaKey, HeaderCaSignature,
			HeaderCaSignatureHeaders, HeaderCaTimestamp, HeaderCaNonce}
		for _, h := range requiredHeaders {
			if r.Header.Get(h) == "" {
				http.Error(w, fmt.Sprintf("缺少必要的Header: %s", h), http.StatusUnauthorized)
				return
			}
		}

		// 2. 验证时间戳（防重放）
		// 需要NTP较时统一时间，暂时不做处理
		// timestampStr := r.Header.Get(HeaderCaTimestamp)
		// var timestamp int64
		// if _, err := fmt.Sscanf(timestampStr, "%d", &timestamp); err != nil {
		// 	http.Error(w, "无效的时间戳格式", http.StatusUnauthorized)
		// 	return
		// }
		// now := time.Now().UnixMilli()
		// if timestamp < now-s.config.TimestampMaxDiff || timestamp > now+s.config.TimestampMaxDiff {
		// 	http.Error(w, "时间戳超出允许的偏差范围", http.StatusUnauthorized)
		// 	return
		// }

		// 3. 验证Nonce（防重放）
		nonce := r.Header.Get(HeaderCaNonce)
		s.config.mu.Lock()
		if s.config.UsedNonces[nonce] {
			s.config.mu.Unlock()
			http.Error(w, "Nonce已被使用", http.StatusUnauthorized)
			return
		}
		s.config.UsedNonces[nonce] = true
		s.config.mu.Unlock()

		// 清理过期的Nonce
		s.wg.Add(1)
		go func() {
			//TODO：外部控制退出
			defer s.wg.Done()
			time.Sleep(time.Duration(s.config.TimestampMaxDiff) * time.Millisecond)
			s.config.mu.Lock()
			delete(s.config.UsedNonces, nonce)
			s.config.mu.Unlock()
		}()

		// 4. 获取SK
		ak := r.Header.Get(HeaderCaKey)
		sk, exists := s.config.AKToSK[ak]
		if !exists {
			http.Error(w, "无效的AK", http.StatusUnauthorized)
			return
		}

		// 5. 读取Body
		body, err := io.ReadAll(r.Body)
		if err != nil {
			http.Error(w, "读取请求体失败", http.StatusInternalServerError)
			return
		}

		if len(body) > 0 {
			headerContentMd5 := r.Header.Get("Content-MD5")
			calcContentMD5 := calculateContentMD5(body)
			if headerContentMd5 != calcContentMD5 {
				http.Error(w, "校验消息体MD5失败", http.StatusInternalServerError)
				http.Error(w, fmt.Sprintf("消息体MD5失败，期望: %s, 实际: %s",
					headerContentMd5, calcContentMD5), http.StatusUnauthorized)
				return
			}
		}

		// 6. 解析参数（Query + Form）
		params := make(map[string]string)

		// 解析Query参数
		queryParams := r.URL.Query()
		for k, v := range queryParams {
			if len(v) > 0 {
				params[k] = v[0]
			} else {
				params[k] = ""
			}
		}

		fmt.Printf("AuthMiddleware queryParams: %v\n", queryParams)
		fmt.Printf("AuthMiddleware params: %v\n", params)

		// 7. 准备签名验证所需的Headers
		headers := make(map[string]string)
		for k, v := range r.Header {
			if len(v) > 0 {
				headers[k] = v[0]
			}
		}

		// 8. 准备签名字符串
		signString := prepareSignString(r.Method, r.URL.Path, headers, params, body)
		fmt.Println("服务端验证签名字符串:")
		fmt.Println(signString)

		// 9. 生成签名并验证
		expectedSignature := generateSignature(signString, sk)
		requestSignature := r.Header.Get(HeaderCaSignature)

		if expectedSignature != requestSignature {
			http.Error(w, fmt.Sprintf("签名验证失败，期望: %s, 实际: %s",
				expectedSignature, requestSignature), http.StatusUnauthorized)
			return
		}

		// 签名验证通过，继续处理请求
		next.ServeHTTP(w, r)
	}
}

// 示例处理函数
func (s *Server) ExampleHandler(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	w.Write([]byte("请求成功，签名验证通过！"))
}

// 启动服务器
func (s *Server) Start(addr string) error {
	// 设置路由
	mux := http.NewServeMux()
	mux.HandleFunc("/api/example", s.AuthMiddleware(s.ExampleHandler))
	s.httpServer.Addr = addr
	s.httpServer.Handler = mux

	// 启动HTTP服务
	fmt.Printf("服务器启动，监听地址: %s\n", addr)
	go func() {
		if err := s.httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			fmt.Printf("HTTP服务异常退出: %v\n", err)
		}
	}()

	return nil
}

// 主动关闭服务器
func (s *Server) Stop() error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := s.httpServer.Shutdown(ctx); err != nil {
		return fmt.Errorf("服务器关闭失败: %v", err)
	}

	// 等待所有goroutine完成
	s.wg.Wait()
	fmt.Println("服务器已优雅关闭")
	return nil
}
