// @Copyright  Copyright (c) 2025 YC
// @Author  YC <411249048@qq.com>
// @License MIT
package gbs

import (
	"gbsgf/utility/gbs/common"
	"gbsgf/utility/gbs/sip"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
)

// 移动位置Notify处理
func (gbstk *GBStack) sipNotifyMobilePosition(ctx *sip.Context) {
	var (
		notify     common.MobilePositionNotifyBody
		subserSpec *common.UPSubscriberInfo
	)
	g.Log().Info(gbstk.ctx, ctx.Request.Body())

	subsKey := ctx.Tx.Key()
	subser := gbstk.sipsvr.GetSubserByKey(subsKey)
	if subser == nil {
		//订阅不存在了
		g.Log().Error(gbstk.ctx, "subser == nil subsKey", subsKey)
		ctx.String(sip.StatusSubscriptionDoesNotExist, sip.StatusText(sip.StatusSubscriptionDoesNotExist))
		return
	}

	subscriptionState, _ := ctx.Request.SubscriptionState()
	if subscriptionState == nil {
		//标准要求头部要有这个
		ctx.String(sip.StatusBadRequest, "No subscriptionState header")
		return
	}

	subserSpec = subser.(*common.UPSubscriberInfo)
	if subserSpec.SubsType == common.SubscriberTypeCascade {
		//上级推送
		res, _ := subserSpec.NotifyProxy.DownNotifyMobilePosition(subserSpec, ctx.Request)
		ctx.String(res.SipCode, res.Msg)
	} else {
		if subscriptionState.State == sip.SubscriptionStateActive {
			if err := sip.XMLDecode(ctx.Request.Body(), &notify); err != nil {
				ctx.Log.Error("Notify Unmarshal xml err", "err", err)
				ctx.String(sip.StatusBadRequest, "xml parse error") //发送回复
				return
			}
			//TODO: 本级通知业务

			ctx.String(sip.StatusOK, "OK")
		} else {
			//P.2.1.2.3 取消订阅
			//subscription-state头域为terminated的 NOTIFY 消息主动结束订阅,NOTIFY
			//消息体可为空,订阅方接收到该消息后回复200OK 响应
			//SubscriptionStateTerminated状态的订阅删除，是在协议栈内部实现的
			g.Log().Error(gbstk.ctx, "subscriptionState = ", subscriptionState.State)
			ctx.String(sip.StatusOK, "OK")
		}
	}
}

// 主动订阅
func (gbstk *GBStack) subcribeMobilePosition(subser *common.UPSubscriberInfo, subObj *common.MobilePositionSubcribeInfo) (*sip.DownRequestResult, error) {
	var (
		subsTarget   Targeter
		subsDeviceID string
	)
	//check device status
	checkRes, dev, err := gbstk.svr.memoryCache.CheckRequestDeviceStatus(subObj.DeviceID)
	if err != nil {
		return checkRes, err
	}

	if subObj.ChannelID != "" {
		//通道不为空，则是订阅通道，否则是订阅设备
		//得到下级设备的连接
		subsTarget = NewTargetChannelFromDev(subObj.ChannelID, dev)
		subsDeviceID = subObj.ChannelID
	} else {
		subsTarget = dev
		subObj.ChannelID = subObj.DeviceID
	}

	g.Log().Info(gbstk.ctx, "send subscibe request: DeviceID", subObj.DeviceID, "ChannelID", subObj.ChannelID)
	subsBodyStr := sip.GetMobilePositionSubsReqXML(subsDeviceID, subObj.SN, subObj.Interval)
	//这里面发送请求的时候已经创建了CallID，回复的时候肯定也是这个CallID
	tx, err := gbstk.svr.wrapRequest(subsTarget, sip.MethodSubscribe, &sip.ContentTypeSDP, []byte(subsBodyStr), func(r *sip.Request) {
		r.AppendHeader(&sip.EventHeader{
			EventType: sip.SubscribeCmdTypeMobilePosition,
			Params:    sip.NewParams(), //参数先不加
		})
		expirePtr := sip.Expires(subser.Expires)
		r.AppendHeader(&expirePtr)
	})
	if err != nil {
		g.Log().Error(gbstk.ctx, "sipResponse error ", err)
		res := &sip.DownRequestResult{
			SipCode: sip.StatusBadGateway,
			Msg:     sip.StatusText(sip.StatusBadGateway),
		}
		return res, err
	}
	//创建订阅对象时使用
	tx.SetTag(subObj)

	resp, err := sipResponse(tx)
	if err != nil {
		g.Log().Error(gbstk.ctx, "sipResponse error", err)
		res := &sip.DownRequestResult{
			SipCode: sip.StatusServerTimeout,
			Msg:     sip.StatusText(sip.StatusServerTimeout),
		}
		return res, err
	}
	g.Log().Info(gbstk.ctx, "sipResponse: ", resp.StartLine())

	if resp.StatusCode() != sip.StatusOK {
		g.Log().Error(gbstk.ctx, "sipResponse not expected 200", resp.StartLine(), err)
		res := &sip.DownRequestResult{
			SipCode: resp.StatusCode(),
			Msg:     sip.StatusText(resp.StatusCode()),
		}
		return res, gerror.New("sipResponse not expected 200")
	}

	res := &sip.DownRequestResult{
		CallID:  tx.Key(), //成功了，才返回会话ID
		SipCode: resp.StatusCode(),
		Msg:     sip.StatusText(resp.StatusCode()),
	}

	return res, nil
}

