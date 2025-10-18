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

// sipMessageCatalog 设备目录信息查询应答
func (gbstk *GBStack) sipMessageCatalog(ctx *sip.Context) {
	var msg common.MessageDeviceListResponse
	if err := sip.XMLDecode(ctx.Request.Body(), &msg); err != nil {
		g.Log().Error(gbstk.ctx, "Message Unmarshal xml", "err", err)
		ctx.String(sip.StatusBadRequest, "xml err")
		return
	}
	if msg.SumNum < 0 {
		g.Log().Error(gbstk.ctx, "msg.SumNum < 0 return", ctx.Request.Body())
		ctx.String(sip.StatusOK, "OK")
		return
	}

	g.Log().Info(gbstk.ctx, "sipMessageCatalog recieved: ", ctx.Request.Body(), "DeviceID", msg.DeviceID, "SumNum", msg.SumNum)
	//这里是往收集器里面写数据，触发收集器的数据处理流程
	//（catalogCollector.Start定义的方法）
	for _, ch := range msg.Item {
		//msg.DeviceID: 外层DeviceID
		ch.RootID = msg.DeviceID
		queryKey := sip.GenCatalogQueryKey(ch.RootID, msg.SN)
		gbstk.catalogCollector.Write(&sip.CollectorMsg[common.GBChannel]{
			Key:   queryKey,
			Data:  ch,
			Total: msg.SumNum,
		})
	}

	ctx.String(sip.StatusOK, "OK")
}

// QueryCatalog 设备目录查询
// 9.5.3.1 设备目录查询消息体
// 查询对象：设备/区域/系统编码/业务分组/虚拟组织(DeviceID)等
// J.9 设备目录查询消息示范
// deviceID：下级平台或者设备ID queryDeviceID: 查询的对象ID
func (gbstk *GBStack) QueryCatalog(deviceID string, queryDeviceID string) error {
	g.Log().Debug(gbstk.ctx, "QueryCatalog", "deviceID", deviceID)
	dev, ok := gbstk.svr.memoryCache.Load(deviceID)
	if !ok {
		return common.ErrDeviceOffline
	}

	catalogXML, sn := sip.GetCatalogXML(queryDeviceID)
	_, err := gbstk.svr.wrapRequest(dev, sip.MethodMessage, &sip.ContentTypeXML, catalogXML)
	if err != nil {
		return err
	}

	_, queried := gbstk.queryedDeviceCache.Load(queryDeviceID)
	if queried {
		return common.ErrCatalogQuerying
	}
	gbstk.queryedDeviceCache.Store(queryDeviceID, queryDeviceID)
	//谨慎起见，查询对象设备ID和SN码才唯一确定一批查询和响应(实际国标要求每次SN要唯一)
	queryKey := sip.GenCatalogQueryKey(deviceID, sn)

	gbstk.catalogCollector.Run(queryKey)

	return nil
}

