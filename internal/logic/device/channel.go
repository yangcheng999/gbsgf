// @Copyright  Copyright (c) 2025 YC
// @Author  YC <411249048@qq.com>
// @License MIT
package device

import (
	"context"
	"fmt"
	"gbsgf/internal/consts"
	"gbsgf/internal/dao"
	"gbsgf/internal/model/do"
	"gbsgf/internal/model/entity"
	"gbsgf/internal/model/gb"
	"gbsgf/internal/service"
	"gbsgf/utility/gbs"
	"gbsgf/utility/gbs/common"
	"gbsgf/utility/gbs/sip"
	"gbsgf/utility/zlm"
	"time"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
	"github.com/jinzhu/copier"
)

type (
	sChannel struct{}
)

func init() {
	service.RegisterChannel(NewChannel())
}

func NewChannel() service.IChannel {
	return &sChannel{}
}

// 修改/新增(页面)
func (s *sChannel) Edit(ctx context.Context, in *gb.GbChannelEditInput) (err error) {
	cols := dao.Channel.Columns()
	if in.DeviceID == "" {
		err = gerror.New("国标ID不能为空")
		return
	}

	var dstchannel do.Channel
	err = copier.Copy(&dstchannel, in)
	if err != nil {
		return err
	}

	dstchannel.UpdateTime = gtime.Now().Format("Y-m-d H:i:s")
	// 修改
	if in.ID > 0 {
		_, err = dao.Channel.Ctx(ctx).Where(cols.Id, in.ID).Data(dstchannel).Update()
		return
	}

	//查询同平台下面通道是否已经存在，存在则更新
	mod := dao.Channel.Ctx(ctx).Where(cols.RootId, in.RootId).Where(cols.DeviceId, in.DeviceID)
	count, err := mod.Count()
	if count > 0 {
		_, err = mod.Data(dstchannel).Update()
		return
	}

	// 新增
	dstchannel.CreateTime = gtime.Now().Format("Y-m-d H:i:s")
	_, err = dao.Channel.Ctx(ctx).Data(dstchannel).Insert()
	return
}

func (s *sChannel) List(ctx context.Context, in *gb.ListChannelInput) (list []*gb.GbChannelModel, totalCount int, err error) {
	mod := dao.Channel.Ctx(ctx)
	cols := dao.Channel.Columns()

	if in.RootId != "" {
		mod = mod.Where(cols.RootId, in.RootId)
	}
	if in.DeviceID != "" {
		mod = mod.Where(cols.DeviceId, in.DeviceID)
	}
	if in.Name != "" {
		mod = mod.WhereLike(cols.Name, "%"+in.Name+"%")
	}

	mod = mod.WhereNot(cols.ChannelType, consts.GChannelTypeRegion)
	mod = mod.WhereNot(cols.ChannelType, consts.GChannelTypeBSNS)
	mod = mod.WhereNot(cols.ChannelType, consts.GChannelTypeVGroup)

	totalCount, err = mod.Count()
	if err != nil {
		return
	}

	if totalCount == 0 {
		return
	}

	if err = mod.Page(in.Page, in.PerPage).Order("id desc").Scan(&list); err != nil {
		return
	}
	return
}

func (s *sChannel) GetOneChannel(ctx context.Context, id string) (out *gb.GbChannelModel, err error) {
	var channel *entity.Channel
	cols := dao.Channel.Columns()
	err = dao.Channel.Ctx(ctx).Where(cols.Id, id).Scan(&channel)
	if err != nil {
		return
	}

	out = &gb.GbChannelModel{}
	out.Channel = channel
	return
}

// 下级删除事件
func (s *sChannel) DeleteByChannelID(ctx context.Context, in *gb.GbDeleteChannelInput) (err error) {
	mod := dao.Channel.Ctx(ctx)
	cols := dao.Channel.Columns()

	mod = mod.Where(cols.RootId, in.DeviceID).Where(cols.DeviceId, in.ChannelID)

	_, err = mod.Delete()
	return
}

// 下级新增和更新事件
func (s *sChannel) EditByChannelID(ctx context.Context, in *gb.GbChannelEditInput) (err error) {
	mod := dao.Channel.Ctx(ctx)
	cols := dao.Channel.Columns()

	mod = mod.Where(cols.RootId, in.RootId).Where(cols.DeviceId, in.DeviceID)

	//仅更新有数据的部分
	count, err := mod.Count()
	if count > 0 {
		_, err = mod.Data(in).OmitEmptyData().Update()
		return
	} else {
		_, err = mod.Insert(in)
	}
	return
}

func (s *sChannel) GetOneByChannelId(ctx context.Context, rootId string, deviceId string) (chModel *gb.GbChannelModel, err error) {
	var channel entity.Channel
	cols := dao.Channel.Columns()
	err = dao.Channel.Ctx(ctx).Where(cols.RootId, rootId).
		Where(cols.DeviceId, deviceId).Scan(&channel)
	if err != nil {
		return nil, err
	}

	chModel = &gb.GbChannelModel{}
	chModel.Channel = &channel
	return chModel, nil
}

