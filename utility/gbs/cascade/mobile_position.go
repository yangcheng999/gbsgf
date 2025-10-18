// @Copyright  Copyright (c) 2025 YC
// @Author  YC <411249048@qq.com>
// @License MIT
package cascade

import (
	"gbsgf/utility/gbs/common"
	"gbsgf/utility/gbs/sip"

	"github.com/gogf/gf/v2/frame/g"
)

type SubscribeMobilePositionRequestBody struct {
	CmdType  string `xml:"CmdType"`  // 命令类型，固定为"MobilePosition"
	SN       int64  `xml:"SN"`       // 命令序列号，最小值为1
	DeviceID string `xml:"DeviceID"` // 订阅设备编号
	Interval int    `xml:"Interval"` // 订阅周期
}

// 处理移动订阅请求
func (c *Client) handleMobilePositionSubscribe(subsctx *sip.SubsReqContext) bool {
	var (
		msg    SubscribeMobilePositionRequestBody
		subser *common.UPSubscriberInfo
	)
	if err := sip.XMLDecode(subsctx.Request.Body(), &msg); err != nil {
		g.Log().Info(c.ctx, "handleMobilePositionSubscribe err", err)
		subsctx.String(sip.StatusBadRequest, common.ErrXMLDecode.Error())
		return false
	}

	upCallID := subsctx.Tx.Key()
	oldSubser := c.sipUac.GetSubserByKey(upCallID)
	if oldSubser != nil {
		//是续订，已记录订阅者信息
		subser = oldSubser.(*common.UPSubscriberInfo)
		subser.SN = msg.SN //续订的话，会话不变，SN会变
	} else {
		//新订阅
		subser = &common.UPSubscriberInfo{
			SubsType:    common.SubscriberTypeCascade,
			PlatGbId:    c.params.PlatformGbId,
			PlatId:      c.params.PlatId,
			CallID:      upCallID,
			DeviceID:    msg.DeviceID,
			SN:          msg.SN, //用于上报时替换
			Expires:     subsctx.Expires,
			NotifyProxy: c, //用于接收通知信息
		}
	}

	//向下级发送订阅请求
	mb := &common.MobilePositionSubcribeInfo{
		ChannelID: msg.DeviceID, // 先处理上级订阅通道
		SN:        msg.SN,       // 放到这里下面也会被替换掉，暂时无用
		Interval:  msg.Interval,
	}

	res, err := c.subsProxy.UPSubscribeMobilePosition(subser, mb)
	subsctx.String(res.SipCode, res.Msg)
	if err != nil {
		g.Log().Info(c.ctx, "UPSubscribeMobilePosition err", err)
		return false
	} else {
		c.sipUac.SetSubserByKey(upCallID, subser)
		return true
	}
}

// 取消移动订阅请求
func (c *Client) handleMobilePositionUnsubscribe(subsctx *sip.SubsReqContext) bool {
	var (
		msg    SubscribeMobilePositionRequestBody
		subser *common.UPSubscriberInfo
	)
	//取消也带详细消息体
	if err := sip.XMLDecode(subsctx.Request.Body(), &msg); err != nil {
		g.Log().Info(c.ctx, "handleMobilePositionUnsubscribe err", err)
		subsctx.String(sip.StatusBadRequest, common.ErrXMLDecode.Error())
		return false
	}

	upCallID := subsctx.Tx.Key()
	oldSubser := c.sipUac.GetSubserByKey(upCallID)
	if oldSubser != nil {
		//取消订阅
		subser = oldSubser.(*common.UPSubscriberInfo)
		subser.SN = msg.SN //续订的话，会话不变，SN会变
	} else {
		//订阅对象已不存在，当作取消成功
		subsctx.String(sip.StatusOK, "OK")
		return true
	}
	//向下级发送订阅请求

	mb := &common.MobilePositionSubcribeInfo{
		ChannelID: msg.DeviceID, //TODO：先处理上级订阅通道
		SN:        msg.SN,       //放到这里下面也会被替换掉，暂时无用
		Interval:  msg.Interval,
	}

	res, err := c.subsProxy.UPUnsubscribeMobilePosition(subser, mb)
	subsctx.String(res.SipCode, res.Msg)
	if err != nil {
		g.Log().Info(c.ctx, "UPSubscribeMobilePosition err", err)
		//这里返回false，不影响订阅对象的释放
		return false
	}

	return true
}
