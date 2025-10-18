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

	"github.com/ixugo/goddd/pkg/conc"
)

var bufferSize uint16 = 65535 - 20 - 8 // IPv4 max size - IPv4 Header size - UDP Header size

// Server sip
type Server struct {
	// udpaddr net.Addr
	udpConn Connection

	txs   *transactions
	subps *subscriptions

	route conc.Map[string, []HandlerFunc]

	port *Port
	host net.IP

	tcpPort     *Port
	tcpListener *net.TCPListener

	tcpaddr net.Addr

	ctx    context.Context
	cancel context.CancelFunc

	from *Address
}

// NewServer sip server
func NewServer(form *Address) *Server {
	ctx, cancel := context.WithCancel(context.TODO())
	srv := &Server{
		txs:    &transactions{txs: map[string]*Transaction{}, rwm: &sync.RWMutex{}},
		subps:  &subscriptions{subs: map[string]*Subscribe{}, rwm: &sync.RWMutex{}},
		ctx:    ctx,
		cancel: cancel,
		from:   form,
	}
	return srv
}

func (s *Server) addRoute(method string, handler ...HandlerFunc) {
	s.route.Store(strings.ToUpper(method), handler)
}

func (s *Server) Register(handler ...HandlerFunc) {
	s.addRoute(MethodRegister, handler...)
}

func (s *Server) Message(handler ...HandlerFunc) *RouteGroup {
	s.addRoute(MethodMessage, handler...)
	return newRouteGroup(MethodMessage, s, handler...)
}

// 重新订阅事件处理
func (s *Server) SetSubsEventHandler(event string, handler SubsHandlerFunc) {
	s.subps.route.Store(event, handler)
}

func (s *Server) SetSubsCloseHander(handler SubsCloseHandlerFunc) {
	s.subps.setCloseHandler(handler)
}

func (s *Server) Notify(handler ...HandlerFunc) *RouteGroup {
	s.addRoute(MethodNotify, handler...)
	return newRouteGroup(MethodNotify, s, handler...)
}

func (s *Server) getTX(key string) *Transaction {
	return s.txs.getTX(key)
}

func (s *Server) mustTX(msg *Request) *Transaction {
	key := getTXKey(msg)
	tx := s.txs.getTX(key)

	if tx == nil {
		if msg.conn.Network() == "udp" {
			tx = s.txs.newTX(key, s.udpConn)
		} else {
			tx = s.txs.newTX(key, msg.conn)
		}
	}
	return tx
}

// 使用回复创建订阅对象
func (s *Server) mustUacSubs(tx *Transaction, msg *Response) {
	var (
		expiresInt int
	)
	key := getSubsKey(msg)
	subs := s.subps.getSubs(key)
	expires, _ := msg.Expires()
	if expires == nil {
		return
	}
	expiresInt = int(*expires)

	if expiresInt == 0 {
		//本级解除订阅，下级回复OK
		if subs != nil {
			subs.Close()
		}
	} else {
		//没有原始订阅请求，属于异常现象
		if tx.req == nil {
			return
		}

		//订阅事件类型，请求时附加
		event, _ := tx.req.Event()
		if event == nil {
			return
		}
		if subs == nil {
			subs = s.subps.newSubs(SUBSCRIBE_UAC, key, expiresInt, event.EventType, tx.req)
		} else {
			subs.setExpires(expiresInt)
			subs.resubs <- 1 //续约
		}
		//设置附加值
		subs.SetTag(tx.tag)
	}
}

// 设置订阅者信息，Notify时使用
func (s *Server) SetSubserByKey(key string, subser interface{}) {
	//以下级会话ID，保存订阅者信息到订阅对象
	s.subps.setSubserByKey(key, subser)
}

func (s *Server) GetSubserByKey(key string) (subser interface{}) {
	//以下级会话ID，从订阅对象中获取订阅者信息
	return s.subps.getSubserByKey(key)
}

