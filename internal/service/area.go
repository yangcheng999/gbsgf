// ================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// You can delete these comments if you wish manually maintain this interface file.
// ================================================================================

package service

import (
	"context"
	"gbsgf/internal/model/gb"
)

type (
	IArea interface {
		// Area 查询区域信息（包含自区域和子设备）
		QueryArea(ctx context.Context, in *gb.AreaReqInput) (out *gb.AreaOutput, err error)
		// Edit 修改/新增区域
		Edit(ctx context.Context, in *gb.AreaEditInput) (model *gb.AreaModel, err error)
		// 删除区域
		Delete(ctx context.Context, in *gb.AreaDeleteInput) (err error)
	}
)

var (
	localArea IArea
)

func Area() IArea {
	if localArea == nil {
		panic("implement not found for interface IArea, forgot register?")
	}
	return localArea
}

func RegisterArea(i IArea) {
	localArea = i
}
