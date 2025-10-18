package sip

import (
	"bufio"
	"bytes"
	"context"
	"fmt"
	"io"
	"log/slog"
	"net"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/ixugo/goddd/pkg/conc"
)

const (
	ClientTransportUDP = 1
	ClientTransportTCP = 2
	ConnectTimeout     = 5 //5S
)

// udp或者tcp连接
type Client struct {
	clctx      context.Context //客户端生命周期控制用
	conn       Connection      //这里用于发送消息
	cancel     context.CancelFunc
	dstAddress string   //连接字符串（%s:%s）
	laddr      net.Addr //本地网络地址
	raddr      net.Addr //远端网络地址

	txs   *transactions
	subps *subscriptions

	sipPort *Port  //设置via头部用
	sipHost string //设置via头部用

	route     conc.Map[string, []HandlerFunc]
	subsroute conc.Map[string, SubsReqHandlerFunc] //key：{Event}_Unsubscribe or {Event}_Subscribe
}

type CreateInputParam struct {
	TransType    int
	SipId        string //本地信令ID
	ClientIp     string //客户端信令地址
	ClientPort   int    //客户端信令端口
	ServerIp     string //目标信令地址
	ServerPort   int    //目标信令端口
	PlatformGbId string //目标平台信令ID
	PlatId       uint64 //平台主键
}

func GetPortFromNetAddr(addr net.Addr) (int, error) {
	// 根据连接类型进行类型断言
	switch addrT := addr.(type) {
	case *net.TCPAddr:
		return addrT.Port, nil
	case *net.UDPAddr:
		return addrT.Port, nil
	default:
		return 0, fmt.Errorf("不支持的地址类型: %T", addrT)
	}
}

func NewClient(cparam *CreateInputParam) (cli *Client, err error) {
	dstAddressStr := fmt.Sprintf("%s:%d", cparam.ServerIp, cparam.ServerPort)
	clctx, cancel := context.WithCancel(context.Background())
	if cparam.TransType == ClientTransportTCP {
		var baseConn net.Conn
		dstAddress, resolveErr := net.ResolveTCPAddr("tcp4", dstAddressStr)
		if resolveErr != nil {
			err = fmt.Errorf("解析TCP地址失败: %v", resolveErr)
			return nil, err
		}
		if cparam.ClientPort == 0 {
			// 本地随机端口
			baseConn, err = net.DialTimeout("tcp", dstAddress.String(), ConnectTimeout*time.Second)
			if err != nil {
				return nil, fmt.Errorf("tcp连接失败: %v", err)
			}
		} else {
			// 本地固定端口
			localAddr, err := net.ResolveTCPAddr("tcp4", fmt.Sprintf(":%d", cparam.ClientPort))
			if err != nil {
				return nil, fmt.Errorf("tcp4 解析本地地址失败: %v", err)
			}

			// 创建拨号器并设置参数
			dialer := &net.Dialer{
				LocalAddr: localAddr,                    // 本地固定地址和端口
				Timeout:   ConnectTimeout * time.Second, // 连接超时时间
			}

			// 建立连接
			baseConn, err = dialer.Dial("tcp", dstAddress.String())
			if err != nil {
				return nil, fmt.Errorf("tcp连接失败: %v", err)
			}
		}

		localPort, _ := GetPortFromNetAddr(baseConn.LocalAddr())
		if err == nil {
			// Connection封装了基础的net.Con, 便于读写操作
			conn := NewTCPConnection(baseConn)
			cli = &Client{
				clctx:      clctx,
				conn:       conn,
				cancel:     cancel,
				dstAddress: dstAddressStr,
				laddr:      baseConn.LocalAddr(),
				raddr:      baseConn.RemoteAddr(),
				txs:        &transactions{txs: map[string]*Transaction{}, rwm: &sync.RWMutex{}},
				subps:      &subscriptions{subs: map[string]*Subscribe{}, rwm: &sync.RWMutex{}},
				sipPort:    NewPort(localPort),
				sipHost:    cparam.ClientIp,
			}
			go cli.handleTcpConn(baseConn, conn)
		}
	} else {
		var baseConn *net.UDPConn
		//tcp以外当udp处理
		dstAddress, resolveErr := net.ResolveUDPAddr("udp4", dstAddressStr)
		if resolveErr != nil {
			err = fmt.Errorf("解析UDP地址失败: %v", resolveErr)
			return nil, err
		}

		if cparam.ClientPort == 0 {
			// 本地端口随机
			baseConn, err = net.ListenUDP("udp4", nil)
			if err != nil {
				return nil, fmt.Errorf("ClientPort == 0 udp4 ListenUDP error: %v", err)
			}
		} else {
			// 本地固定端口
			localAddr, err := net.ResolveUDPAddr("udp4", fmt.Sprintf(":%d", cparam.ClientPort))
			if err != nil {
				// 处理本地地址解析错误
				return nil, fmt.Errorf("udp4 解析本地地址失败: %v", err)
			}
			// 使用指定的本地固定端口拨号
			baseConn, err = net.ListenUDP("udp4", localAddr)
			if err != nil {
				return nil, fmt.Errorf("udp4 ListenUDP error: %v", err)
			}
		}

		localPort, _ := GetPortFromNetAddr(baseConn.LocalAddr())
		if err == nil {
			conn := NewUDPConnection(baseConn)
			cli = &Client{
				clctx:      clctx,
				conn:       conn,
				cancel:     cancel,
				dstAddress: dstAddressStr,
				laddr:      baseConn.LocalAddr(),
				raddr:      dstAddress,
				txs:        &transactions{txs: map[string]*Transaction{}, rwm: &sync.RWMutex{}},
				subps:      &subscriptions{subs: map[string]*Subscribe{}, rwm: &sync.RWMutex{}},
				sipPort:    NewPort(localPort),
				sipHost:    cparam.ClientIp,
			}
			go cli.handleUdpConn(baseConn)
		} else {
			// 处理拨号错误，可能是端口已被占用等原因
			return nil, fmt.Errorf("UDP拨号失败: %v", err)
		}
	}
	return
}