func (s *Server) GetSubsByKey(key string) *Subscribe {
	return s.subps.getSubs(key)
}

func (s *Server) UDPConn() Connection {
	return s.udpConn
}

// ListenUDPServer ListenUDPServer
func (s *Server) ListenUDPServer(addr string) {
	udpaddr, err := net.ResolveUDPAddr("udp4", addr)
	if err != nil {
		panic(fmt.Errorf("net.ResolveUDPAddr err[%w]", err))
	}
	s.port = NewPort(udpaddr.Port)
	s.host, err = ResolveSelfIP()
	if err != nil {
		panic(fmt.Errorf("net.ListenUDP resolveip err[%w]", err))
	}
	udp, err := net.ListenUDP("udp", udpaddr)
	if err != nil {
		panic(fmt.Errorf("net.ListenUDP err[%w]", err))
	}
	s.udpConn = NewUDPConnection(udp)
	var (
		raddr net.Addr
		num   int
	)
	buf := make([]byte, bufferSize)
	parser := newParser()
	defer parser.stop()
	go s.handlerListen(parser.out)
	for {
		select {
		case <-s.ctx.Done():
			return
		default:
			num, raddr, err = s.udpConn.ReadFrom(buf)
			if err != nil {
				slog.Error("udp.ReadFromUDP", "err", err)
				continue
			}
			parser.in <- newPacket(append([]byte{}, buf[:num]...), raddr, s.udpConn)
		}
	}
}

// ListenTCPServer 启动 TCP 服务器并监听指定地址。
func (s *Server) ListenTCPServer(addr string) {
	// 解析传入的地址为 TCP 地址
	tcpaddr, err := net.ResolveTCPAddr("tcp4", addr)
	// 如果解析地址失败，则抛出错误
	if err != nil {
		panic(fmt.Errorf("net.ResolveUDPAddr err[%w]", err))
	}
	// 保存解析后的 TCP 地址到服务器结构体
	s.tcpaddr = tcpaddr
	// 创建新的端口实例并保存到服务器结构体
	s.tcpPort = NewPort(tcpaddr.Port)

	// 创建 TCP 监听器
	tcp, err := net.ListenTCP("tcp", tcpaddr)
	// 如果创建监听器失败，则抛出错误
	if err != nil {
		panic(fmt.Errorf("net.ListenUDP err[%w]", err))
	}
	// 确保在方法退出时关闭 TCP 监听器
	// 当这个关闭时 所有的设备的socket都会被关闭
	// defer tcp.Close()
	// 保存 TCP 监听器到服务器结构体
	s.tcpListener = tcp
	// 无限循环接受连接

	for {
		select {
		case <-s.ctx.Done():
			slog.Info("ListenTCPServer Has Been Exits")
			return
		default:
			conn, err := tcp.AcceptTCP()
			if err != nil {
				slog.Error("net.ListenTCP", "err", err, "addr", addr)
				return
			}
			go s.ProcessTcpConn(conn)
		}
	}
}

func (s *Server) Close() {
	if s.cancel != nil {
		s.cancel()
		s.cancel = nil
	}
	if s.udpConn != nil {
		s.udpConn.Close()
		s.udpConn = nil
	}
	if s.tcpListener != nil {
		s.tcpListener.Close()
		s.tcpListener = nil
	}
}

// ProcessTcpConn 处理传入的 TCP 连接。
func (s *Server) ProcessTcpConn(conn net.Conn) {
	defer conn.Close()
	reader := bufio.NewReader(conn)
	c := NewTCPConnection(conn)

	parser := newParser()
	defer parser.stop()
	go s.handlerListen(parser.out)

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

		parser.in <- newPacket(buffer.Bytes(), conn.RemoteAddr(), c)
	}
}

