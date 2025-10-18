package config

import (
	"gbsgf/internal/model/form"
	"gbsgf/internal/model/system"

	"github.com/gogf/gf/v2/frame/g"
)

// 获取指定分组的配置
type GetReq struct {
	g.Meta `path:"/config/get" method:"get" tags:"配置" summary:"获取指定分组的配置"`
	system.GetConfigInput
}

type GetRes struct {
	*system.GetConfigModel
}

// 获取指定分组的配置
type UpdateReq struct {
	g.Meta `path:"/config/update" method:"post" tags:"配置" summary:"获取指定分组的配置"`
	system.UpdateConfigInput
}

type UpdateRes struct {
}

// 数据类型选项
type TypeSelectReq struct {
	g.Meta `path:"/config/typeSelect" method:"get" tags:"配置" summary:"数据类型选项"`
}

type TypeSelectRes []form.Select
