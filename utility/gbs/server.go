// @Copyright  Copyright (c) 2025 YC
// @Author  YC <411249048@qq.com>
// @License MIT
package gbs

import (
	"context"
	"fmt"
	"gbsgf/internal/global"
	"gbsgf/internal/model/gb"
	"gbsgf/internal/service"
	"gbsgf/utility/gbs/common"
	"gbsgf/utility/gbs/sip"
	"sync"
	"time"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/ixugo/goddd/pkg/conc"
)

var playbackSeq uint64 = 0
var playbackSeqRwm sync.RWMutex

// 每个回放/下载一个序号
func GetPlaybackSeq() uint64 {
	playbackSeqRwm.Lock()
	defer playbackSeqRwm.Unlock()
	playbackSeq++
	if playbackSeq > 9999999999999999 {
		playbackSeq = 0
	}
	return playbackSeq
}

type SipConfig struct {
	IP       string
	Port     int
	Domain   string
	Id       string
	Password string
}

// 国标协议栈对象创建
type GBStack struct {
	ctx                context.Context
	cfg                *SipConfig
	svr                *Server //server.go在外部设置
	sipsvr             *sip.Server
	catalogCollector   *sip.Collector[common.GBChannel]
	queryedDeviceCache *conc.Map[string, string] //已经才查询中的设备缓存
	streamList         *StreamsList
	realSSRCPool       *common.SSRCPool //实时播放流标识池
	playbackSSRCPool   *common.SSRCPool //回放下载流标识池
}

func NewGBStack(ctx context.Context, conf *SipConfig) *GBStack {
	gbstk := &GBStack{
		ctx: ctx,
		cfg: conf,
		catalogCollector: sip.NewCollector(false, func(c1, c2 *common.GBChannel) bool {
			//数据量大的时候，去重逻辑严重影响数据收集效率，所以建议在外侧业务进行判断处理
			return c1.DeviceID == c2.DeviceID //收集器去重
		}),
		queryedDeviceCache: &conc.Map[string, string]{},
		streamList: &StreamsList{
			InviteTransMap:  &conc.Map[string, *InvitePlayRes]{},
			InviteStreamMap: &conc.Map[string, *InvitePlayRes]{},
		},
		realSSRCPool:     common.NewSSRCPool(ctx, 0, conf.Domain, 10000),
		playbackSSRCPool: common.NewSSRCPool(ctx, 1, conf.Domain, 10000),
	}

	//处理目录上报信息（行政区划/业务组织/虚拟组织/系统/一般通道）
	go gbstk.catalogCollector.Start(func(s string, channels []*common.GBChannel) {
		//s是queryKey
		deviceID := sip.GetDeviceIDFromQueryKey(s)
		gbstk.queryedDeviceCache.Delete(deviceID)
		//没有通道数据
		if len(channels) == 0 {
			g.Log().Info(ctx, "catalog len(channels) == 0")
			return
		}

		g.Log().Info(ctx, "收到上报通道数据")
		// 循环处理每个通道
		for _, channel := range channels {
			if channel == nil {
				continue
			}

			channelType := global.GetChannelType(channel.DeviceID)
			// 字段映射：GBChannel -> GbChannelEditInput
			editInput := &gb.GbChannelEditInput{
				// ID默认初始化为0（主键，通常由存储层生成，此处不赋值）
				RootId:          channel.RootID,          // 所属系统/设备ID
				DeviceID:        channel.DeviceID,        // 设备国标编号
				Name:            channel.Name,            // 通道名称
				Manufacturer:    channel.Manufacturer,    // 生产厂商
				Model:           channel.Model,           // 型号
				Owner:           channel.Owner,           // 设备归属
				CivilCode:       channel.CivilCode,       // 行政区域代码
				Address:         channel.Address,         // 设备安装地址
				Parental:        channel.Parental,        // 是否为父设备
				ParentID:        channel.ParentID,        // 父设备ID
				SafetyWay:       channel.SafetyWay,       // 安全接入方式
				RegisterWay:     channel.RegisterWay,     // 注册方式
				Secrecy:         channel.Secrecy,         // 保密等级
				Status:          channel.Status,          // 设备状态（ON/OFF）
				Longitude:       channel.Longitude,       // 经度
				Latitude:        channel.Latitude,        // 纬度
				PtzType:         channel.PTZType,         // PTZ控制类型
				BusinessGroupID: channel.BusinessGroupID, // 业务分组ID
				// 时间字段：若原结构体无时间，可根据需求设置默认值或当前时间
				CreateTime:  time.Now().Format("2006-01-02 15:04:05"), // 示例：当前时间
				UpdateTime:  time.Now().Format("2006-01-02 15:04:05"), // 示例：当前时间
				ChannelType: channelType,                              // 通道类型
			}

			g.Log().Info(ctx, "RootID", channel.RootID, "DeviceID", channel.DeviceID)
			g.Log().Info(ctx, "目录数据入库")
			//将channels写入数据库
			service.Channel().Edit(ctx, editInput)
		}
	})

	return gbstk
}

