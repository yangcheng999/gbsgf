// @Copyright  Copyright (c) 2025 YC
// @Author  YC <411249048@qq.com>
// @License MIT
package cascade

import (
	"gbsgf/utility/gbs/common"
	"gbsgf/utility/gbs/sip"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
)

// 下级订阅通知
func (c *Client) DownNotifyMobilePosition(subser *common.UPSubscriberInfo, notifyReq *sip.Request) (res *sip.DownRequestResult, err error) {
	//找到上级订阅对象
	var (
		notify            common.MobilePositionNotifyBody
		notifyUP          common.MobilePositionNotifyBody
		subscriptionState *sip.SubscriptionStateHeader
		notifyBody        []byte
		subs              *sip.Subscribe
		resp              *sip.Response
	)

	//订阅已不在，不用推送
	subs = c.sipUac.GetSubs(subser.CallID)
	if subs == nil {
		res = &sip.DownRequestResult{
			SipCode: sip.StatusSubscriptionDoesNotExist,
			Msg:     sip.StatusText(sip.StatusSubscriptionDoesNotExist),
		}
		g.Log().Error(c.ctx, "up subs not exit")
		return res, gerror.New("up subs not exit")
	}

	defer func() {
		if subscriptionState.State != sip.SubscriptionStateTerminated {
			if notifyBody == nil {
				g.Log().Error(c.ctx, "NotifyMobilePosition notifyBody is null")
				return
			}
		}
		//进行wrapRequest Notify
		tx, err := c.wrapNotifyRequestBySubscribeReq(subs.Req(), notifyReq, notifyBody,
			func(r *sip.Request) {
				r.AppendHeader(&sip.EventHeader{
					EventType: sip.SubscribeCmdTypeMobilePosition,
					Params:    sip.NewParams(),
				})
				r.AppendHeader(&sip.SubscriptionStateHeader{
					State:  subscriptionState.State,
					Params: subscriptionState.Params,
				})
			})
		resp, err = sipResponse(tx)
		if err != nil {
			g.Log().Error(c.ctx, "NotifyMobilePosition fail", err)
		}

		g.Log().Info(c.ctx, "NotifyMobilePosition xml =", notifyBody, "StatusCode=", resp.StatusCode())
		res = &sip.DownRequestResult{
			SipCode: resp.StatusCode(),
			Msg:     sip.StatusText(resp.StatusCode()),
		}
	}()

	//到这里，subscriptionState不会为空
	subscriptionState, _ = notifyReq.SubscriptionState()
	g.Log().Info(c.ctx, "subscriptionState = ", subscriptionState.State)
	//Terminated状态，可以没有Body
	if subscriptionState.State != sip.SubscriptionStateTerminated {
		if err = sip.XMLDecode(notifyReq.Body(), &notify); err != nil {
			res = &sip.DownRequestResult{
				SipCode: sip.StatusBadRequest,
				Msg:     sip.StatusText(sip.StatusBadRequest),
			}
			return
		}

		notifyUP = notify
		notifyUP.SN = subser.SN //订阅请求的要一致
		notifyUP.DeviceID = subser.DeviceID

		// 编码为XML
		notifyBody, err = sip.XMLEncode(notifyUP)
		if err != nil {
			g.Log().Error(c.ctx, "XMLEncode fail", err)
		}
	}

	return
}
