// @Copyright  Copyright (c) 2025 YC
// @Author  YC <411249048@qq.com>
// @License MIT
package gbs

import (
	"gbsgf/internal/model/gb"
	"gbsgf/internal/service"
	"gbsgf/utility/gbs/common"
	"gbsgf/utility/gbs/sip"

	"github.com/gogf/gf/v2/frame/g"
)

// QueryDeviceInfo 设备信息查询请求
func (gbstk *GBStack) QueryDeviceInfo(ctx *sip.Context) {
	deviceInfoXML, _ := sip.GetDeviceInfoXML(ctx.DeviceID)
	tx, err := ctx.SendRequest(sip.MethodMessage, deviceInfoXML)
	if err != nil {
		g.Log().Error(gbstk.ctx, "sipDeviceInfo", "err", err)
		return
	}
	if _, err := sipResponse(tx); err != nil {
		g.Log().Error(gbstk.ctx, "sipResponse", "err", err)
		return
	}
}

// sipMessageDeviceInfo 设备信息查询应答
// GB/T28181 91 页 A.2.6.5
func (gbstk *GBStack) sipMessageDeviceInfo(ctx *sip.Context) {
	var msg common.MessageDeviceInfoResponse
	if err := sip.XMLDecode(ctx.Request.Body(), &msg); err != nil {
		g.Log().Info(gbstk.ctx, "sipMessageDeviceInfo err", err)
		ctx.String(sip.StatusBadRequest, common.ErrXMLDecode.Error())
		return
	}

	g.Log().Info(gbstk.ctx, "sipMessageDeviceInfo recieved: ", ctx.Request.Body())
	err := service.Device().UpdateGBDeviceInfo(gbstk.ctx, &gb.GbDeviceDeviceInfoInput{
		DeviceID:     msg.DeviceID,
		DeviceName:   msg.DeviceName,
		Manufacturer: msg.Manufacturer,
		Model:        msg.Model,
		Firmware:     msg.Firmware,
	})
	if err != nil {
		ctx.Log.Error("UpdateGBDeviceInfo", "err", err, "device_id", msg.DeviceID)
		ctx.String(500, "server db error")
		return
	}

	ctx.String(sip.StatusOK, "OK")
}
