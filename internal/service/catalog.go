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
	ICatalog interface {
		// 初始化查询目录
		InitQuery(ctx context.Context, in *gb.CatalogInput) (catalog *gb.CatalogOutput, err error)
		// 目录下面的子设备查询
		CatalogDevItemQuery(ctx context.Context, in *gb.CatalogSubItemInput) (subItemOut *gb.CatalogSubItemOutput, err error)
		// 设备的子设备查询
		DevSubItemQuery(ctx context.Context, in *gb.DevSubItemInput) (devList []*gb.DevItemModel, err error)
	}
)

var (
	localCatalog ICatalog
)

func Catalog() ICatalog {
	if localCatalog == nil {
		panic("implement not found for interface ICatalog, forgot register?")
	}
	return localCatalog
}

func RegisterCatalog(i ICatalog) {
	localCatalog = i
}