func (c *Client) GetLocalNetAddr() net.Addr {
	return c.laddr
}

// TCP流式，和UDP数据包处理方式不一样
func (c *Client) handleTcpConn(baseCon net.Conn, conn Connection) {
	//这里关闭会不会和Close方法里面的冲突?
	defer conn.Close()
	//tcp需要更复杂的读取逻辑，所以用Reader封装
	reader := bufio.NewReader(conn)
	//启动解析器协程
	parser := newParser()
	defer parser.stop()
	//监听处理解析器的输出结果协程
	go c.handlerListen(parser.out)
	for {
		var buffer bytes.Buffer
		bodyLen := 0
		for {
			// 读取一行数据，以 '\n' 为结束符
			line, err := reader.ReadBytes('\n')
			if err != nil {
				// logrus.Debugln("tcp conn read error:", err)
				//这里虽然可以判断网络断开连接，但是不立即处理，重新注册时更新缓存连接
				return
			}
			buffer.Write(line)
			if len(line) <= 2 {
				if bodyLen <= 0 {
					break
				}

				bodyBuf := make([]byte, bodyLen)
				n, err := io.ReadFull(reader, bodyBuf)
				if err != nil || n != bodyLen {
					slog.Error(`error while read full`, "err", err)
				}
				buffer.Write(bodyBuf)
				break
			}

			if strings.Contains(string(line), "Content-Length") {
				s := strings.Split(string(line), ":")
				value := strings.Trim(s[len(s)-1], " \r\n")
				bodyLen, err = strconv.Atoi(value)
				if err != nil {
					slog.Error("parse Content-Length failed")
					break
				}
			}
		}

		parser.in <- newPacket(buffer.Bytes(), baseCon.RemoteAddr(), conn)
	}
}

