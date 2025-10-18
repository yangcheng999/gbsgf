// @Copyright  Copyright (c) 2025 YC
// @Author  YC <411249048@qq.com>
// @License MIT
package cascade

import (
	"context"
	"fmt"
	"gbsgf/internal/model/gb"
	"gbsgf/utility/gbs"
	"gbsgf/utility/gbs/common"
	"gbsgf/utility/gbs/sip"
	"time"

	"github.com/gogf/gf/v2/frame/g"
)

// ClientStatus 客户端状态结构体, 状态机机制
type ClientStatusMachine struct {
	//状态
	connectStatus   bool      // 连接状态
	onlineStatus    bool      // 注册状态
	lastRegisterAt  time.Time // 最新成功注册时间
	lastKeepaliveAt time.Time // 最新成功保活时间

	lastConnectOperationAt   time.Time //控制操作间隔
	lastRegisterOperationAt  time.Time
	lastKeepaliveOperationAt time.Time

	//状态机控制
	ticker     *time.Ticker       // 周期定时器
	ctx        context.Context    // 控制状态机生命周期
	cancelFunc context.CancelFunc // 停止状态机的函数
}

type Client struct {
	ctx          context.Context //全局上下文
	mng          *ClientManager
	sipUac       *sip.Client  //connectTask中设置
	from         *sip.Address //sip头设置From和Contact
	to           *sip.Address //sip头设置To
	params       *sip.CreateInputParam
	cfg          *gbs.SipConfig
	platformInfo *gb.GbCascadedPlatformEditInput
	subsProxy    common.UPSubscribeProxy
	cliStM       *ClientStatusMachine
}

type CascadeClientParam struct {
	ctx          context.Context
	cfg          *gbs.SipConfig
	subsProxy    common.UPSubscribeProxy
	params       *sip.CreateInputParam
	platformInfo *gb.GbCascadedPlatformEditInput
}

func NewClient(mng *ClientManager, cparams *CascadeClientParam) *Client {
	ctxM, cancelM := context.WithCancel(context.Background()) //状态机用
	casClient := &Client{
		ctx:          cparams.ctx,
		mng:          mng,
		params:       cparams.params,
		cfg:          cparams.cfg,
		platformInfo: cparams.platformInfo,
		subsProxy:    cparams.subsProxy,
		cliStM: &ClientStatusMachine{
			onlineStatus:             false,
			lastRegisterAt:           time.Now(),
			lastKeepaliveAt:          time.Now(),
			lastConnectOperationAt:   time.Now(),
			lastRegisterOperationAt:  time.Now(),
			lastKeepaliveOperationAt: time.Now(),
			ticker:                   time.NewTicker(1 * time.Second), //1秒钟一次检查
			ctx:                      ctxM,
			cancelFunc:               cancelM,
		},
	}

	//向上级发起连接
	casClient.connectTask(true)

	casClient.sipUac.SetInviteRoute(casClient.InviteHandler) //这里定义的一般只能收到
	casClient.sipUac.SetAckRoute(casClient.AckHandler)
	casClient.sipUac.SetByeRoute(casClient.ByeHandler)
	msg := casClient.sipUac.Message()
	msg.Handle(sip.CmdTypeCatalog, casClient.reportCatalog)
	msg.Handle(sip.CmdTypeDeviceInfo, casClient.reportDevInfo)

	//-----移动订阅处理
	//订阅请求
	casClient.sipUac.SetSubscribeRoute(sip.SubscribeCmdTypeMobilePosition, casClient.handleMobilePositionSubscribe)
	//解除请求
	casClient.sipUac.SetUnsubscribeRoute(sip.SubscribeCmdTypeMobilePosition, casClient.handleMobilePositionUnsubscribe)

	//-----TODO：其他类型订阅

	//开启客户端状态机任务
	go casClient.startStatusMachine()
	return casClient
}

func (c *Client) startStatusMachine() {
	for {
		select {
		case <-c.cliStM.ctx.Done():
			c.cliStM.ticker.Stop() //停止定时器
			return
		case <-c.cliStM.ticker.C: //这里只有一个事件，如果processStatus阻塞，旧事件会被丢弃
			c.processStatus()
		}
	}
}

func (c *Client) stopStatusMachine() {
	c.cliStM.cancelFunc()
}