// 上级续订
func (gbstk *GBStack) upResubcribeMobilePosition(subs *sip.Subscribe, subObj *common.MobilePositionSubcribeInfo) (*sip.DownRequestResult, error) {
	//check device status
	checkTes, _, err := gbstk.svr.memoryCache.CheckRequestDeviceStatus(subObj.DeviceID)
	if err != nil {
		return checkTes, err
	}

	subsBodyStr := sip.GetMobilePositionSubsReqXML(subObj.ChannelID, subObj.SN, subObj.Interval)
	subs.Req().SetBody([]byte(subsBodyStr), true)
	//发送续订请求
	tx, err := gbstk.sipsvr.Request(subs.Req())
	if err != nil {
		g.Log().Error(gbstk.ctx, "sipResponse error ", err)
		res := &sip.DownRequestResult{
			SipCode: sip.StatusBadGateway,
			Msg:     sip.StatusText(sip.StatusBadGateway),
		}
		return res, err
	}

	resp, err := sipResponse(tx)
	if err != nil {
		g.Log().Error(gbstk.ctx, "sipResponse error", err)
		res := &sip.DownRequestResult{
			SipCode: sip.StatusServerTimeout,
			Msg:     sip.StatusText(sip.StatusServerTimeout),
		}
		return res, err
	}
	g.Log().Info(gbstk.ctx, "sipResponse: ", resp.StartLine())

	if resp.StatusCode() != sip.StatusOK {
		g.Log().Error(gbstk.ctx, "sipResponse not expected 200", resp.StartLine(), err)
		res := &sip.DownRequestResult{
			SipCode: resp.StatusCode(),
			Msg:     sip.StatusText(resp.StatusCode()),
		}
		return res, gerror.New("sipResponse not expected 200")
	}

	res := &sip.DownRequestResult{
		CallID:  tx.Key(), //成功了，才返回会话ID
		SipCode: resp.StatusCode(),
		Msg:     sip.StatusText(resp.StatusCode()),
	}

	return res, nil
}

