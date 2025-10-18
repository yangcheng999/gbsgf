// @Copyright  Copyright (c) 2025 YC
// @Author  YC <411249048@qq.com>
// @License MIT
package gbs

import (
	"fmt"
	"gbsgf/internal/model/gb"
	"gbsgf/internal/service"
	"gbsgf/utility/gbs/common"
	"gbsgf/utility/gbs/sdp"
	"gbsgf/utility/gbs/sip"
	uzlm "gbsgf/utility/zlm"
	"sync"
	"time"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
)

type PlayChannel struct {
	DeviceID  string // 国标编码
	ChannelID string // 通道ID
}

type PlayInput struct {
	StreamID string                          // StreamID由上层管理先定义好
	Channel  *PlayChannel                    // 播放设备和通道
	MS       *gb.GbMediaServerPlayInput      // 推流媒体服务
	SdpInfo  *common.CreateInviteSdpUserInfo // SDP所需信息
}

// 播放结果数据
type PlayOut struct {
	SSRC   string
	SipRes *sip.DownRequestResult
}

func (gbstk *GBStack) Play(in *PlayInput) (out *PlayOut, err error) {
	var (
		resp         *sip.Response
		tx           *sip.Transaction // 提前声明tx变量，确保defer中可访问
		inviteTarget *TargetChannel   // 提前声明inviteTarget，确保defer中可访问
		getOK        bool
		invRes       *InvitePlayRes
	)

	out = new(PlayOut)
	out.SSRC = ""

	if in.SdpInfo.InviteOperation == common.SDPPlay {
		//实时相同相机并发请求的处理，上一个还未处理完，返回486
		if _, ok := gbstk.streamList.InviteStreamMap.Load(in.StreamID); ok {
			out.SipRes = &sip.DownRequestResult{
				SipCode: sip.StatusBusyHere,
				Msg:     sip.StatusText(sip.StatusBusyHere),
			}
			g.Log().Error(gbstk.ctx, "streamId busy here")
			return
		}
	}

	//缓存中的设备保存着会话连接
	sipRes, dev, err := gbstk.svr.memoryCache.CheckRequestDeviceStatus(in.Channel.DeviceID)
	if err != nil {
		out.SipRes = sipRes
		g.Log().Info(gbstk.ctx, "device session not exist", in.Channel.DeviceID)
		err = gerror.New("device session not exist: " + in.Channel.DeviceID)
		return
	}

	g.Log().Info(gbstk.ctx, "sipPlay start", "DeviceID", in.Channel.DeviceID, "ChannelID", in.Channel.ChannelID)
	// 定义defer函数，在函数退出时执行
	defer func() {
		// 确保会话和目标地址已初始化
		if tx == nil || inviteTarget == nil {
			return
		}

		if err != nil {
			g.Log().Info(gbstk.ctx, "abnormal error", err)
			if resp != nil {
				byeReq := gbstk.svr.NewRequestFromResponse(inviteTarget, sip.MethodBYE, resp)
				tx.Request(byeReq)
				g.Log().Info(gbstk.ctx, "send bye")
			}
		} else {
			g.Log().Info(gbstk.ctx, "normal send ack")
			// 无错误且响应正常时发送ACK, 告知发流
			if resp != nil && resp.StatusCode() == 200 {
				ackReq := gbstk.svr.NewRequestFromResponse(inviteTarget, sip.MethodACK, resp)
				tx.Request(ackReq)
				g.Log().Info(gbstk.ctx, "send ack success")
			}
		}
	}()

	in.SdpInfo.UserName = gbstk.cfg.Id
	if in.SdpInfo.InviteOperation == common.SDPPlay {
		//实时
		in.SdpInfo.SendSSRC, getOK = gbstk.realSSRCPool.Get()
		ssrcUsedCount := gbstk.realSSRCPool.Used()
		g.Log().Info(gbstk.ctx, "local real ssrc used count =", ssrcUsedCount)
		if !getOK {
			g.Log().Error(gbstk.ctx, "local real ssrc get fail")
			out.SipRes = &sip.DownRequestResult{
				SipCode: sip.StatusBusyHere,
				Msg:     "local too many streams",
			}
			return
		}
	} else {
		//回放
		in.SdpInfo.SendSSRC, getOK = gbstk.playbackSSRCPool.Get()
		ssrcUsedCount := gbstk.playbackSSRCPool.Used()
		g.Log().Info(gbstk.ctx, "local playback ssrc used count =", ssrcUsedCount)
		if !getOK {
			g.Log().Error(gbstk.ctx, "local real ssrc get fail")
			out.SipRes = &sip.DownRequestResult{
				SipCode: sip.StatusBusyHere,
				Msg:     "local too many streams",
			}
			return
		}
	}

	//未成功播放，则回收SSRC
	//成功播放后，则由后续机制回收
	defer func() {
		if invRes == nil {
			if in.SdpInfo.InviteOperation == common.SDPPlay {
				gbstk.realSSRCPool.Put(in.SdpInfo.SendSSRC)
			} else {
				gbstk.playbackSSRCPool.Put(in.SdpInfo.SendSSRC)
			}
		}
	}()

	//创建Invite请求的SDP内容
	msg := common.CreateInviteSDP(in.SdpInfo)

	// appending message to session
	body := msg.Append(nil).AppendTo(nil)

	//得到下级设备的连接
	inviteTarget = NewTargetChannelFromDev(in.Channel.ChannelID, dev)
	//往设备通道Invite
	g.Log().Info(gbstk.ctx, "send invite request: ", body)
	tx, err = gbstk.svr.wrapRequest(inviteTarget, sip.MethodInvite, &sip.ContentTypeSDP, body, func(r *sip.Request) {
		r.AppendHeader(&sip.GenericHeader{HeaderName: "Subject",
			Contents: fmt.Sprintf("%s:%s,%s:%d", in.Channel.ChannelID, in.SdpInfo.SendSSRC, gbstk.cfg.Id, 0)})
	})
	if err != nil {
		out.SipRes = &sip.DownRequestResult{
			SipCode: sip.StatusServerInternalError,
			Msg:     sip.StatusText(sip.StatusServerInternalError),
		}
		g.Log().Error(gbstk.ctx, "sipResponse error ", err)
		return
	}

	resp, err = sipResponse(tx) //resp里面有ssrc
	if err != nil {
		out.SipRes = &sip.DownRequestResult{
			SipCode: sip.StatusServerTimeout,
			Msg:     sip.StatusText(sip.StatusServerTimeout),
		}
		g.Log().Error(gbstk.ctx, "sipResponse error", err)
		return
	}
	g.Log().Info(gbstk.ctx, "invite sipResponse: ", resp.StartLine())

	//100/180会在协议栈内拦截掉，见tx.GetResponse()
	if resp.StatusCode() != sip.StatusOK {
		out.SipRes = &sip.DownRequestResult{
			SipCode: resp.StatusCode(),
			Msg:     sip.StatusText(resp.StatusCode()),
		}
		g.Log().Error(gbstk.ctx, "sipResponse not expected 200", resp.StartLine(), err)
		//预想以外的回复
		err = gerror.New("sipResponse not expected 200")
		return
	}

	g.Log().Info(gbstk.ctx, "sipResponse 200: ", resp.StartLine(), "SDP", resp.Body())
	sdpMessage, err := sdp.Decode(resp.Body()) //里面有ssrc
	if err != nil {
		//sdp解析失败，发送Byte
		out.SipRes = &sip.DownRequestResult{
			SipCode: sip.StatusBadGateway,
			Msg:     sip.StatusText(sip.StatusBadGateway),
		}
		g.Log().Error(gbstk.ctx, "response sdp parse error ", err)
		err = gerror.New("response sdp parse error")
		return
	}

	if sdpMessage.SSRC == "" {
		//下级未回复有效SSRC数据
		out.SipRes = &sip.DownRequestResult{
			SipCode: sip.StatusBadGateway,
			Msg:     sip.StatusText(sip.StatusBadGateway),
		}
		g.Log().Error(gbstk.ctx, "response no device ssrc", err)
		err = gerror.New("response no device ssrc")
		return
	}

	g.Log().Info(gbstk.ctx, "Local send SSRC", in.SdpInfo.SendSSRC, "Response SSRC", sdpMessage.SSRC)
	if in.SdpInfo.SendSSRC != sdpMessage.SSRC {
		//发送的和返回的不一致，所以下级自定义SSRC
		g.Log().Info(gbstk.ctx, "Device Customized SSRC")
	}

	out.SipRes = &sip.DownRequestResult{
		SipCode: sip.StatusOK,
		Msg:     sip.StatusText(sip.StatusOK),
	}

	invRes = &InvitePlayRes{
		gbstk:           gbstk,
		resp:            resp, //下级回复信息
		inviteTarget:    inviteTarget,
		deviceId:        in.Channel.DeviceID,
		channelId:       in.Channel.ChannelID,
		streamMainOrSub: in.SdpInfo.StreamMainOrSub,
		streamId:        in.StreamID,
		transId:         tx.Key(),            //会话ID
		ms:              in.MS,               //流媒体信息
		createTime:      time.Now(),          //创建时间
		SdpInfo:         in.SdpInfo,          //请求SDP信息
		SendSSRC:        in.SdpInfo.SendSSRC, //本级管理SSRC
		RespSSRC:        sdpMessage.SSRC,     //下级回复SSRC
		streamRwm:       &sync.RWMutex{},     //流列表操作要同步
		streamClosed:    false,               //流是否被关闭了
	}

	gbstk.streamList.AddStream(invRes)

	return
}

