package proxy

import (
	"gbsgf/internal/model/gb"

	"github.com/gogf/gf/v2/frame/g"
)

// 查询接口（列表）
type ListReq struct {
	g.Meta `path:"/proxy/list" method:"get" tags:"proxy" summary:"Get proxies"`
}
type ListRes struct {
	List []*gb.GbStreamProxyModel `json:"list" dc:"list"`
}

// 修改/新增
type EditReq struct {
	g.Meta `path:"/proxy/edit" method:"post" tags:"proxy" summary:"修改/新增"`
	gb.GbStreamProxyEditInput
}

type EditRes struct{}

// 删除
type DeleteReq struct {
	g.Meta `path:"/proxy/delete" method:"post" tags:"proxy" summary:"删除"`
	gb.GbStreamProxyDeleteInput
}
type DeleteRes struct{}

type PlayReq struct {
	g.Meta `path:"/proxy/play" method:"post" tags:"proxy" summary:"删除"`
	gb.GbStreamProxyPlayInput
}
type PlayRes struct {
	*gb.GbStreamProxyPlayOutput `json:"data" dc:"播放结果信息"`
}