// 本级续订逻辑(由协议栈自动触发)
func (gbstk *GBStack) localResubcribeMobilePosition(subs *sip.Subscribe) (*sip.DownRequestResult, error) {
	//业务数据，就在业务方法中处理
	tag := subs.Tag()
	subObj := tag.(*common.MobilePositionSubcribeInfo)

	//check device status
	checkTes, _, err := gbstk.svr.memoryCache.CheckRequestDeviceStatus(subObj.DeviceID)
	if err != nil {
		return checkTes, err
	}

	subObj.SN = sip.GetNewSN()
	//续订沿用前一次订阅数据，修改配置主动重新发起订阅即可
	subsBodyStr := sip.GetMobilePositionSubsReqXML(subObj.ChannelID, subObj.SN, subObj.Interval)
	subs.Req().SetBody([]byte(subsBodyStr), true)
	//发送续订请求
	tx, err := gbstk.sipsvr.Request(subs.Req())
	if err != nil {
		g.Log().Error(gbstk.ctx, "sipResponse error ", err)
		res := &sip.DownRequestResult{
			SipCode: sip.StatusBadGateway,
			Msg:     sip.StatusText(sip.StatusBadGateway),
		}
		return res, err
	}
	tx.SetTag(tag) //续订时也设置附加值

	resp, err := sipResponse(tx)
	if err != nil {
		g.Log().Error(gbstk.ctx, "sipResponse error", err)
		res := &sip.DownRequestResult{
			SipCode: sip.StatusServerTimeout,
			Msg:     sip.StatusText(sip.StatusServerTimeout),
		}
		return res, err
	}
	g.Log().Info(gbstk.ctx, "sipResponse: ", resp.StartLine())

	if resp.StatusCode() != sip.StatusOK {
		g.Log().Error(gbstk.ctx, "sipResponse not expected 200", resp.StartLine(), err)
		res := &sip.DownRequestResult{
			SipCode: resp.StatusCode(),
			Msg:     sip.StatusText(resp.StatusCode()),
		}
		return res, gerror.New("sipResponse not expected 200")
	}

	res := &sip.DownRequestResult{
		CallID:  tx.Key(), //成功了，才返回会话ID
		SipCode: resp.StatusCode(),
		Msg:     sip.StatusText(resp.StatusCode()),
	}

	return res, nil
}

// 订阅解除
func (gbstk *GBStack) unsubcribeMobilePosition(subs *sip.Subscribe) (*sip.DownRequestResult, error) {
	tag := subs.Tag()
	subObj := tag.(*common.MobilePositionSubcribeInfo)
	//check device status
	checkTes, _, err := gbstk.svr.memoryCache.CheckRequestDeviceStatus(subObj.DeviceID)
	if err != nil {
		return checkTes, err
	}
	subsBodyStr := sip.GetMobilePositionSubsReqXML(subObj.ChannelID, sip.GetNewSN(), subObj.Interval)
	subs.Req().SetBody([]byte(subsBodyStr), true)

	//发送取消订阅请求
	tx, err := gbstk.sipsvr.Request(subs.Req())
	if err != nil {
		g.Log().Error(gbstk.ctx, "sipResponse error ", err)
		res := &sip.DownRequestResult{
			SipCode: sip.StatusBadGateway,
			Msg:     sip.StatusText(sip.StatusBadGateway),
		}
		return res, err
	}

	resp, err := sipResponse(tx)
	if err != nil {
		g.Log().Error(gbstk.ctx, "sipResponse error", err)
		res := &sip.DownRequestResult{
			SipCode: sip.StatusServerTimeout,
			Msg:     sip.StatusText(sip.StatusServerTimeout),
		}
		return res, err
	}
	g.Log().Info(gbstk.ctx, "sipResponse: ", resp.StartLine())

	if resp.StatusCode() != sip.StatusOK {
		g.Log().Error(gbstk.ctx, "sipResponse not expected 200", resp.StartLine(), err)
		res := &sip.DownRequestResult{
			SipCode: resp.StatusCode(),
			Msg:     sip.StatusText(resp.StatusCode()),
		}
		return res, gerror.New("sipResponse not expected 200")
	}

	res := &sip.DownRequestResult{
		CallID:  tx.Key(), //成功了，才返回会话ID
		SipCode: resp.StatusCode(),
		Msg:     sip.StatusText(resp.StatusCode()),
	}

	return res, nil
}