// 目录订阅 附录P 域间目录订阅通知
// 作用：保持两个域间目录状态一致，订阅域在进行初始订阅成功后需默认被订阅对象范围内的目录状态为在线,
// 被订阅域在收到初始订阅消息后,需要通知被订阅对象范围内目录的离线和其他异常状态
// P.4.2 订阅通知命令消息
// 态改变事件 ON:上线,OFF:离线,VLOST:视频丢失,DEFECT:故障,ADD:增加,DEL:删除,UPDATE:更新(必选)
// deviceID：下级平台或者设备ID subsDeviceID: 订阅的对象ID（对象类型和查询一致）
func (gbstk *GBStack) SubscribeCatalog(subsInp *gb.GbSubsCatalogInput) (err error) {
	var (
		businessId string
	)
	g.Log().Debug(gbstk.ctx, "SubscribeCatolog", "deviceID", subsInp.DeviceID)

	err = gbstk.UnsubscribeCatalog(subsInp)
	if err != nil {
		return
	}

	businessId = GenSubsBusinessID(subsInp.DeviceID, subsInp.SubsObjectID, sip.SubscribeCmdTypeCatalog)

	//订阅对象更改续订过期时间和Body内容
	subser := &common.UPSubscriberInfo{
		SubsType:   common.SubscriberTypeLocal, //本级订阅标志，一旦订阅成功，会主动续订
		PlatGbId:   gbstk.svr.cfg.Id,
		Expires:    subsInp.SubsCycleSecs,
		BusinessId: businessId,
	}

	//check device status
	_, dev, err := gbstk.svr.memoryCache.CheckRequestDeviceStatus(subsInp.DeviceID)
	if err != nil {
		return err
	}

	g.Log().Info(gbstk.ctx, "send subscibe request: DeviceID", subsInp.DeviceID, "SubsObjectID", subsInp.SubsObjectID)
	subsBodyStr := sip.GetCatalogSubsReqXML(subsInp.SubsObjectID)
	//这里面发送请求的时候已经创建了CallID，回复的时候肯定也是这个CallID
	tx, err := gbstk.svr.wrapRequest(dev, sip.MethodSubscribe, &sip.ContentTypeSDP, []byte(subsBodyStr), func(r *sip.Request) {
		r.AppendHeader(&sip.EventHeader{
			EventType: sip.SubscribeCmdTypeCatalog,
			Params:    sip.NewParams(), //参数先不加
		})
		expirePtr := sip.Expires(subser.Expires)
		r.AppendHeader(&expirePtr)
	})
	if err != nil {
		g.Log().Error(gbstk.ctx, "sipResponse error ", err)
		return err
	}
	//续订时创建订阅对象时使用
	tx.SetTag(subsInp)

	resp, err := sipResponse(tx)
	if err != nil {
		g.Log().Error(gbstk.ctx, "sipResponse error", err)
		return err
	}
	g.Log().Info(gbstk.ctx, "sipResponse: ", resp.StartLine())

	if resp.StatusCode() != sip.StatusOK {
		g.Log().Error(gbstk.ctx, "sipResponse not expected 200", resp.StartLine(), err)
		return gerror.New("sipResponse not expected 200")
	}

	if err == nil {
		//订阅成功，保存业务对象
		gbstk.svr.subsBusinessMap.Store(businessId, subser)
	}

	return nil
}

func (gbstk *GBStack) UnsubscribeCatalog(subsInp *gb.GbSubsCatalogInput) (err error) {
	var (
		businessId string
		subser     *common.UPSubscriberInfo
	)
	g.Log().Debug(gbstk.ctx, "UnsubscribeCatalog", "deviceID", subsInp.DeviceID)
	//订阅前先原始解除订阅

	businessId = GenSubsBusinessID(subsInp.DeviceID, subsInp.SubsObjectID, sip.SubscribeCmdTypeCatalog)

	//若存在，则取消之前的订阅，重新发起订阅。
	subser, _ = gbstk.svr.subsBusinessMap.Load(businessId)

	if subser != nil {
		subs := gbstk.sipsvr.GetSubsByKey(subser.DownCallID)
		if subs == nil {
			//订阅已失效
			gbstk.svr.subsBusinessMap.Delete(businessId)
			return
		}
		req := subs.Req()
		req.IncreaseSeq()
		//更新订阅过期时间
		newExpires, _ := req.Expires()
		*newExpires = 0 //取消订阅
		_, err = gbstk.unsubcribeMobilePosition(subs)
		if err != nil {
			return
		}
		//取消成功，直接删除关系, 保证同一业务对象不会被订阅多次
		gbstk.svr.subsBusinessMap.Delete(businessId)
	}
	return
}

// 由协议栈主动过期前主动触发
// res: 暂时无用，内部仅触发执行，不检查是否成功
func (gbstk *GBStack) resubcribeCatalog(subs *sip.Subscribe) (res *sip.DownRequestResult, err error) {
	//业务数据，就在业务方法中处理
	tag := subs.Tag()
	subObj := tag.(*gb.GbSubsCatalogInput)

	//check device status
	_, _, err = gbstk.svr.memoryCache.CheckRequestDeviceStatus(subObj.DeviceID)
	if err != nil {
		return
	}

	subsBodyStr := sip.GetCatalogSubsReqXML(subObj.SubsObjectID)
	subs.Req().SetBody([]byte(subsBodyStr), true)
	//发送续订请求
	tx, err := gbstk.sipsvr.Request(subs.Req())
	if err != nil {
		g.Log().Error(gbstk.ctx, "sipResponse error ", err)
		return
	}
	tx.SetTag(tag) //续订时也设置附加值

	resp, err := sipResponse(tx)
	if err != nil {
		g.Log().Error(gbstk.ctx, "sipResponse error", err)
		return
	}
	g.Log().Info(gbstk.ctx, "sipResponse: ", resp.StartLine())

	if resp.StatusCode() != sip.StatusOK {
		g.Log().Error(gbstk.ctx, "sipResponse not expected 200", resp.StartLine(), err)
		err = gerror.New("sipResponse not expected 200")
	}
	return
}

