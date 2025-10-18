// @Copyright  Copyright (c) 2025 YC
// @Author  YC <411249048@qq.com>
// @License MIT
package common

import (
	"context"
	"fmt"
	"sync"

	"github.com/gogf/gf/v2/frame/g"
)

// SSRCPool 基于循环队列实现的SSRC池（高效FIFO）
type SSRCPool struct {
	ctx        context.Context // 全局上下文
	buf        []string        // 固定大小的缓冲区（环形）
	capacity   int             // 缓冲区总容量（固定为10000）
	head       int             // 队首指针（指向第一个元素）
	tail       int             // 队尾指针（指向空闲位置）
	count      int             // 当前元素数量
	mutex      sync.Mutex      // 并发安全锁
	t          int             // 类型标识(0: 实时 1: 回放)
	domain     string          // 域名信息
	domainPart string          // 预处理的域名部分(domain[3:8])
}

// NewSSRCPool 创建新的SSRC池（初始化循环队列）
func NewSSRCPool(ctx context.Context, t int, domain string, capacity int) *SSRCPool {
	buf := make([]string, capacity)
	domainPart := domain[3:8]

	// 初始化缓冲区：预填充0-9999的SSRC
	for i := 0; i < capacity; i++ {
		buf[i] = fmt.Sprintf("%d%s%04d", t, domainPart, i)
	}

	return &SSRCPool{
		ctx:        ctx,
		buf:        buf,
		capacity:   capacity,
		head:       0,        // 初始队首指向第一个元素（0）
		tail:       0,        // 初始队尾指向0（与head相同，通过count判断满状态）
		count:      capacity, // 初始填满10000个元素
		t:          t,
		domain:     domain,
		domainPart: domainPart,
	}
}

// Get 从队首获取SSRC（FIFO）
func (p *SSRCPool) Get() (string, bool) {
	p.mutex.Lock()
	defer p.mutex.Unlock()

	// 队列空则返回失败
	if p.count == 0 {
		g.Log().Error(p.ctx, "ssrc not enough")
		return "", false
	}

	// 从队首取元素
	ssrc := p.buf[p.head]
	// 队首指针后移（循环处理）
	p.head = (p.head + 1) % p.capacity
	p.count--

	g.Log().Info(p.ctx, "get ssrc", ssrc)
	return ssrc, true
}

// Put 将SSRC归还给池（从队尾入队）
func (p *SSRCPool) Put(ssrc string) bool {
	p.mutex.Lock()
	defer p.mutex.Unlock()

	// 队列满则无法入队
	if p.count == p.capacity {
		g.Log().Error(p.ctx, "ssrc buffer is full")
		return false
	}

	// 从队尾入队（此时tail指向空闲位置，合法）
	p.buf[p.tail] = ssrc
	// 队尾指针后移（循环处理）
	p.tail = (p.tail + 1) % p.capacity
	p.count++

	g.Log().Info(p.ctx, "put ssrc", ssrc)
	return true
}

// Available 获取当前可用SSRC数量
func (p *SSRCPool) Available() int {
	p.mutex.Lock()
	defer p.mutex.Unlock()
	return p.count
}

// Used 获取已用SSRC数量
func (p *SSRCPool) Used() int {
	p.mutex.Lock()
	defer p.mutex.Unlock()
	return p.capacity - p.count
}