func (s *Server) handlerListen(msgs chan Message) {
	for {
		select {
		case <-s.ctx.Done(): // 监听客户端生命周期结束
			slog.Info("handlerListen exit: server context done")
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
					req.SetDestination(s.tcpaddr)
				}
				s.handlerRequest(req)
			case *Response:
				resp := tmsg
				if resp.conn.Network() == "tcp" {
					resp.SetDestination(s.tcpaddr)
				}
				s.handlerResponse(resp)
			}
		}
	}
}

func (s *Server) handlerRequest(msg *Request) {
	tx := s.mustTX(msg)
	// logrus.Traceln("receive request from:", msg.Source(), ",method:", msg.Method(), "txKey:", tx.key, "message: \n", msg.String())
	key := msg.Method()
	if key == MethodNotify {
		//通知请求处理，订阅要存在
		subs := s.GetSubsByKey(tx.key)
		if subs == nil {
			//回复订阅不存在
			tx.Respond(NewResponseFromRequest("", msg, StatusSubscriptionDoesNotExist,
				StatusText(StatusSubscriptionDoesNotExist), nil))
			return
		}

		subscriptionState, _ := msg.SubscriptionState()
		if subscriptionState == nil {
			//标准要求头部要有这个
			tx.Respond(NewResponseFromRequest("", msg, StatusBadRequest,
				"No subscriptionState header", nil))
			return
		}
	}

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

	handlers, ok := s.route.Load(strings.ToUpper(key))
	if !ok {
		slog.Error("not found handler func,string:", "method", msg.Method(), "msg", msg.String())
		go handlerMethodNotAllowed(msg, tx)
		return
	}

	ctx := newContext(msg, tx)
	ctx.handlers = handlers
	ctx.From = s.from
	ctx.svr = s

	if key == MethodNotify {
		subscriptionState, _ := ctx.Request.SubscriptionState()
		//Subscription-State为terminated时，删除订阅
		if subscriptionState.State == SubscriptionStateTerminated {
			ctx.afterHandlers = func(ctx *Context) {
				subsKey := ctx.Tx.key
				s.subps.getSubs(subsKey).Close()
			}
		}
	}
	go ctx.Next()
}

func (s *Server) handleSubscribeResponse(tx *Transaction, msg *Response) {
	if msg.statusCode != StatusOK {
		return
	}
	cseq, _ := msg.CSeq()
	if cseq != nil && cseq.MethodName == MethodSubscribe {
		//是订阅请求成功的回复, 创建订阅对象
		s.mustUacSubs(tx, msg)
	}
}

func (s *Server) handlerResponse(msg *Response) {
	tx := s.getTX(getTXKey(msg))
	s.handleSubscribeResponse(tx, msg)
	if tx == nil {
		// logrus.Infoln("not found tx. receive response from:", msg.Source(), "message: \n", msg.String())
	} else {
		// logrus.Traceln("receive response from:", msg.Source(), "txKey:", tx.key, "message: \n", msg.String())
		tx.receiveResponse(msg)
	}
}

// Request Request
func (s *Server) Request(req *Request) (*Transaction, error) {
	viaHop, ok := req.ViaHop()
	if !ok {
		return nil, fmt.Errorf("missing required 'Via' header")
	}
	viaHop.Host = s.host.String()
	viaHop.Port = s.port
	if viaHop.Params == nil {
		viaHop.Params = NewParams().Add("branch", String{Str: GenerateBranch()})
	}
	if !viaHop.Params.Has("rport") {
		viaHop.Params.Add("rport", nil)
	}

	tx := s.mustTX(req)
	return tx, tx.Request(req)
}

func handlerMethodNotAllowed(req *Request, tx *Transaction) {
	resp := NewResponseFromRequest("", req, StatusMethodNotAllowed, StatusText(StatusMethodNotAllowed), []byte{})
	tx.Respond(resp)
}

func (s *Server) GetSubs(key string) *Subscribe {
	return s.subps.getSubs(key)
}
