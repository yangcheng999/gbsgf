package common

import "gbsgf/utility/gbs/sip"

// 上级订阅代理
type UPSubscribeProxy interface {
	// 移动位置订阅
	UPSubscribeMobilePosition(subser *UPSubscriberInfo, mb *MobilePositionSubcribeInfo) (*sip.DownRequestResult, error)
	UPUnsubscribeMobilePosition(subser *UPSubscriberInfo, mb *MobilePositionSubcribeInfo) (*sip.DownRequestResult, error)
	// 目录订阅
	// 告警订阅
}

// 下级通知代理
type DownNotifyProxy interface {
	// 移动位置通知
	DownNotifyMobilePosition(subser *UPSubscriberInfo, notifyReq *sip.Request) (*sip.DownRequestResult, error)
	// 目录订阅是订阅本级管理的目录，所以没有上下通知
	// 告警通知
}
