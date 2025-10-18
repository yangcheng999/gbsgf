package platform

import (
	"gbsgf/internal/model/form"
	"gbsgf/internal/model/gb"

	"github.com/gogf/gf/v2/frame/g"
)

// 查询接口（列表）
type ListReq struct {
	g.Meta `path:"/platform/list" method:"get" tags:"Cascaded Platform" summary:"Get Platform"`
	gb.ListPlatformInput
}
type ListRes struct {
	form.PageRes
	List []*gb.GbPlatformModel `json:"list" dc:"Platform list"`
}

// 修改/新增
type EditReq struct {
	g.Meta `path:"/platform/edit" method:"post" tags:"Cascaded Platform" summary:"修改/新增上级平台"`
	gb.GbCascadedPlatformEditInput
}

type EditRes struct{}

// 删除设备
type DeleteReq struct {
	g.Meta `path:"/platform/delete" method:"post" tags:"Cascaded Platform" summary:"Delete Platform"`
	gb.GbPlatformDeleteInput
}
type DeleteRes struct{}
