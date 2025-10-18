// @Copyright  Copyright (c) 2025 YC
// @Author  YC <411249048@qq.com>
// @License MIT
package gbs

import (
	"fmt"
	"gbsgf/internal/model/gb"
	"gbsgf/utility/gbs/common"
	"gbsgf/utility/gbs/sip"

	"github.com/gogf/gf/v2/frame/g"
)

// PTZ命令字符串
// 参数分别对应：命令码、参数1、参数2、组合码
func CalcCmdString(cmdCode, p1, p2, p3 int) string {
	var builder string

	// 起始固定前缀
	builder = "A50F01"

	// 追加命令码
	builder += fmt.Sprintf("%02X", cmdCode)

	// 追加参数1
	builder += fmt.Sprintf("%02X", p1)

	// 追加参数2
	builder += fmt.Sprintf("%02X", p2)

	// 追加处理后的组合码
	builder += fmt.Sprintf("%02X", p3<<4)

	// 计算校验码
	checkCode := (0xA5 + 0x0F + 0x01 + cmdCode + p1 + p2 + (p3 << 4)) % 0x100
	builder += fmt.Sprintf("%02X", checkCode)

	return builder
}

func (gbstk *GBStack) PtzCtrl(in *gb.GbChannelPTZInput) (err error) {
	dev, ok := gbstk.svr.memoryCache.Load(in.DeviceID)
	if !ok {
		return common.ErrDeviceOffline
	}

	cmdStr := CalcCmdString(in.CmdCode, in.Param1, in.Param2, in.Param3)
	ptzCtrXml, _ := sip.GetPtzCtrlXML(in.ChannelID, cmdStr)

	inviteTarget := NewTargetChannelFromDev(in.ChannelID, dev)
	//往设备通道Invite
	g.Log().Info(gbstk.ctx, "ChannelID", in.ChannelID, "send ptz request: ", ptzCtrXml)
	tx, err := gbstk.svr.wrapRequest(inviteTarget, sip.MethodMessage, &sip.ContentTypeXML, ptzCtrXml)
	if _, err = sipResponse(tx); err != nil {
		g.Log().Error(gbstk.ctx, "sipResponse error", err)
	}
	return
}
