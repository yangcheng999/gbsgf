package catalog

import (
	"gbsgf/internal/model/gb"

	"github.com/gogf/gf/v2/frame/g"
)

// 初始目录查询列表
type InitQueryReq struct {
	g.Meta `path:"/catalog/init_query" method:"post" tags:"Catalog" summary:"Get Catalog"`
	gb.CatalogInput
}
type InitQueryRes struct {
	CatalogOut *gb.CatalogOutput `json:"catalogOut" dc:"初始目录查询结果"`
}

type CatalogSubItemQueryReq struct {
	g.Meta `path:"/catalog/catalog_sub_item" method:"post" tags:"Catalog" summary:"Get Catalog Dev"`
	gb.CatalogSubItemInput
}

type CtgDevSubItemQueryRes struct {
	SubItemOut *gb.CatalogSubItemOutput `json:"subItemOut" dc:"目录子项目查询结果"`
}

type DevSubItemQueryReq struct {
	g.Meta `path:"/catalog/dev_sub_item" method:"post" tags:"Catalog" summary:"Get subdevice of device"`
	gb.DevSubItemInput
}

type DevSubItemQueryRes struct {
	List []*gb.DevItemModel `json:"list" dc:"subdevice of device"`
}