func (c *Client) handleUdpConn(baseCon net.Conn) {
	var (
		raddr net.Addr
		num   int
		err   error
	)
	buf := make([]byte, bufferSize)
	//启动解析器协程
	parser := newParser()
	defer parser.stop()
	//监听处理解析器的输出结果协程
	go c.handlerListen(parser.out)
	for {
		select {
		case <-c.clctx.Done():
			return
		default:
			num, raddr, err = c.conn.ReadFrom(buf)
			if err != nil {
				slog.Error("udp.ReadFromUDP", "err", err)
				continue
			}
			parser.in <- newPacket(append([]byte{}, buf[:num]...), raddr, c.conn)
		}
	}
}

func (c *Client) handlerListen(msgs chan Message) {
	for {
		select {
		case <-c.clctx.Done(): // 监听客户端生命周期结束
			slog.Info("handlerListen exit: client context done")
			return // 退出协程
		case msg, ok := <-msgs: // 监听消息通道，同时检测通道是否关闭
			if !ok { // 通道已关闭（如parser停止）
				slog.Info("handlerListen exit: msgs channel closed")
				return // 退出协程
			}
			// 处理消息
			switch tmsg := msg.(type) {
			case *Request:
				req := tmsg
				if req.conn.Network() == "tcp" {
					req.SetDestination(c.raddr)
				}
				c.handlerRequest(req)
			case *Response:
				resp := tmsg
				if resp.conn.Network() == "tcp" {
					resp.SetDestination(c.raddr)
				}
				c.handlerResponse(resp)
			}
		}
	}
}

func (c *Client) handleSubscribeRequest(tx *Transaction, msg *Request) {
	key := msg.Method()
	if key == MethodSubscribe {
		//是订阅请求
		c.mustUasSubs(tx, msg)
	}
}

func (c *Client) handlerRequest(msg *Request) {
	tx := c.mustTX(msg)
	c.handleSubscribeRequest(tx, msg) //订阅在这里处理
	key := msg.Method()
	if key == MethodMessage || key == MethodNotify {
		if l, ok := msg.ContentLength(); !ok || l.Equals(0) {
			slog.Error("ContentLength is empty")
			return
		}
		body := msg.Body()
		var msg MessageReceive
		if err := XMLDecode(body, &msg); err != nil {
			slog.Error("xml decode err")
			return
		}
		key += "-" + msg.CmdType
	}

	handlers, ok := c.route.Load(strings.ToUpper(key))
	if !ok {
		slog.Error("not found handler func,string:", "method", msg.Method(), "msg", msg.String())
		go handlerMethodNotAllowed(msg, tx)
		return
	}

	ctx := newContext(msg, tx)
	ctx.handlers = handlers
	ctx.cli = c
	go ctx.Next()
}

func (c *Client) handlerResponse(msg *Response) {
	tx := c.getTX(getTXKey(msg))
	if tx == nil {
		// logrus.Infoln("not found tx. receive response from:", msg.Source(), "message: \n", msg.String())
	} else {
		// logrus.Traceln("receive response from:", msg.Source(), "txKey:", tx.key, "message: \n", msg.String())
		tx.receiveResponse(msg)
	}
}

func (c *Client) Close() {
	c.cancel()     // 触发 ctx.Done()，通知所有关联协程退出
	c.conn.Close() // 关闭底层连接，促使读写协程退出
}

// Request Request
func (c *Client) Request(req *Request) (*Transaction, error) {
	//连接和对方地址，在sip内侧设置
	req.SetConnection(c.conn)   //用于发送
	req.SetDestination(c.raddr) //用于指定目标地址

	viaHop, ok := req.ViaHop()
	if !ok {
		return nil, fmt.Errorf("missing required 'Via' header")
	}
	viaHop.Host = c.sipHost
	viaHop.Port = c.sipPort
	if viaHop.Params == nil {
		viaHop.Params = NewParams().Add("branch", String{Str: GenerateBranch()})
	}
	if !viaHop.Params.Has("rport") {
		viaHop.Params.Add("rport", nil)
	}

	tx := c.mustTX(req)
	return tx, tx.Request(req)
}

func (c *Client) getTX(key string) *Transaction {
	return c.txs.getTX(key)
}