func (c *Client) processStatus() {
	// 1：未连接时执行连接任务
	if !c.cliStM.connectStatus {
		g.Log().Error(c.ctx, "Server IP", c.platformInfo.ServerIp, "reconnect")
		c.connectTask(false)
		return
	}

	// 2：已在线但保活超时，判定为离线
	//TODO：保活超时使用：c.platformInfo.KeepTimeout
	keepTimeoutTime := time.Duration(5*60) * time.Second        //保活超时时间(5*60)
	elapseKeepAliveTime := time.Since(c.cliStM.lastKeepaliveAt) //具体最近的保活经过的时间
	g.Log().Debug(c.ctx, "Server IP", c.platformInfo.ServerIp, "keepTimeoutTime", keepTimeoutTime.Seconds(),
		"elapseKeepAliveTime", elapseKeepAliveTime.Seconds())
	if c.cliStM.onlineStatus && elapseKeepAliveTime > keepTimeoutTime {
		//TODO：若监测到媒体流接收方或媒体流发送方故障或离线,应主动释放媒体链路,停止媒体流的发送
		c.cliStM.onlineStatus = false
		g.Log().Error(c.ctx, "Keepalive timeout. online transfrom to offline")
	}

	// 3：离线状态，执行注册
	if !c.cliStM.onlineStatus {
		g.Log().Info(c.ctx, "Server IP", c.platformInfo.ServerIp, "Offline register")
		c.registerTask()
		return
	}

	//4：在线状态，执行保活
	if c.cliStM.onlineStatus {
		c.keepaliveTask()
	}

	//TODO：注册超时使用：c.platformInfo.Expires
	regTimeoutTime := time.Duration(3600-600) * time.Second   //提前10分钟提前注册
	elapseRegisterTime := time.Since(c.cliStM.lastRegisterAt) //具体最近的注册经过的时间
	g.Log().Debug(c.ctx, "Server IP", c.platformInfo.ServerIp, "regTimeoutTime", regTimeoutTime.Seconds(),
		"elapseRegisterTime", elapseRegisterTime.Seconds())
	if elapseRegisterTime > regTimeoutTime {
		//注册有效期到了，重新注册
		g.Log().Info(c.ctx, "Server IP", c.platformInfo.ServerIp, "Expire register")
		c.registerTask()
	}
}

func (c *Client) connectTask(isInit bool) {
	eslapseTime := time.Since(c.cliStM.lastConnectOperationAt).Seconds()
	if eslapseTime >= 5 || isInit { //控制最低操作间隔
		sipClient, err := sip.NewClient(c.params)
		if err != nil {
			g.Log().Error(c.ctx, "sip NewClient error", err)
			return
		}

		localAddr := sipClient.GetLocalNetAddr()
		clientPort, _ := sip.GetPortFromNetAddr(localAddr)
		//本地需要连接之后才能获得
		fromuri, _ := sip.ParseSipURI(fmt.Sprintf("sip:%s@%s:%d", c.params.SipId, c.params.ClientIp, clientPort))
		fromSipAddr := &sip.Address{
			DisplayName: sip.String{Str: "gbsgf"},
			URI:         &fromuri,
			Params:      sip.NewParams(),
		}

		//远端连接之前已经固定
		touri, err := sip.ParseSipURI(fmt.Sprintf("sip:%s@%s:%d", c.params.PlatformGbId, c.params.ServerIp, c.params.ServerPort))
		toSipAddr := &sip.Address{
			URI:    &touri,
			Params: sip.NewParams(),
		}

		c.from = fromSipAddr
		c.to = toSipAddr
		//设置客户端相关变量
		c.sipUac = sipClient

		c.cliStM.lastConnectOperationAt = time.Now()
		c.cliStM.connectStatus = true //设置连接状态
	}
}

func (c *Client) registerTask() {
	eslapseTime := time.Since(c.cliStM.lastRegisterOperationAt).Seconds()
	if eslapseTime >= 5 { //控制最低操作间隔
		g.Log().Info(c.ctx, "Server IP", c.platformInfo.ServerIp, "run register")
		//网络不通时注册会很耗时
		res, _ := c.register()
		if res {
			g.Log().Info(c.ctx, "Server IP", c.platformInfo.ServerIp, "register success")
			//注册成功，记录注册时间
			c.cliStM.onlineStatus = true
			c.cliStM.lastRegisterAt = time.Now()
			c.cliStM.lastKeepaliveAt = time.Now()
		}
		c.cliStM.lastRegisterOperationAt = time.Now()
	}
}