type SubscribeStatusCheck struct {
	MobilePositionTicker *time.Ticker       // 周期定时器
	CatalogTicker        *time.Ticker       // 周期定时器
	ctx                  context.Context    // 控制停止定时器
	cancelFunc           context.CancelFunc // 停止定时器
}

// 国标服务
type Server struct {
	ctx        context.Context
	cfg        *SipConfig
	svr        *sip.Server  //sip协议栈server
	sipAddress *sip.Address //sip地址
	STK        *GBStack     //国标协议栈, 外部可访
	//缓存设备和设备网络会话, 各种操作都要通过方法，因为里面有资源释放等特殊处理
	memoryCache     *Cache
	subsBusinessMap *conc.Map[string, *common.UPSubscriberInfo]
	subsStatusCheck *SubscribeStatusCheck
}

var gbsvr *Server

// 国标服务实例
func Instance() *Server {
	if gbsvr == nil {
		panic("gbsvr uninitialized.")
	}
	return gbsvr
}

func NewServer(ctx context.Context) (*Server, func()) {
	var conf SipConfig
	g.Cfg().MustGet(ctx, "sip").Scan(&conf)

	gbstk := NewGBStack(ctx, &conf)
	uri, _ := sip.ParseSipURI(fmt.Sprintf("sip:%s@%s:%d", conf.Id, conf.IP, conf.Port))
	from := sip.Address{
		DisplayName: sip.String{Str: "gbsgf"},
		URI:         &uri,
		Params:      sip.NewParams(),
	}

	//这里更改callID后缀，尽量减少冲突问题
	sip.CallID_Subffix = "@" + conf.IP

	sipsvr := sip.NewServer(&from)

	ctxCheck, cancelCheck := context.WithCancel(context.Background())
	gbsvr = &Server{
		ctx:             ctx,
		cfg:             &conf,
		svr:             sipsvr,
		sipAddress:      &from,
		STK:             gbstk,
		memoryCache:     NewCache(ctx), //初始化缓存
		subsBusinessMap: &conc.Map[string, *common.UPSubscriberInfo]{},
		subsStatusCheck: &SubscribeStatusCheck{
			MobilePositionTicker: time.NewTicker(60 * time.Second), //1分钟检查一次移动位置订阅状态
			CatalogTicker:        time.NewTicker(60 * time.Second), //1分钟检查一次目录订阅状态
			ctx:                  ctxCheck,
			cancelFunc:           cancelCheck,
		},
	}

	//设置svr实例便于操作
	gbstk.svr = gbsvr
	gbstk.sipsvr = sipsvr

	//订阅关闭时的回调
	sipsvr.SetSubsCloseHander(gbsvr.LocalSubscribeClose)
	//这里是注册SIP各种method的处理函数
	//Method: REGISTER
	sipsvr.Register(gbstk.handlerRegister) //register.go
	//Method: MESSAGE(后面是设置MESSAGE不同种类的CmdType的处理路由)
	//路由的Key规则是：MESSAGE-{CmdType}
	msg := sipsvr.Message()
	msg.Handle(sip.CmdTypeKeepalive, gbstk.sipMessageKeepalive)
	msg.Handle(sip.CmdTypeCatalog, gbstk.sipMessageCatalog)
	msg.Handle(sip.CmdTypeDeviceInfo, gbstk.sipMessageDeviceInfo)
	msg.Handle(sip.CmdTypeConfigDownload, gbstk.sipMessageConfigDownload)
	notify := sipsvr.Notify()
	notify.Handle(sip.SubscribeCmdTypeMobilePosition, gbstk.sipNotifyMobilePosition)
	notify.Handle(sip.SubscribeCmdTypeCatalog, gbstk.sipNotifyCatalog)
	//===订阅事件处理路由设置
	sipsvr.SetSubsEventHandler(sip.ResubscribeMobilePositionEventKey, gbstk.localResubcribeMobilePosition)
	sipsvr.SetSubsEventHandler(sip.ResubscribeCatalogEventKey, gbstk.resubcribeCatalog)

	go sipsvr.ListenUDPServer(fmt.Sprintf(":%d", conf.Port))
	go sipsvr.ListenTCPServer(fmt.Sprintf(":%d", conf.Port))
	g.Log().Info(ctx, "GB28181 server started", "ip", conf.IP, "port", conf.Port)
	// 等待 UDP 连接
	for {
		time.Sleep(50 * time.Millisecond)
		if sipsvr.UDPConn() != nil {
			gbsvr.memoryCache.LoadDeviceToMemory(sipsvr.UDPConn())
			break
		}
	}
	//启动状态检查
	go gbsvr.CheckSubsMobilePositionStatus() //移动订阅状态检查
	go gbsvr.CheckSubsCatalogStatus()        //目录订阅状态检查
	go gbstk.CheckStreams()
	return gbsvr, gbsvr.Close
}