// 删除
func (s *sChannel) Delete(ctx context.Context, in *gb.GBChannelDeleteInput) (err error) {
	cols := dao.Channel.Columns()
	_, err = dao.Channel.Ctx(ctx).Where(cols.Id, in.Id).Delete()
	return
}

func (s *sChannel) SubscribeMobilePosition(ctx context.Context, in *gb.GbSubsMobilePositionInput) (err error) {
	var subscribeMobilePosition int8
	cols := dao.Channel.Columns()

	//执行订阅或者解除
	if in.SubsFlag {
		subscribeMobilePosition = 1
		gbs.Instance().LocalSubscribeMobilePosition(in)
	} else {
		subscribeMobilePosition = 0
		gbs.Instance().LocalUnsubscribeMobilePosition(in)
	}

	//更新数据库订阅状态
	updateTime := gtime.Now().Format(consts.GTimeFormat)
	_, err = dao.Channel.Ctx(ctx).Where(cols.Id, in.ID).Data(do.Channel{
		SubscribeMobilePosition: subscribeMobilePosition,
		UpdateTime:              updateTime,
	}).Update()
	return
}

func (s *sChannel) ListAllMobilePositionChannel(ctx context.Context) (list []*gb.GbChannelModel, err error) {
	mod := dao.Channel.Ctx(ctx)
	cols := dao.Channel.Columns()
	err = mod.Where(cols.SubscribeMobilePosition, 1).Scan(&list)
	return
}

