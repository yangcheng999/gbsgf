package sip

import (
	"sync"
	"time"

	"github.com/gofrs/uuid"
	"github.com/ixugo/goddd/pkg/conc"
)

type SubsHandlerFunc func(*Subscribe) (*DownRequestResult, error)
type SubsCloseHandlerFunc func(*Subscribe)

// 订阅信息类型-----------
type SubscribeCmdType string

const (
	SubscribeCmdTypeMobilePosition = "MobilePosition"
	SubscribeCmdTypeCatalog        = "Catalog"
	SubscribeCmdTypeMobileAlarm    = "Alarm"
)

const (
	ResubscribeEventSubffix           = "Resubscribe"
	ResubscribeMobilePositionEventKey = SubscribeCmdTypeMobilePosition + "_" + ResubscribeEventSubffix
	ResubscribeCatalogEventKey        = SubscribeCmdTypeCatalog + "_" + ResubscribeEventSubffix
	//TODO：添加其他订阅类型事件
)

const (
	CatalogNotifyEventON     = "ON"
	CatalogNotifyEventOFF    = "OFF"
	CatalogNotifyEventVLOST  = "VLOST"
	CatalogNotifyEventDEFECT = "DEFECT"
	CatalogNotifyEventADD    = "ADD"
	CatalogNotifyEventDEL    = "DEL"
	CatalogNotifyEventUPDATE = "UPDATE"
)

type subscriptions struct {
	subs         map[string]*Subscribe //key: CallID
	rwm          *sync.RWMutex
	route        conc.Map[string, SubsHandlerFunc]
	closeHandler SubsCloseHandlerFunc
}

// req：会话最新请求保存
func (subps *subscriptions) newSubs(subsType int, key string, expires int, event string, req *Request) *Subscribe {
	sbs := NewSubscribe(subsType, key, expires, event, subps, req)
	subps.rwm.Lock()
	subps.subs[key] = sbs
	subps.rwm.Unlock()
	return sbs
}

func (subps *subscriptions) getSubs(key string) *Subscribe {
	subps.rwm.RLock()
	subs, ok := subps.subs[key]
	if !ok {
		subs = nil
	}
	subps.rwm.RUnlock()
	return subs
}

func (subps *subscriptions) rmSubs(subs *Subscribe) {
	subps.rwm.Lock()
	delete(subps.subs, subs.key)
	subps.rwm.Unlock()
}

func (subps *subscriptions) addRoute(event string, handler SubsHandlerFunc) {
	subps.route.Store(event, handler)
}

func (subps *subscriptions) setSubserByKey(key string, subser interface{}) {
	subps.rwm.RLock()
	subs, ok := subps.subs[key]
	if ok {
		subs.subser = subser
	}
	subps.rwm.RUnlock()
}

func (subps *subscriptions) getSubserByKey(key string) (subser interface{}) {
	subps.rwm.RLock()
	subs, ok := subps.subs[key]
	if ok {
		subser = subs.subser
	} else {
		subser = nil
	}
	subps.rwm.RUnlock()
	return
}

func (subps *subscriptions) setCloseHandler(handler SubsCloseHandlerFunc) {
	subps.closeHandler = handler
}

// 订阅身份
const (
	SUBSCRIBE_UAC = iota // 0
	SUBSCRIBE_UAS        // 1
)

type Subscribe struct {
	subsType int            //UAC还是UAS
	key      string         //会话标识：CallID
	expires  int            //过期时长
	event    string         //订阅类型
	subps    *subscriptions //用于管理
	req      *Request       //续订时自增seq
	resubs   chan int       //续约通道
	subser   interface{}    //外部订阅者信息
	tag      interface{}    //附加信息（一般是订阅消息体）
}

func NewSubscribe(subsType int, key string, expires int, event string, subps *subscriptions, req *Request) *Subscribe {
	sbs := &Subscribe{
		subsType: subsType,
		key:      key,
		event:    event,
		subps:    subps,
		req:      req,
		resubs:   make(chan int, 1),
	}
	sbs.setExpires(expires)
	//启动续约机制
	go sbs.resubscribe()
	return sbs
}

// 重订阅
func (subs *Subscribe) resubscribe() {
	for {
		select {
		case <-subs.resubs:
		case <-time.After(time.Duration(subs.expires-300) * time.Second): //提前发送续订
			go subs.dispatchResubscribeEvent()
		case <-time.After(time.Duration(subs.expires) * time.Second):
			subs.Close()
			return
		}
	}
}

func (subs *Subscribe) dispatchResubscribeEvent() {
	//订阅者才需要主动续约，被订阅者上级发起续约
	if subs.subsType == SUBSCRIBE_UAC {
		eventKey := subs.event + "_" + ResubscribeEventSubffix
		handler, ok := subs.subps.route.Load(eventKey)
		if ok && subs.tag != nil { //tag是具体的订阅信息，没有的话无法续订
			//过期时间
			newExpires, _ := subs.req.Expires()
			*newExpires = Expires(subs.expires)
			//序列自增
			subs.req.IncreaseSeq()
			handler(subs)
		}
	}
}

// Key Key
func (subs *Subscribe) Key() string {
	return subs.key
}

func (subs *Subscribe) Expires() int {
	return subs.expires
}

func (subs *Subscribe) Req() *Request {
	return subs.req
}

func (subs *Subscribe) setExpires(expires int) {
	subs.expires = expires
}

func (subs *Subscribe) SetTag(tag interface{}) {
	subs.tag = tag
}

func (subs *Subscribe) Tag() (tag interface{}) {
	return subs.tag
}

func (subs *Subscribe) Close() {
	if subs.subps.closeHandler != nil {
		subs.subps.closeHandler(subs)
	}
	subs.subps.rmSubs(subs) //移除订阅
	close(subs.resubs)
}

func getSubsKey(msg Message) (key string) {
	callid, ok := msg.CallID()
	if ok {
		key = callid.String()
	} else {
		//key = RandString(32) + CallID_Subffix
		key = uuid.Must(uuid.NewV4()).String() + CallID_Subffix
	}
	return
}
