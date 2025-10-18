// @Copyright  Copyright (c) 2025 YC
// @Author  YC <411249048@qq.com>
// @License MIT
package gbs

import (
	"gbsgf/utility/gbs/sip"

	"github.com/gogf/gf/v2/frame/g"
)

// MessageNotify 心跳包xml结构
type MessageNotify struct {
	CmdType  string `xml:"CmdType"`
	SN       int    `xml:"SN"`
	DeviceID string `xml:"DeviceID"`
	Status   string `xml:"Status"`
	Info     string `xml:"Info"`
}

func (gbstk *GBStack) sipMessageKeepalive(ctx *sip.Context) {
	var msg MessageNotify
	g.Log().Info(gbstk.ctx, "MessageKeepalive:", ctx.Request.Body())
	if err := sip.XMLDecode(ctx.Request.Body(), &msg); err != nil {
		ctx.Log.Error("Message Unmarshal xml err", "err", err)
		return
	}

	memDev, _ := gbstk.svr.memoryCache.Load(msg.DeviceID)
	if memDev == nil || !memDev.IsOnline {
		g.Log().Info(gbstk.ctx, "ignore. device is offline, need to register", msg.DeviceID)
		//防止下级把回复都当作有效保活，为了触发下级重新注册，这里不回
		//ctx.String(sip.StatusForbidden, sip.StatusText(sip.StatusForbidden))
		return
	}

	//变更状态
	gbstk.svr.memoryCache.UpdateKeepaliveTime(msg.DeviceID)

	ctx.String(sip.StatusOK, sip.StatusText(sip.StatusOK))
}
