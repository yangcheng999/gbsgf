package system

import (
	"context"
	"gbsgf/api/system/config"
	"gbsgf/internal/consts"
	"gbsgf/internal/model/form"
)

var (
	Config = cConfig{}
)

type cConfig struct{}

// 获取指定分组的配置
func (c *cConfig) GetConfig(ctx context.Context, req *config.GetReq) (res *config.GetRes, err error) {
	//TODO:
	return
}

// 更新指定分组的配置
func (c *cConfig) UpdateConfig(ctx context.Context, req *config.UpdateReq) (res *config.UpdateRes, err error) {
	//TODO:
	return
}

// TypeSelect 数据类型选项
func (c *cConfig) TypeSelect(_ context.Context, _ *config.TypeSelectReq) (res config.TypeSelectRes, err error) {
	for _, v := range consts.ConfigTypes {
		res = append(res, form.Select{
			Value: v,
			Name:  v,
			Label: v,
		})
	}
	return
}
