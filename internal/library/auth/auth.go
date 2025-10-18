// Package auth
// @Copyright  Copyright (c) 2025 YC
// @Author  YC <411249048@qq.com>
// @License MIT
package auth

import (
	"crypto/hmac"
	"crypto/md5"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"sort"
	"strings"
	"time"
)

// 常量定义
const (
	HeaderCaKey              = "X-Ca-Key"
	HeaderCaSignature        = "X-Ca-Signature"
	HeaderCaSignatureHeaders = "X-Ca-Signature-Headers"
	HeaderCaTimestamp        = "X-Ca-Timestamp"
	HeaderCaNonce            = "X-Ca-Nonce"
)

// 生成32位随机Nonce
func generateNonce() string {
	b := make([]byte, 16)
	_, err := rand.Read(b)
	if err != nil {
		panic(err)
	}
	return hex.EncodeToString(b)
}

// 生成当前时间戳（毫秒）
func generateTimestamp() string {
	return fmt.Sprintf("%d", time.Now().UnixMilli())
}

// 计算Body的MD5并Base64编码
func calculateContentMD5(body []byte) string {
	if len(body) == 0 {
		return ""
	}

	h := md5.New()
	h.Write(body)
	return base64.StdEncoding.EncodeToString(h.Sum(nil))
}

// 生成签名
func generateSignature(signString, secret string) string {
	// 指定 HMAC 使用 SHA256 算法
	h := hmac.New(sha256.New, []byte(secret))
	h.Write([]byte(signString))
	return base64.StdEncoding.EncodeToString(h.Sum(nil))
}

// 准备参与签名的Headers字符串
func prepareHeadersString(headers map[string]string, signatureHeaders []string) string {
	//签名头部组装格式为%s:%s\n
	var headerStrs []string
	for _, key := range signatureHeaders {
		value := strings.TrimSpace(headers[key]) //首尾空格删除
		fmt.Printf("key:%s value:%s\n", key, value)
		headerStrs = append(headerStrs, fmt.Sprintf("%s:%s", key, value))
	}

	return strings.Join(headerStrs, "\n")
}

// 准备URL字符串（path + query + form参数）
func prepareUrlString(path string, params map[string]string) string {
	if len(params) == 0 {
		return path
	}

	// 提取并排序参数键
	keys := make([]string, 0, len(params))
	for k := range params {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	// 拼接参数
	var paramStrs []string
	for _, k := range keys {
		v := params[k]
		if v == "" {
			paramStrs = append(paramStrs, k)
		} else {
			paramStrs = append(paramStrs, fmt.Sprintf("%s=%s", k, v))
		}
	}

	return fmt.Sprintf("%s?%s", path, strings.Join(paramStrs, "&"))
}

// 准备签名字符串
func prepareSignString(method, path string, headers map[string]string,
	params map[string]string, body []byte) string {
	var parts []string
	fmt.Printf("prepareSignString headers:%v\n", headers)
	// 添加HTTP方法
	parts = append(parts, strings.ToUpper(method))

	//将总的头部Key全部转成小写, 有的客户端会将用户自定义头部转换大小写
	//用户自定义有可能和规定的大小写也不一致
	lowerKeyHeaders := make(map[string]string)
	for key, val := range headers {
		lowerKey := strings.ToLower(key)
		lowerKeyHeaders[lowerKey] = val
	}

	// 添加特殊Header（Accept, Content-MD5, Content-Type, Date）
	// 如果存在的话，这几个头部仅添加值
	specialHeaders := []string{"Accept", "Content-MD5", "Content-Type", "Date"}
	for _, h := range specialHeaders {
		fmt.Printf("specialHeaders h:%s\n", h)
		lowerH := strings.ToLower(h)
		val, ok := lowerKeyHeaders[lowerH]
		if ok {
			fmt.Printf("specialHeaders h:%s, val:%s\n", lowerH, val)
			parts = append(parts, val)
		}
	}

	// 添加参与签名的Headers
	if sigHeaders, ok := headers[HeaderCaSignatureHeaders]; ok {
		//根据用户设定的参数，处理签名的头部信息，外面已经处理成小写了
		signatureHeaders := strings.Split(sigHeaders, ",")
		sigHeadersStr := prepareHeadersString(lowerKeyHeaders, signatureHeaders)
		fmt.Printf("sigHeadersStr:%s\n", sigHeadersStr)
		parts = append(parts, sigHeadersStr)
	}

	// 添加URL
	urlStr := prepareUrlString(path, params)
	parts = append(parts, urlStr)

	fmt.Printf("prepareSignString parts:%v\n", parts)
	// 用换行符连接所有部分
	return strings.Join(parts, "\n")
}