func (gbstk *GBStack) StopPlay(si *common.StreamInfo, streamId string) error {
	var (
		inviteTarget  *TargetChannel
		invitePlayRes *InvitePlayRes
	)

	defer func() { //保证有播放结果的情况下，最后资源一定会被释放
		if invitePlayRes != nil {
			//关闭RTPServer
			service.NodeManager().CloseRTPServer(gbstk.ctx, invitePlayRes.ms, &uzlm.CloseRTPServerRequest{
				StreamID: invitePlayRes.streamId,
			})
			gbstk.streamList.RemoveByStreamID(invitePlayRes.streamId)
		}
	}()

	invitePlayRes, ok := gbstk.streamList.InviteStreamMap.Load(streamId)
	if !ok {
		return gerror.New("流回复信息不存在：" + streamId)
	}

	//后面发送Bye
	dev, _ := gbstk.svr.memoryCache.Load(si.DeviceId)
	if dev == nil {
		return gerror.New("device cache not exist" + si.DeviceId)
	}

	//得到下级设备的连接
	inviteTarget = NewTargetChannelFromDev(si.ChannelId, dev)

	//通过回复组装请求，dev用于设置连接对象和目标地址
	req := gbstk.svr.NewRequestFromResponse(inviteTarget, sip.MethodBYE, invitePlayRes.resp)

	//sip协议栈server
	tx, err := gbstk.sipsvr.Request(req)
	if err == nil {
		resp, err := sipResponse(tx) //200 OK
		if err != nil {
			g.Log().Info(gbstk.ctx, "StopPlay sendBye response code", resp.StatusCode())
		} else {
			g.Log().Error(gbstk.ctx, "StopPlay sendBye response error", err)
		}
	} else {
		g.Log().Error(gbstk.ctx, "StopPlay sendBye fail. streamId", streamId)
	}

	return err
}