func (c *Client) mustTX(msg *Request) *Transaction {
	key := getTXKey(msg)
	tx := c.txs.getTX(key)

	if tx == nil {
		tx = c.txs.newTX(key, c.conn)
	}
	return tx
}

func (c *Client) SetSubserByKey(key string, subser interface{}) {
	//以上级会话ID，保存订阅者信息到订阅对象
	c.subps.setSubserByKey(key, subser)
}

func (c *Client) GetSubserByKey(key string) (subser interface{}) {
	//以上级会话ID，从订阅对象中获取订阅者信息
	return c.subps.getSubserByKey(key)
}

func (c *Client) GetSubs(key string) *Subscribe {
	return c.subps.getSubs(key)
}

// 请阅请求
func (c *Client) mustUasSubs(tx *Transaction, msg *Request) {
	var (
		expiresInt int
	)
	key := getSubsKey(msg)
	subs := c.subps.getSubs(key)
	expires, _ := msg.Expires()
	if expires == nil {
		//缺失话，使用默认值
		expiresInt = DefaultExpires
	} else {
		expiresInt = int(*expires)
		if expiresInt < DefaultMinExpires {
			//小于最小过期时间，返回
			tx.Respond(NewResponseFromRequest("", msg, StatusIntervalTooSmall, StatusText(StatusIntervalTooSmall), nil),
				func(res *Response) {
					res.AppendHeader(&GenericHeader{
						HeaderName: "Min-Expires",
						Contents:   strconv.Itoa(DefaultMinExpires),
					})
				})
			return
		}
	}

	//订阅事件类型，请求必须要带
	event, _ := msg.Event()
	if event == nil {
		return
	}

	subsContext := &SubsReqContext{
		Request: msg,
		Tx:      tx,
		Expires: expiresInt,
	}

	if expiresInt == 0 {
		//上级取消订阅
		if subs != nil {
			key := genUnsubsEventKey(event.EventType)
			handler, ok := c.subsroute.Load(key)
			if ok {
				handler(subsContext)
			}
			//解除订阅，不管怎么样先关闭
			subs.Close()
		}
	} else {
		key := genSubsEventKey(event.EventType)
		handler, ok := c.subsroute.Load(key)
		if ok {
			res := handler(subsContext)
			if res {
				if subs == nil {
					//新订阅
					subs = c.subps.newSubs(SUBSCRIBE_UAS, key, expiresInt, event.EventType, msg)
				} else {
					//续约
					subs.setExpires(expiresInt)
					subs.resubs <- 1 //续约
				}
			}
		} else {
			//489 Bad Event（不支持/无效-事件）
			tx.Respond(NewResponseFromRequest("", msg, StatusBadEvent, StatusText(StatusBadEvent), nil))
		}
	}
}

func (c *Client) SetSubscribeRoute(event string, handler SubsReqHandlerFunc) {
	key := genSubsEventKey(event)
	c.subsroute.Store(key, handler)
}

func (c *Client) SetUnsubscribeRoute(event string, handler SubsReqHandlerFunc) {
	key := genUnsubsEventKey(event)
	c.subsroute.Store(key, handler)
}

func (c *Client) addRoute(method string, handler ...HandlerFunc) {
	c.route.Store(strings.ToUpper(method), handler)
}

func (c *Client) SetInviteRoute(handler ...HandlerFunc) {
	c.addRoute(MethodInvite, handler...)
}

func (c *Client) SetAckRoute(handler ...HandlerFunc) {
	c.addRoute(MethodACK, handler...)
}

func (c *Client) SetByeRoute(handler ...HandlerFunc) {
	c.addRoute(MethodBYE, handler...)
}

func (c *Client) Message(handler ...HandlerFunc) *ClientRouteGroup {
	c.addRoute(MethodMessage, handler...)
	return newClientRouteGroup(MethodMessage, c, handler...)
}

func (c *Client) SetTxDestory(destory TxDestoryInf) {
	c.txs.SetTxDestory(destory)
}
