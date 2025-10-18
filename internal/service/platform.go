// ================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// You can delete these comments if you wish manually maintain this interface file.
// ================================================================================

package service

import (
	"context"
	"gbsgf/internal/model/entity"
	"gbsgf/internal/model/gb"
)

type (
	IPlatform interface {
		// 修改/新增
		Edit(ctx context.Context, in *gb.GbCascadedPlatformEditInput) (err error)
		List(ctx context.Context, in *gb.ListPlatformInput) (list []*gb.GbPlatformModel, totalCount int, err error)
		// 删除
		Delete(ctx context.Context, in *gb.GbPlatformDeleteInput) (err error)
		GetAll(ctx context.Context) (list []*gb.GbPlatformModel, err error)
		GetOneByGbID(ctx context.Context, gbID string) (model *gb.GbPlatformModel, err error)
		GetOneByID(ctx context.Context, id uint64) (model *gb.GbPlatformModel, err error)
	}
	IPlatformCh interface {
		// 新增
		Add(ctx context.Context, in *gb.GbCascadedPlatformChAddInput) (out *gb.GbPlatformChModel, err error)
		List(ctx context.Context, in *gb.ListPlatformChInput) (list []*gb.GbPlatformChModel, totalCount int, err error)
		Delete(ctx context.Context, in *gb.GbPlatformChDeleteInput) (err error)
		GetOneByReportChannelId(ctx context.Context, platId uint64, reportChannel string) (out *gb.GbPlatformLinkedChModel, err error)
		GetReportInfoByPlatID(ctx context.Context, platId uint64) (chList []*entity.PlatChannel, grpList []*gb.PlatGroupReportModel, regionList []*entity.PlatRegion, err error)
	}
)

var (
	localPlatform   IPlatform
	localPlatformCh IPlatformCh
)

func Platform() IPlatform {
	if localPlatform == nil {
		panic("implement not found for interface IPlatform, forgot register?")
	}
	return localPlatform
}

func RegisterPlatform(i IPlatform) {
	localPlatform = i
}

func PlatformCh() IPlatformCh {
	if localPlatformCh == nil {
		panic("implement not found for interface IPlatformCh, forgot register?")
	}
	return localPlatformCh
}

func RegisterPlatformCh(i IPlatformCh) {
	localPlatformCh = i
}
