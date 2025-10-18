package platformch

import (
	"gbsgf/internal/model/form"
	"gbsgf/internal/model/gb"

	"github.com/gogf/gf/v2/frame/g"
)

// 查询接口（列表）
type ListReq struct {
	g.Meta `path:"/platformch/list" method:"get" tags:"Cascaded Platform" summary:"Get Platform Channel"`
	gb.ListPlatformChInput
}
type ListRes struct {
	form.PageRes
	List []*gb.GbPlatformChModel `json:"list" dc:"Platform list"`
}

// 新增
type AddReq struct {
	g.Meta `path:"/platformch/add" method:"post" tags:"Cascaded Platform" summary:"共享上报通道"`
	gb.GbCascadedPlatformChAddInput
}

type AddRes struct {
	ChOut *gb.GbPlatformChModel `json:"chOut" dc:"添加上报通道"`
}

// 删除
type DeleteReq struct {
	g.Meta `path:"/platformch/delete" method:"post" tags:"Cascaded Platform" summary:"解除上报通道"`
	gb.GbPlatformChDeleteInput
}
type DeleteRes struct{}