func (c *Client) keepaliveTask() {
	//TODO：保活超时使用：c.platformInfo.KeepTimeout
	keepTimeoutTime := time.Duration(60-5) * time.Second //提前5秒钟发
	eslapseTime := time.Since(c.cliStM.lastKeepaliveOperationAt)
	if eslapseTime >= keepTimeoutTime { //心跳按照包活时间发送
		//操作间隔按照上级配置规定
		g.Log().Info(c.ctx, "Server IP", c.platformInfo.ServerIp, "Keepalive timeout")
		res, _ := c.keepalive()
		if res {
			g.Log().Info(c.ctx, "Server IP", c.platformInfo.ServerIp, "Keepalive success")
			c.cliStM.lastKeepaliveAt = time.Now()
		}
		c.cliStM.lastKeepaliveOperationAt = time.Now()
	}
}

func (c *Client) wrapRequest(method string, contentType *sip.ContentType, body []byte, opts ...gbs.RequestOption) (*sip.Transaction, error) {
	hb := sip.NewHeaderBuilder().
		SetHost(c.params.ClientIp).
		SetTransport(c.params.TransType).
		SetTo(c.to).
		SetFrom(c.from).
		SetMethod(method).
		SetContact(c.from).
		AddVia(&sip.ViaHop{
			Params: sip.NewParams().Add("branch", sip.String{Str: sip.GenerateBranch()}),
		})
	if contentType != nil {
		hb.SetContentType(contentType)
	}
	req := sip.NewRequest("", method, c.to.URI, sip.DefaultSipVersion, hb.Build(), body)

	for _, opt := range opts {
		opt(req)
	}

	return c.sipUac.Request(req) // sip发起请求
}

// 从订阅请求包装通知请求
func (c *Client) wrapNotifyRequestBySubscribeReq(subsReq *sip.Request, notifyReq *sip.Request, body []byte, opts ...gbs.RequestOption) (*sip.Transaction, error) {
	callid, _ := subsReq.CallID()
	fromAddr, _ := subsReq.To() //反转
	toAddr, _ := subsReq.From()
	cseq, _ := notifyReq.CSeq()

	hb := sip.NewHeaderBuilder().
		SetHost(c.params.ClientIp).
		SetTransport(c.params.TransType).
		SetFrom(&sip.Address{
			DisplayName: fromAddr.DisplayName,
			URI:         fromAddr.Address,
			Params:      fromAddr.Params,
		}).
		SetTo(&sip.Address{
			DisplayName: toAddr.DisplayName,
			URI:         toAddr.Address,
			Params:      toAddr.Params,
		}).
		SetCallID(callid). //保证通知和订阅同一会话
		SetCSeq(cseq).     //使用事件源seq
		SetMethod(sip.MethodNotify).
		SetContact(c.from).
		AddVia(&sip.ViaHop{
			Params: sip.NewParams().Add("branch", sip.String{Str: sip.GenerateBranch()}),
		})

	hb.SetContentType(&sip.ContentTypeXML)
	//c.to.URI： notify destination
	req := sip.NewRequest("", sip.MethodNotify, c.to.URI, sip.DefaultSipVersion, hb.Build(), body)

	for _, opt := range opts {
		opt(req)
	}

	return c.sipUac.Request(req) // sip发起请求
}

func (c *Client) Close() {
	c.stopStatusMachine()
	c.sipUac.Close()
}

func (c *Client) NewRequestFromResponse(method string, resp *sip.Response) *sip.Request {
	//Response没有Contact，而且UAC请求发起要带Contact，所以设置到resp中，用于拷贝
	var contact *sip.ContactHeader
	if contact, _ = resp.Contact(); contact == nil {
		contact = &sip.ContactHeader{
			DisplayName: c.from.DisplayName,
			Address:     &sip.URI{FUser: sip.String{Str: c.cfg.Id}, FHost: c.cfg.Domain},
			Params:      sip.NewParams(),
		}
	}
	//上面一个事务已经结束，但是一个会话还未完成，所以这里要用NewRequestFromResponse来复用头部信息，如CallID
	req := sip.NewRequestFromResponse(method, resp, contact)
	return req
}

func sipResponse(tx *sip.Transaction) (*sip.Response, error) {
	response := tx.GetResponse()
	if response == nil {
		return nil, sip.NewError(nil, "response timeout", "tx key:", tx.Key())
	}
	if response.StatusCode() != sip.StatusOK {
		return response, sip.NewError(nil, "client: ", response.StatusCode(), " ", response.Reason())
	}
	return response, nil
}
