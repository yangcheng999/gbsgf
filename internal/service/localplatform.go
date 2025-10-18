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
	IPlatChannel interface {
		BindGroup(ctx context.Context, in *gb.PlatChannelBindGroupInput) (model *gb.PlatChannelModel, err error)
		BindRegion(ctx context.Context, in *gb.PlatChannelBindRegionInput) (model *gb.PlatChannelModel, err error)
		UnBindRegion(ctx context.Context, in *gb.PlatChannelUnbindInput) (err error)
		UnBindGroup(ctx context.Context, in *gb.PlatChannelUnbindInput) (err error)
		// DeletePlatChannel 删除自定义通道
		DeletePlatChannel(ctx context.Context, in *gb.PlatChannelDeleteInput) (err error)
	}
	IPlatGroup interface {
		// QueryPlatGroup 查询业务分组信息（包含子分组）
		QueryPlatGroup(ctx context.Context, in *gb.PlatGroupReqInput) (out *gb.PlatGroupOutput, err error)
		// EditPlatGroup 新增业务分组
		AddPlatGroup(ctx context.Context, in *gb.PlatGroupAddInput) (model *gb.PlatGroupModel, err error)
		// DeletePlatGroup 删除业务分组
		DeletePlatGroup(ctx context.Context, in *gb.PlatGroupDeleteInput) (err error)
	}
	IPlatRegion interface {
		// QueryPlatRegion 查询行政区划信息（包含子区划）
		QueryPlatRegion(ctx context.Context, in *gb.PlatRegionReqInput) (out *gb.PlatRegionOutput, err error)
		// AddPlatRegion 新增行政区划
		AddPlatRegion(ctx context.Context, in *gb.PlatRegionAddInput) (model *gb.PlatRegionModel, err error)
		// DeletePlatRegion 删除行政区划
		DeletePlatRegion(ctx context.Context, in *gb.PlatRegionDeleteInput) (err error)
		ConfList(ctx context.Context, in *gb.ConfSubRegionReqInput) (list []*gb.ConfRegionModel, err error)
	}
)

var (
	localPlatChannel IPlatChannel
	localPlatGroup   IPlatGroup
	localPlatRegion  IPlatRegion
)

func PlatChannel() IPlatChannel {
	if localPlatChannel == nil {
		panic("implement not found for interface IPlatChannel, forgot register?")
	}
	return localPlatChannel
}

func RegisterPlatChannel(i IPlatChannel) {
	localPlatChannel = i
}

func PlatGroup() IPlatGroup {
	if localPlatGroup == nil {
		panic("implement not found for interface IPlatGroup, forgot register?")
	}
	return localPlatGroup
}

func RegisterPlatGroup(i IPlatGroup) {
	localPlatGroup = i
}

func PlatRegion() IPlatRegion {
	if localPlatRegion == nil {
		panic("implement not found for interface IPlatRegion, forgot register?")
	}
	return localPlatRegion
}

func RegisterPlatRegion(i IPlatRegion) {
	localPlatRegion = i
}
