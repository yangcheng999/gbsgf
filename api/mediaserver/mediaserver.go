package mediaserver

import (
	"gbsgf/internal/model/gb"

	"github.com/gogf/gf/v2/frame/g"
)

// 查询接口（列表）
type ListReq struct {
	g.Meta `path:"/mediaserver/list" method:"get" tags:"mediaserver" summary:"Get mediaservers"`
}
type ListRes struct {
	List []*gb.GbMediaServerModel `json:"list" dc:"channel list"`
}

// 修改/新增
type EditReq struct {
	g.Meta `path:"/mediaserver/edit" method:"post" tags:"mediaserver" summary:"修改/新增媒体服务"`
	gb.GbMediaServerEditInput
}

type EditRes struct{}

// 删除设备
type DeleteReq struct {
	g.Meta `path:"/mediaserver/delete" method:"post" tags:"mediaserver" summary:"删除媒体服务"`
	gb.GbMediaServerDeleteInput
}
type DeleteRes struct{}
