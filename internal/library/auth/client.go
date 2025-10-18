// Package auth
// @Copyright  Copyright (c) 2025 YC
// @Author  YC <411249048@qq.com>
// @License MIT
package auth

import (
	"bytes"
	"fmt"
	"io/ioutil"
	"net/http"
	"sort"
	"strings"
)

// 客户端配置
type ClientConfig struct {
	AK      string // Access Key
	SK      string // Secret Key
	BaseURL string
}

// 客户端
type Client struct {
	config ClientConfig
}

// 创建新客户端
func NewClient(ak, sk, baseURL string) *Client {
	return &Client{
		config: ClientConfig{
			AK:      ak,
			SK:      sk,
			BaseURL: baseURL,
		},
	}
}

// 发送请求
func (c *Client) SendRequest(method, path string, headers map[string]string,
	params map[string]string, body []byte) (string, error) {
	// 初始化headers
	if headers == nil {
		headers = make(map[string]string)
	}

	//入参headers为调用层自定义Header
	signatureHeaders := []string{HeaderCaKey, HeaderCaTimestamp, HeaderCaNonce}
	for key, _ := range headers {
		signatureHeaders = append(signatureHeaders, key)
	}

	// 设置必要的Header
	headers[HeaderCaKey] = c.config.AK
	headers[HeaderCaTimestamp] = generateTimestamp()
	headers[HeaderCaNonce] = generateNonce()

	// 计算Content-MD5（如果有Body）
	if len(body) > 0 {
		contentMD5 := calculateContentMD5(body)
		if contentMD5 != "" {
			headers["Content-MD5"] = contentMD5
		}
	}

	// 设置默认的Accept和Content-Type
	if _, ok := headers["Accept"]; !ok {
		headers["Accept"] = "*/*"
	}
	if _, ok := headers["Content-Type"]; !ok && len(body) > 0 {
		headers["Content-Type"] = "application/x-www-form-urlencoded"
	}

	// 去重并排序
	signatureHeadersStr := strings.ToLower(strings.Join(signatureHeaders, ","))
	headers[HeaderCaSignatureHeaders] = signatureHeadersStr
	fmt.Printf("signatureHeadersStr: %s\n", signatureHeadersStr)

	// 准备签名字符串
	signString := prepareSignString(method, path, headers, params, body)
	fmt.Println("签名字符串:")
	fmt.Println(signString)

	// 生成签名
	signature := generateSignature(signString, c.config.SK)
	headers[HeaderCaSignature] = signature

	// 创建HTTP请求
	url := c.config.BaseURL + path
	if len(params) > 0 {
		url += "?" + buildQueryString(params)
	}

	fmt.Printf("url: %s\n", url)

	req, err := http.NewRequest(method, url, bytes.NewBuffer(body))
	if err != nil {
		return "", fmt.Errorf("创建请求失败: %v", err)
	}

	// 设置请求头
	for k, v := range headers {
		req.Header.Set(k, v)
	}

	// 发送请求
	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return "", fmt.Errorf("发送请求失败: %v", err)
	}
	defer resp.Body.Close()

	// 读取响应
	respBody, err := ioutil.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("读取响应失败: %v", err)
	}

	return string(respBody), nil
}

// 构建查询字符串
func buildQueryString(params map[string]string) string {
	if len(params) == 0 {
		return ""
	}

	keys := make([]string, 0, len(params))
	for k := range params {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	var parts []string
	for _, k := range keys {
		parts = append(parts, fmt.Sprintf("%s=%s", k, params[k]))
	}

	return strings.Join(parts, "&")
}
