package device

import (
	"gbsgf/internal/model/form"
	"gbsgf/internal/model/gb"

	"github.com/gogf/gf/v2/frame/g"
)

// 查询接口（列表）
type ListReq struct {
	g.Meta `path:"/device/list" method:"get" tags:"Device" summary:"Get devices"`
	gb.ListDeviceInput
}
type ListRes struct {
	form.PageRes
	List []*gb.GbDeviceModel `json:"list" dc:"device list"`
}

// 修改/新增
type EditReq struct {
	g.Meta `path:"/device/edit" method:"post" tags:"Device" summary:"修改/新增国标设备"`
	gb.GbDeviceEditInput
}

type EditRes struct{}

// 删除设备
type DeleteReq struct {
	g.Meta `path:"/device/delete" method:"post" tags:"Device" summary:"Delete Device"`
	gb.GbDeviceDeleteInput
}
type DeleteRes struct{}

// 查询单个设备
type GetOneReq struct {
	g.Meta `path:"/device/{id}" method:"get" tags:"Device" summary:"Get one device"`
	Id     int64 `v:"required" dc:"id"`
}

type GetOneByDeviceIdReq struct {
	g.Meta   `path:"/device/queryByDeviceId" method:"get" tags:"Device" summary:"Get one device by deviceId"`
	DeviceId string `json:"deviceId" v:"required#设备国标ID不能为空" dc:"设备国标ID"`
}

type GetOneRes struct {
	Model *gb.GbDeviceModel `json:"model" dc:"device"`
}

// 查询通道
type QueryChannelReq struct {
	g.Meta `path:"/device/queryChannel" method:"post" tags:"Device" summary:"queryChannel"`
	gb.GbDeviceQueryChannelInput
}
type QueryChannelRes struct{}

type CatalogSubscribeReq struct {
	g.Meta `path:"/device/subscribe/catalog" method:"post" tags:"Device" summary:"catalog subscribe"`
	gb.GbSubsCatalogInput
}

type CatalogSubscribeRes struct {
	*gb.GbSubsCatalogOutput `json:"data" dc:"订阅结果"`
}

type UpdateDeviceAreaReq struct {
	g.Meta `path:"/device/update/area" method:"post" tags:"Device" summary:"Update Device Area"`
	gb.UpdateDeviceAreaInput
}

type UpdateDeviceAreaRes struct{}
