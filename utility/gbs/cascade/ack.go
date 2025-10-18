// @Copyright  Copyright (c) 2025 YC
// @Author  YC <411249048@qq.com>
// @License MIT
package cascade

import (
	"gbsgf/internal/consts"
	"gbsgf/internal/model/gb"
	gzlm "gbsgf/internal/model/zlm"
	"gbsgf/internal/service"
	"gbsgf/utility/gbs/sip"
	"gbsgf/utility/zlm"
	"time"

	"github.com/gogf/gf/v2/frame/g"
)

// 等待流注册
func (c *Client) waitStreamRegister(sipctx *sip.Context, inp *InvitePlayRes, ms *gb.GbMediaServerPlayInput, req *zlm.SendRTPRequest) {
	defer func() {
		service.ZlmWebHook().DeleteStreamObserver(c.ctx, gzlm.StreamArriveEvent{
			Stream:   inp.playRes.StreamId,
			ServerID: ms.Model.ServerId,
		}) //这里是保证等待超时也能顺利删除流监听
		//该StreamId对象Invite整个流程结束了
		c.mng.streamList.RemoveInviteProcess(inp.playRes.StreamId)
	}()

	g.Log().Info(c.ctx, "wait SendRTPRequest", req)
	select {
	case _, ok := <-inp.streamChan: // 流注册信号
		if !ok {
			// 非流通知，主动关闭
			return
		}
		g.Log().Info(c.ctx, "wait stream success. ms ip", ms.Model.MediaServer.Ip)
		c.StartSendRtp(sipctx, inp, ms, req)
		return
	case <-time.After(10 * time.Second): //10秒超时
		g.Log().Info(c.ctx, "wait stream timeout. ms ip", ms.Model.MediaServer.Ip)
		return
	}
}

func (c *Client) StartSendRtp(sipctx *sip.Context, inp *InvitePlayRes, ms *gb.GbMediaServerPlayInput, req *zlm.SendRTPRequest) {
	sendResp, err := service.NodeManager().StartSendRtp(c.ctx, ms, req)
	if err == nil {
		g.Log().Info(c.ctx, "StartSendRtp Code:", sendResp.Code, "Msg:", sendResp.Msg, "Err:", err)
	} else {
		//流已经到了，这里就有可能是TCP模式对方端口连接不上等错误
		g.Log().Error(c.ctx, "StartSendRtp err:", err)
		g.Log().Info(c.ctx, "StartSendRtp fail StreamId ssrc", inp.playRes.StreamId, inp.ssrc, "Send Bye. ")
		//推流失败，如tcp模式对方端口连不上，可主动发送Bye，并结束该会话
		byeReq := c.NewRequestFromResponse(sip.MethodBYE, inp.resp)
		c.sipUac.Request(byeReq)
		c.mng.streamList.RemoveByTransID(sipctx.Tx.Key())
	}
}

// Invite请求消息处理业务入口
func (c *Client) AckHandler(sipctx *sip.Context) {
	var (
		err              error
		rtpInfoReq       *zlm.GetRTPInfoRequest
		rtpActiveSendReq *zlm.SendRTPRequest
		infoResp         *zlm.GetRTPInfoResponse
		invPlayRes       *InvitePlayRes
		msModelInput     *gb.GbMediaServerPlayInput
	)
	//Ack后推流
	g.Log().Info(c.ctx, "ack recieved:", sipctx.Request.StartLine())

	invPlayRes, _ = c.mng.streamList.InviteTransMap.Load(sipctx.Tx.Key())

	if invPlayRes == nil {
		g.Log().Info(c.ctx, "invPlayRes load fail. key:", sipctx.Tx.Key())
		return
	}
	// 控制流媒体流向上发送
	// 负载均衡获取的流媒体服务信息
	msModelInput = &gb.GbMediaServerPlayInput{
		Ports: invPlayRes.playRes.MediaServer.Ports,
		Model: invPlayRes.playRes.MediaServer.Model,
	}

	// UDP时，推流服务RTCP默认会开启
	_, isPassive := invPlayRes.inviteSDP.GetLocalPushMode()
	if !isPassive {
		//主动连接推流模式，这里处理了国标上级UDP和TCP-Passive两种模式
		rtpActiveSendReq = &zlm.SendRTPRequest{ //该方法支持udp主动，tcp主动
			VHost:   consts.StreamVHost,
			App:     consts.StreamAPP,
			Stream:  invPlayRes.playRes.StreamId,
			SSRC:    invPlayRes.ssrc, //使用域内同一管理ssrc
			DstUrl:  invPlayRes.inviteSDP.RecvSdpIp,
			DstPort: invPlayRes.inviteSDP.MVideo.RecvSdpPort,
			IsUdp:   invPlayRes.inviteSDP.IsUdp(), //媒体服务用该参数决策是tcp还是udp
		}

		g.Log().Info(c.ctx, "ack SendRTPRequest", rtpActiveSendReq)

		rtpInfoReq = &zlm.GetRTPInfoRequest{
			StreamID: invPlayRes.playRes.StreamId,
		}

		// 注册流通知观察者
		service.ZlmWebHook().AddStreamObserver(c.ctx, gzlm.StreamArriveEvent{
			Stream:   invPlayRes.playRes.StreamId,
			ServerID: msModelInput.Model.ServerId},
			invPlayRes.streamChan)

		infoResp, err = service.NodeManager().GetRtpInfo(c.ctx, msModelInput, rtpInfoReq)
		if err != nil {
			g.Log().Error(c.ctx, "GetRtpInfo error:", err)
			return
		}

		if infoResp.Exist {
			g.Log().Info(c.ctx, "StartSendRtp by ack ms ip", msModelInput.Model.MediaServer.Ip)
			//流已注册，开始推流
			c.StartSendRtp(sipctx, invPlayRes, msModelInput, rtpActiveSendReq)
			//流已到，不需要等了
			service.ZlmWebHook().DeleteStreamObserver(c.ctx, gzlm.StreamArriveEvent{
				Stream:   invPlayRes.playRes.StreamId,
				ServerID: msModelInput.Model.ServerId},
			)
			//该StreamId对象Invite整个流程结束了
			c.mng.streamList.RemoveInviteProcess(invPlayRes.playRes.StreamId)
		} else {
			g.Log().Info(c.ctx, "stream not exit when acked, wait stream...")
			go c.waitStreamRegister(sipctx, invPlayRes, msModelInput, rtpActiveSendReq)
		}
	} else {
		//被动连接推流
		g.Log().Info(c.ctx, "Ack active localPushMode.")
		//TODO：tcp主动需要在Inivte处，等待下级流到，StartSendRtpPassive创建推流服务端，在给上级回复200OK
	}
}