func (s *Server) CheckSubsMobilePositionStatus() {
	for {
		select {
		case <-s.subsStatusCheck.ctx.Done():
			s.subsStatusCheck.MobilePositionTicker.Stop() //停止定时器
			return
		case <-s.subsStatusCheck.MobilePositionTicker.C:
			s.procCkMobilePositionStatus()
		}
	}
}

func (s *Server) procCkMobilePositionStatus() {
	//检查所有订阅状态，删除过期的订阅关系
	mplist, err := service.Channel().ListAllMobilePositionChannel(s.ctx)

	if err != nil {
		g.Log().Error(s.ctx, "processCheckStatus ListAllMobilePositionChannel err", err)
		return
	}
	//移动位置订阅检查
	for _, ch := range mplist {
		if ch == nil {
			continue
		}
		select {
		case <-s.subsStatusCheck.ctx.Done(): //程序及时退出
			return
		default:
			//检查该通道是否已经订阅
			if !s.CheckSubsExist(ch.RootId, ch.DeviceId, sip.SubscribeCmdTypeMobilePosition) {
				//不存在，则重新发起订阅
				g.Log().Info(s.ctx, "重新发起移动位置订阅 DeviceID", ch.RootId, "ChannelID", ch.DeviceId)
				dev, _ := s.memoryCache.Load(ch.RootId)
				if dev != nil && dev.IsOnline {
					s.LocalSubscribeMobilePosition(&gb.GbSubsMobilePositionInput{
						DeviceID:  ch.RootId,
						ChannelID: ch.DeviceId,
						SubsFlag:  true,
					})
				} else {
					g.Log().Info(s.ctx, "设备不在线，无法发起订阅 DeviceID", ch.RootId, "ChannelID", ch.DeviceId)
				}
			}
		}
	}
}

func (s *Server) CheckSubsCatalogStatus() {
	for {
		select {
		case <-s.subsStatusCheck.ctx.Done():
			s.subsStatusCheck.CatalogTicker.Stop() //停止定时器
			return
		case <-s.subsStatusCheck.CatalogTicker.C:
			s.procCkSubsCatalogStatus()
		}
	}
}

func (s *Server) procCkSubsCatalogStatus() {
	//检查所有订阅状态，删除过期的订阅关系
	cataloglist, err := service.Device().ListAllCatalogSubsDevice(s.ctx)

	if err != nil {
		g.Log().Error(s.ctx, "processCheckStatus ListAllMobilePositionChannel err", err)
		return
	}
	//移动位置订阅检查
	for _, dev := range cataloglist {
		if dev == nil {
			continue
		}
		select {
		case <-s.subsStatusCheck.ctx.Done(): //程序及时退出
			return
		default:
			//检查该设备是否已经订阅
			if !s.CheckSubsExist(dev.DeviceId, dev.DeviceId, sip.SubscribeCmdTypeCatalog) {
				//不存在，则重新发起订阅
				g.Log().Info(s.ctx, "重新发起目录位置订阅 DeviceID", dev.DeviceId, "subsObjectID", dev.DeviceId)
				memDev, _ := s.memoryCache.Load(dev.DeviceId)
				if memDev != nil && memDev.IsOnline {
					s.STK.SubscribeCatalog(&gb.GbSubsCatalogInput{
						DeviceID:      dev.DeviceId,
						SubsObjectID:  dev.DeviceId,
						SubsCycleSecs: dev.SubscribeCycleForCatalog,
					})
				} else {
					g.Log().Info(s.ctx, "设备不在线，无法发起订阅 DeviceID", dev.DeviceId, "subsObjectID", dev.DeviceId)
				}
			}
		}
	}
}

