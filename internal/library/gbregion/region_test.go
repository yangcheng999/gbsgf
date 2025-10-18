// Package gbregion_test
// @Copyright  Copyright (c) 2025 YC
// @Author  YC <411249048@qq.com>
// @License MIT
package gbregion_test

import (
	"fmt"
	"gbsgf/internal/library/gbregion"
	"testing"
)

func Test_Region(t *testing.T) {
	// 示例用法
	path := "/Users/liuhuan/Desktop/develop/gbs/manifest/config/civilCode.csv"
	err := gbregion.LoadCivilCodeFile(path)
	if err != nil {
		fmt.Printf("[行政区划] 文件加载失败: %v\n", err)
		return
	}
	util := gbregion.GetCivilCodeUtil()
	if util.IsEmpty() {
		fmt.Println("[行政区划] 文件内容为空，可能造成目录刷新结果不完整")
	} else {
		fmt.Printf("[行政区划] 加载成功，共加载数据%d条\n", util.Size())
	}
	// 示例：获取北京市的子节点
	children := util.GetAllChild("1101")
	fmt.Println("北京市 市辖区 的子节点:")
	for _, child := range children {
		fmt.Printf("%s: %s (父级: %s)\n", child.Code, child.Name, child.ParentCode)
	}
}