// 播放
func (s *sChannel) ChannelPlay(ctx context.Context, in *gb.GbChannelPlayInput) (playModel *gb.GbChannelPlayModel, err error) {
	var (
		streamId   string
		streamMode int8   = 0 //默认0 UDP
		protocal   string = common.SDPProtocalUDP
		isPassive  bool   = true
		playOut    *gbs.PlayOut
	)

	//先查设备找SDPIP（设备可能处于下级专网，设备SdpIP可以填写专网映射地址）
	//流媒体是公用的，流媒体SDP一改会影响所有下级，所以要用设备SdpIP来解决不同下级的映射地址
	dev, err := service.Device().GetOneByGbID(ctx, in.DeviceID)
	if err != nil {
		//结果给上级拉流方式用
		playModel = &gb.GbChannelPlayModel{
			SipRes: &sip.DownRequestResult{
				SipCode: sip.StatusServerInternalError,
				Msg:     sip.StatusText(sip.StatusServerInternalError),
			},
		}
		g.Log().Error(ctx, "获取设备失败", err)
		return playModel, err
	}
	sdpIp := dev.SdpIp

	g.Log().Info(ctx, "DeviceName", dev.Name, "StreamMode", dev.StreamMode)
	//判断推流模式
	switch dev.StreamMode {
	case "TCP-PASSIVE":
		streamMode = 1 // TCP主动
		protocal = common.SDPProtocalTCP
	case "TCP-ACTIVE":
		streamMode = 2 // TCP被动
		protocal = common.SDPProtocalTCP
		isPassive = false
	}

	streamInfo := &common.StreamInfo{
		Type:            common.ConvSDPNameToStreamType(in.OperationType),
		DeviceId:        in.DeviceID,
		ChannelId:       in.ChannelID,
		StreamMainOrSub: in.StreamMainOrSub,
		StartTimestamp:  in.StartTimestamp,
		EndTimestamp:    in.EndTimestamp,
	}

	if in.OperationType == common.SDPPlay {
		streamId = common.GenRealStreamID(streamInfo)
		//实时视频才有分发
		mediaNode, exists := service.NodeManager().CheckStreamExist(ctx, streamId)

		if exists {
			if sdpIp == "" {
				// 如果设备没有配置SDPIP，则使用媒体服务的SDPIP（设备配置优先）
				sdpIp = mediaNode.Model.SdpIp
			}
			//流已存在，直接返回
			playModel = &gb.GbChannelPlayModel{
				Url:         fmt.Sprintf("http://%s:%d/rtp/%s.live.flv", mediaNode.Model.StreamIp, mediaNode.Ports.HTTP, streamId),
				SSRC:        "",
				StreamId:    streamId,
				MediaServer: mediaNode,
				SdpIP:       sdpIp,
				SipRes: &sip.DownRequestResult{
					SipCode: sip.StatusOK,
					Msg:     sip.StatusText(sip.StatusOK),
				},
			}
			g.Log().Info(ctx, "流已存在 streamId", streamId)
			return playModel, nil
		}
	} else {
		//回放/下载
		seq := gbs.GetPlaybackSeq()
		streamId = common.GenPlaybackStreamID(streamInfo, seq)
	}

	//实时流不存在，或者是回放/下载类型，继续后续处理
	//负载均衡获取的流媒体服务信息
	lbMediaServer, err := service.NodeManager().GetLoadBalanceOneByServerId(ctx, dev.MediaServerId)

	if lbMediaServer == nil {
		playModel = &gb.GbChannelPlayModel{
			SipRes: &sip.DownRequestResult{
				SipCode: sip.StatusServerInternalError,
				Msg:     sip.StatusText(sip.StatusServerInternalError),
			},
		}
		g.Log().Error(ctx, "流媒体服务获取失败", err)
		return playModel, gerror.New("流媒体服务获取失败" + err.Error())
	}

	if sdpIp == "" {
		// 如果设备没有配置SDPIP，则使用媒体服务的SDPIP（设备配置优先）
		sdpIp = lbMediaServer.Model.SdpIp
	}

	msModelInput := &gb.GbMediaServerPlayInput{
		Ports: lbMediaServer.Ports,
		Model: lbMediaServer.Model,
	}

	if err != nil {
		playModel = &gb.GbChannelPlayModel{
			SipRes: &sip.DownRequestResult{
				SipCode: sip.StatusServerInternalError,
				Msg:     sip.StatusText(sip.StatusServerInternalError),
			},
		}
		g.Log().Error(ctx, "媒体服务信息获取失败", err)
		return playModel, gerror.New("媒体服务信息获取失败")
	}

	// 开启RTP服务器等待接收视频流
	openResp, err := service.NodeManager().OpenRTPServer(ctx, msModelInput, &zlm.OpenRTPServerRequest{
		TCPMode:  streamMode,
		StreamID: streamId,
		Port:     0, //0为随机端口，会从端口池中随机分配rtp和rtcp端口
	})

	if err != nil {
		playModel = &gb.GbChannelPlayModel{
			SipRes: &sip.DownRequestResult{
				SipCode: sip.StatusServerInternalError,
				Msg:     sip.StatusText(sip.StatusServerInternalError),
			},
		}
		g.Log().Error(ctx, "创建推流服务失败", err)
		return playModel, gerror.New("创建推流服务失败：" + err.Error())
	}

	// 启动播放流程
	playin := &gbs.PlayInput{
		StreamID: streamId,
		Channel:  &gbs.PlayChannel{DeviceID: in.DeviceID, ChannelID: in.ChannelID},
		MS:       msModelInput,
		SdpInfo: &common.CreateInviteSdpUserInfo{
			UserName:        "",                 // gbs Play方法内部补充
			InviteOperation: in.OperationType,   // 入参（前端/上级）
			SdpPort:         openResp.Port,      // 收流端口
			SdpIp:           sdpIp,              // 收流IP
			Protocal:        protocal,           // 设备配置
			IsPassive:       isPassive,          // 设备配置
			StreamMainOrSub: in.StreamMainOrSub, // 实时有效
			SendSSRC:        "",                 // gbs Play方法内部补充
			URI:             in.ChannelID,
			StartTime:       time.Unix(in.StartTimestamp, 0),
			EndTime:         time.Unix(in.EndTimestamp, 0),
		},
	}

	// 开始SIP播放信令交互
	if playOut, err = gbs.Instance().STK.Play(playin); err != nil {
		playModel = &gb.GbChannelPlayModel{
			Url:    "",
			SipRes: playOut.SipRes,
		}
		g.Log().Error(ctx, "播放失败", err)
		//播放失败，关闭RTP接收端口
		service.NodeManager().CloseRTPServer(ctx, msModelInput, &zlm.CloseRTPServerRequest{
			StreamID: streamId,
		})
		return playModel, gerror.New("播放失败:" + err.Error())
	}

	//这里更新ssrc，是使ssrc检测机制生效，防止串流
	_, err = service.NodeManager().UpdateRtpServerSSRC(ctx, msModelInput, &zlm.UpdateRtpServerSSRCRequest{
		VHost:    consts.StreamVHost,
		App:      consts.StreamAPP,
		StreamID: streamId,
		SSRC:     playOut.SSRC, //Open的时候，没带SSRC，根据协商结果更新
	})
	if err != nil {
		g.Log().Error(ctx, "UpdateRtpServerSSRC error", err)
		//更新失败的话，暂不终止播放流程，是补足机制
	}

	playModel = &gb.GbChannelPlayModel{
		// TODO: 如果有网域参数，这里的IP地址要根据拉流的网域设置映射IP地址
		// 暂且先填流媒体流地址
		Url:         fmt.Sprintf("http://%s:%d/rtp/%s.live.flv", lbMediaServer.Model.StreamIp, lbMediaServer.Ports.HTTP, streamId),
		SSRC:        playOut.SSRC,
		StreamId:    streamId,
		MediaServer: lbMediaServer,
		SdpIP:       sdpIp, // 收流IP
		SipRes: &sip.DownRequestResult{
			SipCode: sip.StatusOK,
			Msg:     sip.StatusText(sip.StatusOK),
		},
	}

	return
}

func (s *sChannel) PtzCtrl(ctx context.Context, in *gb.GbChannelPTZInput) (err error) {
	err = gbs.Instance().STK.PtzCtrl(in)
	return
}
