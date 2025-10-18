// @Copyright  Copyright (c) 2025 YC
// @Author  YC <411249048@qq.com>
// @License MIT
package cascade

import (
	"gbsgf/internal/model/gb"
	"gbsgf/internal/service"
	"gbsgf/utility/gbs/common"
	"gbsgf/utility/gbs/sdp"
	"gbsgf/utility/gbs/sip"
	"sync"
	"time"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
)

// Invite请求消息处理
func (c *Client) InviteHandler(sipctx *sip.Context) {
	var (
		resp        *sip.Response
		err         error
		respOK      bool = false //是否返回了200 OK
		getOK       bool
		newPushSSRC string
	)
	//点播外域播放请求
	g.Log().Info(c.ctx, " invite request recieved: ", sipctx.Request.StartLine(), sipctx.Request.Body())
	//解析协议和SDP文本，得到上级要播放的通道，映射得到下级设备通道
	sdpMessage, err := sdp.Decode(sipctx.Request.Body())
	if err != nil {
		//SIP会话过程中，一旦有错误发生，也给对方合适的回复
		g.Log().Error(c.ctx, "sdp parse error:", err)
		//回复Bad request
		resp = sip.NewResponseFromRequest("", sipctx.Request, sip.StatusBadRequest, sip.StatusText(sip.StatusBadRequest), nil)
		_ = sipctx.Tx.Respond(resp)
		return
	}

	g.Log().Info(c.ctx, "invite send 100 Trying")
	resp = sip.NewResponseFromRequest("", sipctx.Request, sip.StatusTrying, sip.StatusText(sip.StatusTrying), nil)
	_ = sipctx.Tx.Respond(resp)

	sdpModel, err := common.ParseSDP(sdpMessage)
	if err != nil {
		g.Log().Error(c.ctx, "ParseSDP error", err)
		//StatusBadRequest
		resp = sip.NewResponseFromRequest("", sipctx.Request, sip.StatusBadRequest, err.Error(), nil)
		_ = sipctx.Tx.Respond(resp)
		return
	}

	//图 F.2 外域设备媒体流SSRC处理流程示意图，上级点播带的SSRC应该被忽略，由本域生成管理
	//inviteSSRC := sdpMessage.SSRC
	if sipctx.Request.Recipient() == nil || sipctx.Request.Recipient().FUser == nil {
		g.Log().Error(c.ctx, "The Recipient information is incomplete.")
		//StatusBadRequest
		resp = sip.NewResponseFromRequest("", sipctx.Request, sip.StatusBadRequest,
			"The Recipient information is incomplete.", nil)
		_ = sipctx.Tx.Respond(resp)
		return
	}
	inviteChannelId := sipctx.Request.Recipient().FUser.String()

	g.Log().Info(c.ctx, "recvSdpIp", sdpModel.RecvSdpIp, "recvSdpPort", sdpModel.MVideo.RecvSdpPort,
		"inviteChannelId", inviteChannelId)

	linkedModel, err := service.PlatformCh().GetOneByReportChannelId(c.ctx, c.platformInfo.ID, inviteChannelId)
	if linkedModel == nil || err != nil {
		g.Log().Error(c.ctx, "GetOneByReportChannelId error:", err)
		resp := sip.NewResponseFromRequest("", sipctx.Request, sip.StatusNotFound, sip.StatusText(sip.StatusNotFound), nil)
		_ = sipctx.Tx.Respond(resp)
		return
	}

	// 执行下级播放的流程，得到流的信息（流ID，ssrc等）
	// 下级推流方式，还是由本级设备配置决定，并非所有平台支持度都完整和一致
	playInput := &gb.GbChannelPlayInput{
		//TODO：本地规划替换
		DeviceID:        linkedModel.LinkedRootId,
		ChannelID:       linkedModel.LinkedDeviceId,
		StreamMainOrSub: sdpModel.MainOrSub,
		OperationType:   sdpModel.PlayName,         //上级决定播放的类型
		StartTimestamp:  sdpModel.StartTime.Unix(), //回放用
		EndTimestamp:    sdpModel.EndTime.Unix(),
	}

	if sdpModel.PlayName == common.SDPPlay {
		//不让实时流产生并发请求操作
		streamInfo := &common.StreamInfo{
			Type:            common.ConvSDPNameToStreamType(sdpModel.PlayName),
			DeviceId:        playInput.DeviceID,
			ChannelId:       playInput.ChannelID,
			StreamMainOrSub: playInput.StreamMainOrSub,
			StartTimestamp:  playInput.StartTimestamp,
			EndTimestamp:    playInput.EndTimestamp,
		}
		streamId := common.GenRealStreamID(streamInfo)

		canFlag := c.mng.streamList.CanProcessInvite(streamId)
		if !canFlag {
			//该streamId的Invite操作在执行中...
			resp := sip.NewResponseFromRequest("", sipctx.Request, sip.StatusBusyHere, playInput.ChannelID+" too many invite", nil)
			_ = sipctx.Tx.Respond(resp)
			return
		}

		defer func() {
			if !respOK {
				//后面执行又发生了错误，没有执行返回200OK，所以Ack也不会发生了，结束Invite流程
				c.mng.streamList.RemoveInviteProcess(streamId)
			}
		}()
	}

	//这里可能是播放域内相机或者其他域管理的相机
	playRes, err := service.Channel().ChannelPlay(c.ctx, playInput)
	if err != nil {
		g.Log().Error(c.ctx, "ChannelPlay error:", err)
		resp := sip.NewResponseFromRequest("", sipctx.Request,
			playRes.SipRes.SipCode, playRes.SipRes.Msg, nil)
		_ = sipctx.Tx.Respond(resp)
		return
	}

	if sdpModel.PlayName == common.SDPPlay {
		newPushSSRC, getOK = c.mng.realSSRCPool.Get() //图 F.2 域内管理ssrc，用于向上推流
		ssrcUsedCount := c.mng.realSSRCPool.Used()
		g.Log().Info(c.ctx, "cascade real ssrc used count =", ssrcUsedCount)
		if !getOK {
			g.Log().Error(c.ctx, "cascade real ssrc get fail")
			resp = sip.NewResponseFromRequest("", sipctx.Request, sip.StatusBusyHere, "cascade too many streams", nil)
			_ = sipctx.Tx.Respond(resp)
			err = gerror.New("cascade real ssrc get fail")
			return
		}
	} else {
		newPushSSRC, getOK = c.mng.playbackSSRCPool.Get() //图 F.2 域内管理ssrc，用于向上推流
		ssrcUsedCount := c.mng.playbackSSRCPool.Used()
		g.Log().Info(c.ctx, "cascade playback ssrc used count =", ssrcUsedCount)
		if !getOK {
			g.Log().Error(c.ctx, "cascade playback ssrc get fail")
			resp = sip.NewResponseFromRequest("", sipctx.Request, sip.StatusBusyHere, "cascade too many streams", nil)
			_ = sipctx.Tx.Respond(resp)
			err = gerror.New("cascade playback ssrc get fail")
			return
		}
	}

	//根据Invite的SDP内容，创建回复200OK的SDP
	sdpMsg := common.CreateRespSDP(sdpModel, &common.CreateRespSdpUserInfo{
		UserName:     c.cfg.Id,
		Address:      c.cfg.IP,
		ConnectionIP: playRes.SdpIP,
		SSRC:         newPushSSRC,
	})

	// appending message to session
	body := sdpMsg.Append(nil).AppendTo(nil)

	g.Log().Info(c.ctx, "invite send 200 OK + SDP")
	//200 OK + SDP
	resp = sip.NewResponseFromRequest("", sipctx.Request, sip.StatusOK, "OK", body)

	invPlayRes := &InvitePlayRes{
		playRes:      playRes,     //下级播放结果
		resp:         resp,        //用于主动发送Bye
		ssrc:         newPushSSRC, //用于推流
		transId:      sipctx.Tx.Key(),
		inviteSDP:    sdpModel,
		createTime:   time.Now(),
		cli:          c,                 //可以通过结果找到连接主体
		streamChan:   make(chan int, 1), //流通知
		streamRwm:    &sync.RWMutex{},   //流列表操作要同步
		streamClosed: false,             //流是否被关闭了，防止重复关闭通道引发Panic
	}

	//播放结果保存，Ack那边会获取并处理
	g.Log().Info(c.ctx, "Store PlayRes:", inviteChannelId)

	c.mng.streamList.AddStream(invPlayRes)

	//等保存好结果再发送，保证在Ack之前处理完
	err = sipctx.Tx.Respond(resp)

	if err != nil {
		respOK = true //成功返回了200OK
	}

	return
}
