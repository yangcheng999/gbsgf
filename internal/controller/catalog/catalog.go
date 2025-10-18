package catalog

import (
	"context"
	apictg "gbsgf/api/catalog"
	"gbsgf/internal/service"
)

var (
	GbCatalog = gbCatalog{}
)

type gbCatalog struct{}

// 初始查询
func (c *gbCatalog) InitQuery(ctx context.Context, req *apictg.InitQueryReq) (res *apictg.InitQueryRes, err error) {
	out, err := service.Catalog().InitQuery(ctx, &req.CatalogInput)
	if err != nil {
		return
	}

	res = new(apictg.InitQueryRes)
	res.CatalogOut = out
	return
}

// 目录子项目查询
func (c *gbCatalog) CatalogSubItem(ctx context.Context, req *apictg.CatalogSubItemQueryReq) (res *apictg.CtgDevSubItemQueryRes, err error) {
	subItemOut, err := service.Catalog().CatalogDevItemQuery(ctx, &req.CatalogSubItemInput)
	if err != nil {
		return
	}

	res = new(apictg.CtgDevSubItemQueryRes)
	res.SubItemOut = subItemOut
	return
}

// 设备子设备查询
func (c *gbCatalog) DevSubItem(ctx context.Context, req *apictg.DevSubItemQueryReq) (res *apictg.DevSubItemQueryRes, err error) {
	devList, err := service.Catalog().DevSubItemQuery(ctx, &req.DevSubItemInput)
	if err != nil {
		return
	}

	res = new(apictg.DevSubItemQueryRes)
	res.List = devList
	return
}
