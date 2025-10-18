package gb

import "gbsgf/internal/model/entity"

// 通道绑定到分组
type PlatChannelBindGroupInput struct {
	ChannelID int64 `json:"channelId" v:"required" dc:"关联的原始通道ID"`
	GroupID   int   `json:"groupId" dc:"绑定的业务分组下面的虚拟组织ID(国标业务分组下面只有虚拟组织，不能绑定设备)"`
	SortIdx   int   `json:"sortIdx" dc:"排序号"`
}

type PlatChannelBindRegionInput struct {
	ChannelID int64 `json:"channelId" v:"required" dc:"关联的原始通道ID"`
	RegionID  int   `json:"regionId" dc:"绑定的行政区划ID"`
	SortIdx   int   `json:"sortIdx" dc:"排序号"`
}

type PlatChannelModel struct {
	PlatChannel *entity.PlatChannel `json:"platChannel" dc:"自定义通道信息"`
}

// PlatChannelDeleteInput 删除自定义通道输入
type PlatChannelDeleteInput struct {
	Id int64 `json:"id" v:"required" dc:"要删除的自定义通道ID"`
}

type PlatChannelUnbindInput struct {
	Id int64 `json:"id" v:"required" dc:"解除绑定通道ID"`
}

// 从平台共享入口查询的时候使用
type PlatChannelWithSharedStatus struct {
	IsShared           bool  `json:"isShared" dc:"是否已共享"`
	LinkId             int64 `json:"linkId" dc:"共享关联记录ID，用于解除共享关系"`
	entity.PlatChannel       //匿名嵌套，字段平铺
}
