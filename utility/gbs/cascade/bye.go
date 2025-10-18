// @Copyright  Copyright (c) 2025 YC
// @Author  YC <411249048@qq.com>
// @License MIT
package cascade

import (
	"gbsgf/internal/consts"
	"gbsgf/internal/model/gb"
	"gbsgf/internal/service"
	"gbsgf/utility/gbs/sip"
	"gbsgf/utility/zlm"

	"github.com/gogf/gf/v2/frame/g"
)

// Invite请求消息处理
func (c *Client) ByeHandler(sipctx *sip.Context) {
	var (
		err          error
		resp         *zlm.StopSendRTPResponse
		invPlayRes   *InvitePlayRes
		msModelInput *gb.GbMediaServerPlayInput
	)

	g.Log().Info(c.ctx, "ByeHandler ", sipctx.DeviceID)
	//先回复200 OK
	sipctx.String(sip.StatusOK, sip.StatusText(sip.StatusOK))

	invPlayRes, ok := c.mng.streamList.InviteTransMap.Load(sipctx.Tx.Key())
	if ok {
		//Bye指令，找到则移除
		c.mng.streamList.RemoveByTransID(sipctx.Tx.Key())
	} else {
		g.Log().Info(c.ctx, "invPlayRes load fail. key:", sipctx.Tx.Key())
		return
	}

	// 负载均衡获取的流媒体服务信息
	msModelInput = &gb.GbMediaServerPlayInput{
		Ports: invPlayRes.playRes.MediaServer.Ports,
		Model: invPlayRes.playRes.MediaServer.Model,
	}

	// 构建RTP请求参数
	rtpReq := &zlm.StopSendRTPRequest{
		VHost:  consts.StreamVHost,
		App:    consts.StreamAPP,
		Stream: invPlayRes.playRes.StreamId,
		SSRC:   invPlayRes.ssrc, //一定要指定具体ssrc
	}

	g.Log().Info(c.ctx, "StopSendRtp StreamId", invPlayRes.playRes.StreamId)

	resp, err = service.NodeManager().StopSendRtp(c.ctx, msModelInput, rtpReq)

	if err != nil {
		g.Log().Error(c.ctx, "StopSendRtp error", err)
		return
	}

	g.Log().Info(c.ctx, "StopSendRtp success", "Code:", resp.Code, "Msg:", resp.Msg)
}