func (s *Server) CheckRequestDeviceStatus(deviceID string) (res *sip.DownRequestResult, dev *Device, err error) {
	return s.memoryCache.CheckRequestDeviceStatus(deviceID)
}

func (s *Server) AddDevice(devID string) {
	outDev, err := service.Device().GetOneByGbID(s.ctx, devID)
	if err == nil {
		gbsvr.memoryCache.AddDeviceToMemory(outDev, s.svr.UDPConn())
	}
}

func (s *Server) DeleteDevice(devId string) {
	s.memoryCache.DeleteDevice(devId)
}

// Close 关闭服务
func (s *Server) Close() {
	//清空资源
	s.subsStatusCheck.cancelFunc() //停止定时订阅状态检查
	s.svr.Close()
	s.memoryCache.Close()
}

type RequestOption func(*sip.Request)

func (s *Server) wrapRequest(t Targeter, method string, contentType *sip.ContentType, body []byte, opts ...RequestOption) (*sip.Transaction, error) {
	to := t.To()
	conn := t.Conn()
	source := t.Source()

	hb := sip.NewHeaderBuilder().
		SetTo(to).
		SetFrom(s.sipAddress).
		SetContentType(contentType).
		SetMethod(method).
		SetContact(s.sipAddress).
		AddVia(&sip.ViaHop{
			Params: sip.NewParams().Add("branch", sip.String{Str: sip.GenerateBranch()}),
		})

	req := sip.NewRequest("", method, to.URI, sip.DefaultSipVersion, hb.Build(), body)
	//因为是Sever端，所以发送前要指定目标连接和地址
	req.SetConnection(conn)
	req.SetSource(source)      //这里的设置似乎没用
	req.SetDestination(source) //t是目标，目标的源地址，就是要发送的目标地址

	for _, opt := range opts {
		opt(req)
	}

	return s.svr.Request(req) // sip发起请求
}

func (s *Server) NewRequestFromResponse(t Targeter, method string, resp *sip.Response) *sip.Request {
	conn := t.Conn()
	source := t.Source()

	//Response没有Contact，而且UAC请求发起要带Contact，所以设置到resp中，用于拷贝
	var contact *sip.ContactHeader
	if contact, _ = resp.Contact(); contact == nil {
		contact = &sip.ContactHeader{
			DisplayName: s.sipAddress.DisplayName,
			Address:     &sip.URI{FUser: sip.String{Str: s.cfg.Id}, FHost: s.cfg.Domain},
			Params:      sip.NewParams(),
		}
	}

	req := sip.NewRequestFromResponse(method, resp, contact)
	//因为是Sever端，所以发送前要指定目标连接和地址
	req.SetConnection(conn)
	req.SetSource(source)      //这里的设置似乎没用
	req.SetDestination(source) //t是目标，目标的源地址，就是要发送的目标地址

	return req
}

func sipResponse(tx *sip.Transaction) (*sip.Response, error) {
	response := tx.GetResponse()
	if response == nil {
		return nil, sip.NewError(nil, "response timeout", "tx key:", tx.Key())
	}
	if response.StatusCode() != sip.StatusOK {
		return response, sip.NewError(nil, "device: ", response.StatusCode(), " ", response.Reason())
	}

	return response, nil
}

// -----订阅相关 Start
// 订阅关闭时的回调
func (s *Server) LocalSubscribeClose(subs *sip.Subscribe) {
	var (
		subserSpec *common.UPSubscriberInfo
	)

	//其他方式关闭，下级主动解除订阅/自动续期失败
	subser := s.svr.GetSubserByKey(subs.Key())
	if subser != nil {
		subserSpec = subser.(*common.UPSubscriberInfo)
		s.subsBusinessMap.Delete(subserSpec.BusinessId)
	}

	g.Log().Info(s.ctx, "subscription close businessId =", subserSpec.BusinessId)
}

// deviceID：所属下级设备ID subsObjectID：订阅对象ID eventType：订阅类型
func GenSubsBusinessID(deviceID string, subsObjectID string, eventType string) string {
	return deviceID + "_" + subsObjectID + "_" + eventType
}

func (s *Server) CheckSubsExist(deviceID string, subsObjectID string, eventType string) (exists bool) {
	_, exists = s.subsBusinessMap.Load(GenSubsBusinessID(deviceID, subsObjectID, eventType))
	return
}

// -----订阅相关 End
