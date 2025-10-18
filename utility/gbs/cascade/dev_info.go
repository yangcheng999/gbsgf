// @Copyright  Copyright (c) 2025 YC
// @Author  YC <411249048@qq.com>
// @License MIT
package cascade

import (
	"gbsgf/utility/gbs/common"
	"gbsgf/utility/gbs/sip"

	"github.com/gogf/gf/v2/frame/g"
)

type MessageDeviceInfoRequestBody struct {
	CmdType  string `xml:"CmdType"`
	SN       int64  `xml:"SN"`
	DeviceID string `xml:"DeviceID"`
}

func (c *Client) reportDevInfo(sipctx *sip.Context) {
	//先回复200 OK
	sipctx.String(sip.StatusOK, "OK")
	g.Log().Info(c.ctx, "recieved dev request:", sipctx.Request.StartLine())

	var msg MessageDeviceInfoRequestBody
	if err := sip.XMLDecode(sipctx.Request.Body(), &msg); err != nil {
		g.Log().Info(c.ctx, "reportDevInfo XMLDecode err", err)
		sipctx.String(sip.StatusBadRequest, common.ErrXMLDecode.Error())
		return
	}

	// 构建需要编码的数据
	data := common.MessageDeviceInfoResponse{
		CmdType:    sip.CmdTypeDeviceInfo,
		SN:         msg.SN,
		DeviceID:   msg.DeviceID,
		DeviceName: "测试下级",
		Model:      "gbsgf",
		Firmware:   "gbsgf",
		Result:     "OK",
	}

	// 编码为XML
	result, err := sip.XMLEncode(data)
	if err != nil {
		g.Log().Error(c.ctx, "XML编码失败", err)
		return
	}

	g.Log().Info(c.ctx, "send catalog info:", result)
	tx, err := c.wrapRequest(sip.MethodMessage, &sip.ContentTypeXML, result)
	_, err = sipResponse(tx)
	if err != nil {
		g.Log().Error(c.ctx, "发送设备信息回复失败", err)
		return
	}
}
