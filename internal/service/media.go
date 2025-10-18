// ================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// You can delete these comments if you wish manually maintain this interface file.
// ================================================================================

package service

import (
	"context"
	"gbsgf/internal/model/gb"
	"gbsgf/utility/zlm"
)

type (
	IMediaServer interface {
		// 修改/新增
		Edit(ctx context.Context, in *gb.GbMediaServerEditInput) (err error)
		List(ctx context.Context) (list []*gb.GbMediaServerModel, err error)
		GetOneByServerId(ctx context.Context, serverId string) (mediaServer *gb.GbMediaServerModel, err error)
		// 删除
		Delete(ctx context.Context, in *gb.GbMediaServerDeleteInput) (err error)
	}
	INodeManager interface {
		// 跟随服务启动
		StartOnlineCheck(ctx context.Context)
		// 跟随业务要求，是否执行配置
		ConfigAll(ctx context.Context) error
		ConfigOne(ctx context.Context, msin *gb.GbMediaServerModel, mediaPorts *gb.MediaServerPorts) error
		Keepalive(ctx context.Context, serverID string)
		// 负载均衡获取，播放时用
		GetLoadBalanceOneByServerId(ctx context.Context, serverId string) (mediaLBServer *gb.GbMediaServerLoadBalanceModel, err error)
		CheckStreamExist(ctx context.Context, streamId string) (mediaLBServer *gb.GbMediaServerLoadBalanceModel, exist bool)
		// 判断指定媒体服务，指定媒体业务对象流是否存在
		CheckSpecPlayStreamExist(ctx context.Context, playModel *gb.GbChannelPlayModel, streamId string) (exists bool, err error)
		// OpenRTPServer 开启RTP服务器
		OpenRTPServer(ctx context.Context, msin *gb.GbMediaServerPlayInput, in *zlm.OpenRTPServerRequest) (*zlm.OpenRTPServerResponse, error)
		// CloseRTPServer 关闭RTP服务器
		CloseRTPServer(ctx context.Context, msin *gb.GbMediaServerPlayInput, in *zlm.CloseRTPServerRequest) (*zlm.CloseRTPServerResponse, error)
		GetRtpInfo(ctx context.Context, msin *gb.GbMediaServerPlayInput, in *zlm.GetRTPInfoRequest) (*zlm.GetRTPInfoResponse, error)
		// 列出所有推流信息
		ListRtpSendInfo(ctx context.Context, msin *gb.GbMediaServerPlayInput, in *zlm.ListRTPSendRequest) (*zlm.ListRTPSendResponse, error)
		ListRtpServerInfo(ctx context.Context, msin *gb.GbMediaServerPlayInput, in *zlm.ListRTPServerRequest) (*zlm.ListRTPServerResponse, error)
		// 更新RtpServer的SSRC值，防止串流
		UpdateRtpServerSSRC(ctx context.Context, msin *gb.GbMediaServerPlayInput, in *zlm.UpdateRtpServerSSRCRequest) (*zlm.UpdateRtpServerSSRCResponse, error)
		StartSendRtp(ctx context.Context, msin *gb.GbMediaServerPlayInput, in *zlm.SendRTPRequest) (*zlm.SendRTPResponse, error)
		StartSendRtpPassive(ctx context.Context, msin *gb.GbMediaServerPlayInput, in *zlm.SendRTPPassiveRequest) (*zlm.SendRTPPassiveResponse, error)
		StopSendRtp(ctx context.Context, msin *gb.GbMediaServerPlayInput, in *zlm.StopSendRTPRequest) (*zlm.StopSendRTPResponse, error)
		AddStreamProxy(ctx context.Context, msin *gb.GbMediaServerPlayInput, in *zlm.AddStreamProxyRequest) (*zlm.AddStreamProxyResponse, error)
		GetStreamProxy(ctx context.Context, msin *gb.GbMediaServerPlayInput, in *zlm.GetStreamProxyRequest) (*zlm.GetStreamProxyResponse, error)
		Close(ctx context.Context)
	}
	IStreamProxy interface {
		List(ctx context.Context) (list []*gb.GbStreamProxyModel, err error)
		// 修改/新增
		Edit(ctx context.Context, in *gb.GbStreamProxyEditInput) (err error)
		// 通过国标ID查询设备
		GetOneByGbID(ctx context.Context, gbID string) (out *gb.GbStreamProxyModel, err error)
		// 删除
		Delete(ctx context.Context, in *gb.GbStreamProxyDeleteInput) (err error)
		ChannelPlay(ctx context.Context, in *gb.GbStreamProxyPlayInput) (playModel *gb.GbStreamProxyPlayOutput, err error)
	}
)

var (
	localMediaServer IMediaServer
	localNodeManager INodeManager
	localStreamProxy IStreamProxy
)

func MediaServer() IMediaServer {
	if localMediaServer == nil {
		panic("implement not found for interface IMediaServer, forgot register?")
	}
	return localMediaServer
}

func RegisterMediaServer(i IMediaServer) {
	localMediaServer = i
}

func NodeManager() INodeManager {
	if localNodeManager == nil {
		panic("implement not found for interface INodeManager, forgot register?")
	}
	return localNodeManager
}

func RegisterNodeManager(i INodeManager) {
	localNodeManager = i
}

func StreamProxy() IStreamProxy {
	if localStreamProxy == nil {
		panic("implement not found for interface IStreamProxy, forgot register?")
	}
	return localStreamProxy
}

func RegisterStreamProxy(i IStreamProxy) {
	localStreamProxy = i
}
