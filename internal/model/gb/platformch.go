package gb

import (
	"gbsgf/internal/model/entity"
	"gbsgf/internal/model/form"
)

type GbCascadedPlatformChAddInput struct {
	CasPlatId  int64 `json:"casPlatId"  v:"required#上报平台ID不能为空"  description:"上报平台ID"`
	PlatChanId int64 `json:"platChanId" v:"required#通道ID不能为空"  description:"共享通道ID"`
}

// 设备查询输入参数
type ListPlatformChInput struct {
	form.PageReq
	LinkPlatformId int `json:"linkPlatformId" dc:"关联的平台主键"`
}

// 查询结果记录
type GbPlatformChModel struct {
	*entity.CascadedPlatformCh
}

// 平台关联的通道信息
type GbPlatformLinkedChModel struct {
	LinkedRootId   string //关联的下级平台ID
	LinkedDeviceId string //关联的下级通道ID
}

// 删除设备输入参数
type GbPlatformChDeleteInput struct {
	Id interface{} `json:"id" v:"required#ID不能为空" dc:"主键"`
}
