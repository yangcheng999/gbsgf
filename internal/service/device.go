// ================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// You can delete these comments if you wish manually maintain this interface file.
// ================================================================================

package service

import (
	"context"
	"gbsgf/internal/model/gb"
)

type (
	IChannel interface {
		// 修改/新增(页面)
		Edit(ctx context.Context, in *gb.GbChannelEditInput) (err error)
		List(ctx context.Context, in *gb.ListChannelInput) (list []*gb.GbChannelModel, totalCount int, err error)
		GetOneChannel(ctx context.Context, id string) (out *gb.GbChannelModel, err error)
		// 下级删除事件
		DeleteByChannelID(ctx context.Context, in *gb.GbDeleteChannelInput) (err error)
		// 下级新增和更新事件
		EditByChannelID(ctx context.Context, in *gb.GbChannelEditInput) (err error)
		GetOneByChannelId(ctx context.Context, rootId string, deviceId string) (chModel *gb.GbChannelModel, err error)
		// 删除
		Delete(ctx context.Context, in *gb.GBChannelDeleteInput) (err error)
		SubscribeMobilePosition(ctx context.Context, in *gb.GbSubsMobilePositionInput) (err error)
		ListAllMobilePositionChannel(ctx context.Context) (list []*gb.GbChannelModel, err error)
		// 播放
		ChannelPlay(ctx context.Context, in *gb.GbChannelPlayInput) (playModel *gb.GbChannelPlayModel, err error)
		PtzCtrl(ctx context.Context, in *gb.GbChannelPTZInput) (err error)
	}
	IDevice interface {
		// 修改/新增
		Edit(ctx context.Context, in *gb.GbDeviceEditInput) (err error)
		// 通过国标ID查询设备
		GetOneByGbID(ctx context.Context, gbID string) (out *gb.GbDeviceModel, err error)
		// 国标设备注册时候信息的更新
		UpdateGBRegisterInfo(ctx context.Context, in *gb.GbDeviceRegisterInput) (err error)
		// 国标设备信息查询时候信息的更新
		UpdateGBDeviceInfo(ctx context.Context, in *gb.GbDeviceDeviceInfoInput) (err error)
		// 更新设备在线状态
		UpdateGBDeviceOnlineStatus(ctx context.Context, deviceId string, onlineStatus bool) (err error)
		UpdateGBDeviceRegisterTime(ctx context.Context, deviceId string, registerTimeStr string) (err error)
		UpdateGBDeviceKeepaliveTime(ctx context.Context, deviceId string, aliveTimeStr string) (err error)
		UpdateGBDeviceConfigDownloadBasicParam(ctx context.Context, deviceId string, param *gb.GbDeviceConfigDownloadBasicParam) (err error)
		List(ctx context.Context, in *gb.ListDeviceInput) (list []*gb.GbDeviceModel, totalCount int, err error)
		// 删除
		Delete(ctx context.Context, in *gb.GbDeviceDeleteInput) (err error)
		// 通道查询
		QueryChannel(ctx context.Context, in *gb.GbDeviceQueryChannelInput) (err error)
		ListAllCatalogSubsDevice(ctx context.Context) (list []*gb.GbDeviceModel, err error)
		SubscribeCatalog(ctx context.Context, in *gb.GbSubsCatalogInput) (err error)
		UpdateDeviceArea(ctx context.Context, in *gb.UpdateDeviceAreaInput) (err error)
	}
)

var (
	localChannel IChannel
	localDevice  IDevice
)

func Channel() IChannel {
	if localChannel == nil {
		panic("implement not found for interface IChannel, forgot register?")
	}
	return localChannel
}

func RegisterChannel(i IChannel) {
	localChannel = i
}

func Device() IDevice {
	if localDevice == nil {
		panic("implement not found for interface IDevice, forgot register?")
	}
	return localDevice
}

func RegisterDevice(i IDevice) {
	localDevice = i
}
