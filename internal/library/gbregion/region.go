// Package gbregion
// @Copyright  Copyright (c) 2025 YC
// @Author  YC <411249048@qq.com>
// @License MIT
package gbregion

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"strings"
	"sync"
)

// CivilCodePo 对应Java的CivilCodePo类
type CivilCodePo struct {
	Code       string
	Name       string
	ParentCode string
}

// Region 对应Java的Region类
type Region struct {
	Code       string
	Name       string
	ParentCode string
}

// 单例工具类，对应Java的CivilCodeUtil枚举单例
type CivilCodeUtil struct {
	civilCodeMap map[string]*CivilCodePo
	mu           sync.RWMutex
}

var (
	instance *CivilCodeUtil
	once     sync.Once
)

// GetCivilCodeUtil 获取单例实例
func GetCivilCodeUtil() *CivilCodeUtil {
	once.Do(func() {
		instance = &CivilCodeUtil{
			civilCodeMap: make(map[string]*CivilCodePo),
		}
	})
	return instance
}

// Add 批量添加
func (c *CivilCodeUtil) AddList(list []*CivilCodePo) {
	c.mu.Lock()
	defer c.mu.Unlock()
	for _, item := range list {
		c.civilCodeMap[item.Code] = item
	}
}

// Add 添加单个
func (c *CivilCodeUtil) Add(item *CivilCodePo) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.civilCodeMap[item.Code] = item
}

// Get 根据编码获取
func (c *CivilCodeUtil) Get(code string) *CivilCodePo {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.civilCodeMap[code]
}

// GetParentCode 获取父级编码信息
func (c *CivilCodeUtil) GetParentCode(code string) *CivilCodePo {
	if len(code) > 8 {
		return nil
	}

	c.mu.RLock()
	defer c.mu.RUnlock()

	if len(code) == 8 {
		parentCode := code[:6]
		return c.civilCodeMap[parentCode]
	}

	item := c.civilCodeMap[code]
	if item == nil {
		return nil
	}
	if item.ParentCode == "" {
		return nil
	}
	return c.civilCodeMap[item.ParentCode]
}

// GetCivilCodePo 获取编码信息（过滤长编码）
func (c *CivilCodeUtil) GetCivilCodePo(code string) *CivilCodePo {
	if len(code) > 8 {
		return nil
	}
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.civilCodeMap[code]
}

// GetAllParentCode 递归获取所有父级
func (c *CivilCodeUtil) GetAllParentCode(civilCode string) []*CivilCodePo {
	var result []*CivilCodePo
	parent := c.GetParentCode(civilCode)
	if parent != nil {
		result = append(result, parent)
		children := c.GetAllParentCode(parent.Code)
		result = append(result, children...)
	}
	return result
}

// IsEmpty 判断是否为空
func (c *CivilCodeUtil) IsEmpty() bool {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return len(c.civilCodeMap) == 0
}

// Size 获取数据量
func (c *CivilCodeUtil) Size() int {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return len(c.civilCodeMap)
}

// GetAllChild 获取所有子节点
func (c *CivilCodeUtil) GetAllChild(parent string) []*Region {
	var result []*Region
	c.mu.RLock()
	defer c.mu.RUnlock()

	for _, item := range c.civilCodeMap {
		if parent == "" {
			if item.ParentCode == "" {
				result = append(result, &Region{
					Code:       item.Code,
					Name:       item.Name,
					ParentCode: item.ParentCode,
				})
			}
		} else if item.ParentCode == parent {
			result = append(result, &Region{
				Code:       item.Code,
				Name:       item.Name,
				ParentCode: item.ParentCode,
			})
		}
	}
	return result
}

// 解析CSV文件并加载数据
func LoadCivilCodeFile(filePath string) error {
	var inputStream io.ReadCloser
	var err error

	inputStream, err = os.Open(filePath)

	if err != nil || inputStream == nil {
		return fmt.Errorf("文件不存在: %s, 错误: %v", filePath, err)
	}
	defer inputStream.Close()

	scanner := bufio.NewScanner(inputStream)
	scanner.Buffer(make([]byte, 1024*1024), 1024*1024) // 增加缓冲区大小
	index := -1
	util := GetCivilCodeUtil()

	for scanner.Scan() {
		index++
		line := scanner.Text()
		if index == 0 { // 跳过表头
			continue
		}

		// 分割CSV行（简化处理，未处理包含逗号的字段）
		parts := strings.Split(line, ",")
		if len(parts) < 2 {
			fmt.Printf("无效行格式: %s\n", line)
			continue
		}

		// 构建CivilCodePo
		po := &CivilCodePo{
			Code: strings.TrimSpace(parts[0]),
			Name: strings.TrimSpace(parts[1]),
		}
		if len(parts) >= 3 {
			po.ParentCode = strings.TrimSpace(parts[2])
		}

		util.Add(po)
	}

	if err := scanner.Err(); err != nil {
		return fmt.Errorf("读取文件错误: %v", err)
	}

	return nil
}

func LoadRegionConfig() error {
	path := "manifest/config/civilCode.csv"
	err := LoadCivilCodeFile(path)
	if err != nil {
		return fmt.Errorf("[行政区划] 文件加载失败: %v\n", err)
	}
	util := GetCivilCodeUtil()
	if util.IsEmpty() {
		return fmt.Errorf("[行政区划] 文件内容为空，可能造成目录刷新结果不完整")
	} else {
		fmt.Printf("[行政区划] 加载成功，共加载数据%d条\n", util.Size())
	}
	return nil
}