// 目录通知
func (gbstk *GBStack) sipNotifyCatalog(ctx *sip.Context) {
	var (
		notify common.CatalogNotifyBody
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
		// 标准要求头部要有这个
		ctx.String(sip.StatusBadRequest, "No subscriptionState header")
		return
	}

	if subscriptionState.State == sip.SubscriptionStateActive {
		// 对应事件的相应目录处理
		// ON:上线,OFF:离线,VLOST:视频丢失,DEFECT:故障,ADD:增加,DEL:删除,UPDATE:更新(必选)
		if err := sip.XMLDecode(ctx.Request.Body(), &notify); err != nil {
			ctx.Log.Error("Notify Unmarshal xml err", "err", err)
			ctx.String(sip.StatusBadRequest, "xml parse error") //发送回复
			return
		}
		gbstk.handleNotifyCatalog(&notify)
	} else {
		//P.2.1.2.3 取消订阅
		//subscription-state头域为terminated的 NOTIFY 消息主动结束订阅,NOTIFY
		//消息体可为空,订阅方接收到该消息后回复200OK 响应
		//SubscriptionStateTerminated状态的订阅删除，是在协议栈内部实现的
		g.Log().Error(gbstk.ctx, "subscriptionState = ", subscriptionState.State)
		ctx.String(sip.StatusOK, "OK")
	}
}

func (gbstk *GBStack) handleNotifyCatalog(notify *common.CatalogNotifyBody) {
	//TODO：当前都当订阅设备处理，还要通过订阅对象区分订阅的是业务分组/虚拟组织等。
	for _, item := range notify.Item {
		switch item.Event {
		case sip.CatalogNotifyEventON:
			//处理上线事件
		case sip.CatalogNotifyEventOFF:
			//处理离线事件
		case sip.CatalogNotifyEventVLOST:
			//处理视频丢失事件
			g.Log().Info(gbstk.ctx, "DeviceID", item.DeviceID, "VLOST Event", item.Event)
		case sip.CatalogNotifyEventDEFECT:
			//处理故障事件
			g.Log().Info(gbstk.ctx, "DeviceID", item.DeviceID, "DEFECT Event", item.Event)
		case sip.CatalogNotifyEventADD:
			//处理增加事件
			gbstk.handleCatalogAddUpdate(notify.DeviceID, item)
		case sip.CatalogNotifyEventDEL:
			//处理删除事件
			service.Channel().DeleteByChannelID(gbstk.ctx, &gb.GbDeleteChannelInput{
				DeviceID:  notify.DeviceID,
				ChannelID: item.DeviceID,
			})
		case sip.CatalogNotifyEventUPDATE:
			//处理更新事件
			gbstk.handleCatalogAddUpdate(notify.DeviceID, item)
		default:
			g.Log().Error(gbstk.ctx, "Unexpected Event", item.Event)
		}
	}
}

func (gbstk *GBStack) handleCatalogAddUpdate(rootId string, item *common.CatalogItem) {
	channelInput := &gb.GbChannelEditInput{
		RootId:       rootId,
		DeviceID:     item.DeviceID,
		Name:         item.Name,
		Manufacturer: item.Manufacturer,
		Model:        item.Model,
		Owner:        item.Owner,
		CivilCode:    item.CivilCode,
		Address:      item.Address,
		Parental:     item.Parental,
		RegisterWay:  item.RegisterWay,
		Secrecy:      item.Secrecy,
		Status:       item.Status,
	}

	service.Channel().EditByChannelID(gbstk.ctx, channelInput)
}
