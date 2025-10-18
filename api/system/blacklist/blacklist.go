package blacklist

import (
	"gbsgf/internal/model/form"
	"gbsgf/internal/model/system"

	"github.com/gogf/gf/v2/frame/g"
)

// 查询列表
type ListReq struct {
	g.Meta `path:"/blacklist/list" method:"get" tags:"黑名单" summary:"获取黑名单列表"`
	system.BlacklistListInput
}

type ListRes struct {
	List []*system.BlacklistListModel `json:"list"   dc:"数据列表"`
	form.PageRes
}

// 获取信息
type ViewReq struct {
	g.Meta `path:"/blacklist/view" method:"get" tags:"黑名单" summary:"获取指定信息"`
	system.BlacklistViewInput
}

type ViewRes struct {
	*system.BlacklistViewModel
}

// 修改/新增
type EditReq struct {
	g.Meta `path:"/blacklist/edit" method:"post" tags:"黑名单" summary:"修改/新增黑名单"`
	system.BlacklistEditInput
}

type EditRes struct{}

// 删除
type DeleteReq struct {
	g.Meta `path:"/blacklist/delete" method:"post" tags:"黑名单" summary:"删除黑名单"`
	system.BlacklistDeleteInput
}

type DeleteRes struct{}

// 更新状态
type StatusReq struct {
	g.Meta `path:"/blacklist/status" method:"post" tags:"黑名单" summary:"更新黑名单状态"`
	system.BlacklistStatusInput
}

type StatusRes struct{}
