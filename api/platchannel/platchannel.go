package platchannel

import (
	"gbsgf/internal/model/gb"

	"github.com/gogf/gf/v2/frame/g"
)

// 绑定分组
type BindGroupReq struct {
	g.Meta `path:"/platchannel/bindgroup" method:"post" tags:"PlatChannel" summary:"绑定分组"`
	gb.PlatChannelBindGroupInput
}

// 绑定区划
type BindRegionReq struct {
	g.Meta `path:"/platchannel/bindregion" method:"post" tags:"PlatChannel" summary:"绑定区划"`
	gb.PlatChannelBindRegionInput
}

type BindRes struct {
	PlatChannelModel *gb.PlatChannelModel `json:"platchannelModel" dc:"绑定返回结果"`
}

// 删除
type DeleteReq struct {
	g.Meta `path:"/platchannel/delete" method:"post" tags:"PlatChannel" summary:"删除本级通道"`
	gb.PlatChannelDeleteInput
}
type DeleteRes struct{}

type UnbindRegionReq struct {
	g.Meta `path:"/platchannel/unbindregion" method:"post" tags:"PlatChannel" summary:"解除区划绑定"`
	gb.PlatChannelUnbindInput
}

type UnbindGroupReq struct {
	g.Meta `path:"/platchannel/unbindgroup" method:"post" tags:"PlatChannel" summary:"解除分组绑定"`
	gb.PlatChannelUnbindInput
}
type UnbindRes struct{}
