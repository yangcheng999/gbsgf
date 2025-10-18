// @Copyright  Copyright (c) 2025 YC
// @Author  YC <411249048@qq.com>
// @License MIT
package gbs

import (
	"gbsgf/internal/model/gb"
	"gbsgf/internal/service"
	"gbsgf/utility/gbs/common"
	"gbsgf/utility/gbs/sip"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
)

// ----上级订阅
// 移动订阅，关联接口interface.go
func (s *Server) UPSubscribeMobilePosition(subser *common.UPSubscriberInfo, mb *common.MobilePositionSubcribeInfo) (*sip.DownRequestResult, error) {
	var (
		res *sip.DownRequestResult
		err error
	)
	newMb := *mb
	newSN := sip.GetNewSN()
	newMb.SN = newSN //将订阅的SN换成统一管理的SN
	//通过上级信息找到下级设备ID
	out, _ := service.PlatformCh().GetOneByReportChannelId(s.ctx, subser.PlatId, mb.ChannelID)
	if out == nil {
		//未找到下级业务对象
		res = &sip.DownRequestResult{
			SipCode: sip.StatusNotFound,
			Msg:     "device not found",
		}
		return res, gerror.New("device not found")
	}
	//本地规划替换
	newMb.DeviceID = out.LinkedRootId    //换成下级设备ID
	newMb.ChannelID = out.LinkedDeviceId //换成下级通道ID

	oldSubser := s.svr.GetSubserByKey(subser.DownCallID)

	if oldSubser == nil {
		//新订阅
		res, err = s.STK.subcribeMobilePosition(subser, &newMb)
		if err == nil {
			//在订阅对象中设置订阅者信息
			//res.CallID是订阅下级的会话ID
			//记录下级会话ID到订阅信息
			subser.DownCallID = res.CallID
			// 设置该对象，主要是通知时可以得到该订阅的上下级域订阅关联关系
			s.svr.SetSubserByKey(subser.DownCallID, subser)
		}
	} else {
		//oldSubser存在的话(oldSubser和subser是同一对象)，说明该订阅会话正常存活，续订
		subs := s.svr.GetSubsByKey(subser.DownCallID)
		req := subs.Req()
		req.IncreaseSeq()
		//更新订阅过期时间
		newExpires, _ := req.Expires()
		*newExpires = sip.Expires(subser.Expires)
		//更新body，用户可能会更新上报间隔等信息
		//TODO: 有可能是设备ID
		res, err = s.STK.upResubcribeMobilePosition(subs, &newMb)
	}

	return res, err
}

// 移动订阅解除
func (s *Server) UPUnsubscribeMobilePosition(subser *common.UPSubscriberInfo, mb *common.MobilePositionSubcribeInfo) (*sip.DownRequestResult, error) {
	var (
		res *sip.DownRequestResult
		err error
	)
	newMb := *mb
	newSN := sip.GetNewSN()
	newMb.SN = newSN //将订阅的SN换成统一管理的SN
	//通过上级信息找到下级设备ID
	out, _ := service.PlatformCh().GetOneByReportChannelId(s.ctx, subser.PlatId, mb.ChannelID)
	if out == nil {
		//未找到下级业务对象
		res = &sip.DownRequestResult{
			SipCode: sip.StatusNotFound,
			Msg:     "device not found",
		}
		return res, gerror.New("device not found")
	}
	//本地规划替换
	newMb.DeviceID = out.LinkedRootId    //换成下级设备ID
	newMb.ChannelID = out.LinkedDeviceId //换成下级通道ID

	oldSubser := s.svr.GetSubserByKey(subser.DownCallID)

	if oldSubser != nil {
		//旧对象存在，才能取消
		subs := s.svr.GetSubsByKey(subser.DownCallID)
		req := subs.Req()
		req.IncreaseSeq()
		//更新订阅过期时间
		newExpires, _ := req.Expires()
		*newExpires = 0 //到这里肯定是取消订阅
		res, err = s.STK.unsubcribeMobilePosition(subs)
		res = &sip.DownRequestResult{
			SipCode: res.SipCode,
			Msg:     res.Msg,
		}
	} else {
		//旧对象不存在，当作成功
		res = &sip.DownRequestResult{
			SipCode: sip.StatusOK,
			Msg:     "OK",
		}
	}

	return res, err
}

// ----本级订阅
// 移动订阅
func (s *Server) LocalSubscribeMobilePosition(input *gb.GbSubsMobilePositionInput) (res *sip.DownRequestResult, err error) {
	var (
		businessId string
		subser     *common.UPSubscriberInfo
		interval   int = 5
		expire     int = 3600
	)

	//订阅前先原始解除订阅
	res, err = s.LocalUnsubscribeMobilePosition(input)
	if err != nil {
		return
	}

	devModel, err := service.Device().GetOneByGbID(s.ctx, input.DeviceID)
	if err == nil {
		g.Log().Info(s.ctx, "use device MobilePosition config")
		if devModel.SubscribeCycleForMobilePosition > 0 {
			expire = devModel.SubscribeCycleForMobilePosition
		}
		if devModel.MobilePositionSubmissionInterval > 0 {
			interval = devModel.MobilePositionSubmissionInterval
		}
	} else {
		g.Log().Error(s.ctx, "use default MobilePosition config")
	}
	businessId = GenSubsBusinessID(input.DeviceID, input.ChannelID, sip.SubscribeCmdTypeMobilePosition)

	subsObj := &common.MobilePositionSubcribeInfo{
		DeviceID:  input.DeviceID,
		ChannelID: input.ChannelID,
		Interval:  interval,
		SN:        sip.GetNewSN(),
	}

	//订阅对象更改续订过期时间和Body内容
	subser = &common.UPSubscriberInfo{
		SubsType:   common.SubscriberTypeLocal, //本级订阅标志，一旦订阅成功，会主动续订
		PlatGbId:   s.cfg.Id,
		Expires:    expire,
		BusinessId: businessId,
	}

	res, err = s.STK.subcribeMobilePosition(subser, subsObj)
	if err == nil {
		//在订阅对象中设置订阅者信息，以便Notify可以找到并保存本级或者推送上级处理
		//res.CallID是订阅下级的会话ID
		//记录下级会话ID到订阅信息
		subser.DownCallID = res.CallID
		s.svr.SetSubserByKey(subser.DownCallID, subser)
		s.subsBusinessMap.Store(businessId, subser)
	}
	return res, err
}

// 本级移除订阅
func (s *Server) LocalUnsubscribeMobilePosition(input *gb.GbSubsMobilePositionInput) (res *sip.DownRequestResult, err error) {
	var (
		businessId string
		subser     *common.UPSubscriberInfo
	)

	businessId = GenSubsBusinessID(input.DeviceID, input.ChannelID, sip.SubscribeCmdTypeMobilePosition)

	//若存在，则取消之前的订阅，重新发起订阅。
	subser, _ = s.subsBusinessMap.Load(businessId)

	if subser != nil {
		subs := s.svr.GetSubsByKey(subser.DownCallID)
		if subs == nil {
			//订阅已失效
			s.subsBusinessMap.Delete(businessId)
			return
		}
		req := subs.Req()
		req.IncreaseSeq()
		//更新订阅过期时间
		newExpires, _ := req.Expires()
		*newExpires = 0 //取消订阅
		res, err = s.STK.unsubcribeMobilePosition(subs)
		if err != nil {
			return
		}
		//取消成功，直接删除关系, 保证同一业务对象不会被订阅多次
		s.subsBusinessMap.Delete(businessId)
	}
	return
}
