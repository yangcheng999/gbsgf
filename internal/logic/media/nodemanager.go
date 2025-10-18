// @Copyright  Copyright (c) 2025 YC
// @Author  YC <411249048@qq.com>
// @License MIT
package media

import (
	"context"
	"fmt"
	"gbsgf/internal/consts"
	"gbsgf/internal/global"
	"gbsgf/internal/model/gb"
	"gbsgf/internal/service"
	"time"

	"gbsgf/utility/simple"
	"gbsgf/utility/zlm"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/ixugo/goddd/pkg/conc"
)

type (
	sNodeManager struct {
		ztp                zlm.ZLMTranport
		onlineCheckRunning bool
		quit               chan struct{}
		serverStMap        conc.Map[string, *MediaServerStatus]
	}
)

type MediaServerStatus struct {
	IsOnline      bool
	LastUpdatedAt time.Time
}

func init() {
	service.RegisterNodeManager(NewNodeManager())
}

func NewNodeManager() service.INodeManager {
	nodem := sNodeManager{
		ztp:                zlm.NewZLMTranport(),
		onlineCheckRunning: false,
		quit:               make(chan struct{}, 1),
	}
	return &nodem
}

// 定时检查服务是否离线
func (nodem *sNodeManager) onlineCheck(ctx context.Context) {
	if nodem.onlineCheckRunning {
		g.Log().Info(ctx, "NodeManager onlineCheck is already running")
		return
	}
	nodem.onlineCheckRunning = true
	ticker := time.NewTicker(3 * time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-nodem.quit:
			return
		case <-ticker.C:
			// 先固定 10 秒保活
			const KeepaliveInterval = 2 * 10 * time.Second
			nodem.serverStMap.Range(func(serverID string, ms *MediaServerStatus) bool {
				isOffline := time.Since(ms.LastUpdatedAt) >= KeepaliveInterval
				ms.IsOnline = !isOffline
				g.Log().Info(ctx, "sNodeManager onlineCheck serverID", serverID, "IsOnline", ms.IsOnline,
					" LastUpdatedAt", ms.LastUpdatedAt.String(), " Now", time.Now().String())
				return true
			})
		}
	}
}

func (nodem *sNodeManager) connectAndConfigure(ctx context.Context, msin *gb.GbMediaServerModel, mediaPorts *gb.MediaServerPorts) error {
	url := fmt.Sprintf("http://%s:%d", msin.Ip, mediaPorts.HTTP)
	engine := nodem.ztp.SetConfig(zlm.Config{
		URL:    url,
		Secret: msin.Secret,
	})

	//取到配置，对比信息是否有变化

	webHookPrefix := simple.RouterPrefix(ctx, consts.WebHookApi)

	//TODO: 端口等其他参数设置
	//TODO: HOOK地址端口由什么决定？？
	req := zlm.SetServerConfigRequest{
		GeneralMediaServerID:   zlm.GetStringPointer(msin.ServerId),
		HookEnable:             zlm.GetStringPointer("1"),
		HookOnFlowReport:       zlm.GetStringPointer(""),
		HookOnPlay:             zlm.GetStringPointer(fmt.Sprintf("%s/on_play", webHookPrefix)),
		HookOnRtpServerTimeout: zlm.GetStringPointer(fmt.Sprintf("%s/on_rtp_server_timeout", webHookPrefix)),
		HookOnPublish:          zlm.GetStringPointer(fmt.Sprintf("%s/on_publish", webHookPrefix)),
		HookOnStreamNoneReader: zlm.GetStringPointer(fmt.Sprintf("%s/on_stream_none_reader", webHookPrefix)),
		HookOnRecordTs:         zlm.GetStringPointer(""),
		HookOnRtspAuth:         zlm.GetStringPointer(""),
		HookOnRtspRealm:        zlm.GetStringPointer(""),
		HookOnShellLogin:       zlm.GetStringPointer(""),
		HookOnStreamChanged:    zlm.GetStringPointer(fmt.Sprintf("%s/on_stream_changed", webHookPrefix)),
		HookOnServerKeepalive:  zlm.GetStringPointer(fmt.Sprintf("%s/on_server_keepalive", webHookPrefix)),
		HookTimeoutSec:         zlm.GetStringPointer("20"),
		// TODO: 回调时间间隔有问题
		HookAliveInterval: zlm.GetStringPointer(fmt.Sprint(msin.HookAliveInterval)),
		// 推流断开后可以在超时时间内重新连接上继续推流，这样播放器会接着播放。
		// 置0关闭此特性(推流断开会导致立即断开播放器)
		// 此参数不应大于播放器超时时间
		// 优化此消息以更快的收到流注销事件
		ProtocolContinuePushMs: zlm.GetStringPointer("3000"),
		RtpProxyPortRange:      &msin.RtpportRange,
	}

	_, err := engine.SetServerConfig(&req)
	if err != nil {
		return err
	}

	nodem.serverStMap.Store(msin.ServerId, &MediaServerStatus{
		IsOnline:      true,
		LastUpdatedAt: time.Now(),
	})

	return err
}

// 跟随服务启动
func (nodem *sNodeManager) StartOnlineCheck(ctx context.Context) {
	g.Log().Info(ctx, "StartOnlineCheck start")
	go nodem.onlineCheck(ctx)
	g.Log().Info(ctx, "StartOnlineCheck end")
}

// 跟随业务要求，是否执行配置
func (nodem *sNodeManager) ConfigAll(ctx context.Context) error {
	mediaServers, err := service.MediaServer().List(ctx)
	if err != nil {
		g.Log().Error(ctx, "获取流媒体服务列表失败", err)
		return err
	}

	for _, ms := range mediaServers {
		g.Log().Info(ctx, "连接配置媒体服务", ms.ServerId, ":", ms.Ip)
		mediaPorts, err := global.ParseMediaPorts(ms.Ports)
		if err != nil {
			go nodem.ConfigOne(ctx, ms, mediaPorts)
		}
	}

	return nil
}

func (nodem *sNodeManager) ConfigOne(ctx context.Context, msin *gb.GbMediaServerModel, mediaPorts *gb.MediaServerPorts) error {
	return nodem.connectAndConfigure(ctx, msin, mediaPorts)
}

func (nodem *sNodeManager) Keepalive(ctx context.Context, serverID string) {
	g.Log().Info(ctx, "MediaServer Keepalive:", serverID)
	value, ok := nodem.serverStMap.Load(serverID)
	if !ok {
		return
	}
	value.LastUpdatedAt = time.Now()
	g.Log().Info(ctx, "MediaServer Keepalive updated", serverID)
}

// 负载均衡获取，播放时用
func (s *sNodeManager) GetLoadBalanceOneByServerId(ctx context.Context, serverId string) (mediaLBServer *gb.GbMediaServerLoadBalanceModel, err error) {
	var (
		mediaports  *gb.MediaServerPorts
		mediaServer *gb.GbMediaServerModel
	)

	if serverId != "auto" {
		mediaServer, err = service.MediaServer().GetOneByServerId(ctx, serverId)
		if mediaServer == nil {
			g.Log().Error(ctx, "获取媒体服务失败 serverId", serverId)
			if err != nil {
				g.Log().Error(ctx, "获取媒体服务失败 err", err.Error())
			}
			return nil, gerror.New("获取媒体服务失败 serverId=" + serverId)
		}
		//将mediaServer的ports属性Json反序列化
		mediaports, err = global.ParseMediaPorts(mediaServer.Ports)
		if err != nil {
			g.Log().Error(ctx, "端口反序列化", err)
			return nil, err
		}
	} else {
		// TODO: 负载均衡选择流媒体节点
	}

	if mediaServer == nil {
		g.Log().Error(ctx, "未配置媒体服务")
		return nil, gerror.New("未配置媒体服务")
	}

	mediaLBServer = &gb.GbMediaServerLoadBalanceModel{
		Ports: mediaports,
		Model: mediaServer,
	}
	return
}

func (nodem *sNodeManager) CheckStreamExist(ctx context.Context, streamId string) (mediaLBServer *gb.GbMediaServerLoadBalanceModel, exist bool) {
	mslist, _ := service.MediaServer().List(ctx)
	for _, ms := range mslist {
		//将mediaServer的ports属性Json反序列化
		mediaports, err := global.ParseMediaPorts(ms.Ports)
		if err != nil {
			g.Log().Error(ctx, "端口反序列化错误", err)
			continue
		}
		msin := &gb.GbMediaServerPlayInput{
			Ports: mediaports,
			Model: ms,
		}

		resp, err := nodem.GetRtpInfo(ctx, msin, &zlm.GetRTPInfoRequest{
			StreamID: streamId,
		})

		if err != nil || resp.Exist == false {
			g.Log().Error(ctx, "查询流不存在, ServerId", ms.ServerId, "IP", ms.MediaServer.Ip, " err:", err)
			continue
		}

		g.Log().Error(ctx, "查询流存在, ServerId", ms.ServerId, "IP", ms.MediaServer.Ip)
		mediaLBServer = &gb.GbMediaServerLoadBalanceModel{
			Ports: mediaports,
			Model: ms,
		}
		return mediaLBServer, true
	}
	return nil, false
}

// 判断指定媒体服务，指定媒体业务对象流是否存在
func (nodem *sNodeManager) CheckSpecPlayStreamExist(ctx context.Context, playModel *gb.GbChannelPlayModel,
	streamId string) (exists bool, err error) {
	msin := &gb.GbMediaServerPlayInput{
		Ports: playModel.MediaServer.Ports,
		Model: playModel.MediaServer.Model,
	}
	req := &zlm.GetRTPInfoRequest{
		StreamID: streamId,
	}
	resp, err := nodem.GetRtpInfo(ctx, msin, req)
	if err == nil {
		exists = resp.Exist
	}
	return
}

// OpenRTPServer 开启RTP服务器
func (nodem *sNodeManager) OpenRTPServer(ctx context.Context, msin *gb.GbMediaServerPlayInput,
	in *zlm.OpenRTPServerRequest) (*zlm.OpenRTPServerResponse, error) {
	addr := fmt.Sprintf("http://%s:%d", msin.Model.Ip, msin.Ports.HTTP)
	//设置zlm地址和访问密钥
	e := nodem.ztp.SetConfig(zlm.Config{
		URL:    addr,
		Secret: msin.Model.Secret,
	})
	return e.OpenRTPServer(in)
}

// CloseRTPServer 关闭RTP服务器
func (nodem *sNodeManager) CloseRTPServer(ctx context.Context, msin *gb.GbMediaServerPlayInput,
	in *zlm.CloseRTPServerRequest) (*zlm.CloseRTPServerResponse, error) {
	addr := fmt.Sprintf("http://%s:%d", msin.Model.Ip, msin.Ports.HTTP)
	//设置zlm地址和访问密钥
	e := nodem.ztp.SetConfig(zlm.Config{
		URL:    addr,
		Secret: msin.Model.Secret,
	})
	return e.CloseRTPServer(in)
}

func (nodem *sNodeManager) GetRtpInfo(ctx context.Context, msin *gb.GbMediaServerPlayInput,
	in *zlm.GetRTPInfoRequest) (*zlm.GetRTPInfoResponse, error) {
	addr := fmt.Sprintf("http://%s:%d", msin.Model.Ip, msin.Ports.HTTP)
	//设置zlm地址和访问密钥
	e := nodem.ztp.SetConfig(zlm.Config{
		URL:    addr,
		Secret: msin.Model.Secret,
	})
	return e.GetRTPInfo(in)
}

// 列出所有推流信息
func (nodem *sNodeManager) ListRtpSendInfo(ctx context.Context, msin *gb.GbMediaServerPlayInput,
	in *zlm.ListRTPSendRequest) (*zlm.ListRTPSendResponse, error) {
	addr := fmt.Sprintf("http://%s:%d", msin.Model.Ip, msin.Ports.HTTP)
	//设置zlm地址和访问密钥
	e := nodem.ztp.SetConfig(zlm.Config{
		URL:    addr,
		Secret: msin.Model.Secret,
	})
	return e.ListRtpSender(in)
}

func (nodem *sNodeManager) ListRtpServerInfo(ctx context.Context, msin *gb.GbMediaServerPlayInput,
	in *zlm.ListRTPServerRequest) (*zlm.ListRTPServerResponse, error) {
	addr := fmt.Sprintf("http://%s:%d", msin.Model.Ip, msin.Ports.HTTP)
	//设置zlm地址和访问密钥
	e := nodem.ztp.SetConfig(zlm.Config{
		URL:    addr,
		Secret: msin.Model.Secret,
	})
	return e.ListRtpServer(in)
}

// 更新RtpServer的SSRC值，防止串流
func (nodem *sNodeManager) UpdateRtpServerSSRC(ctx context.Context, msin *gb.GbMediaServerPlayInput,
	in *zlm.UpdateRtpServerSSRCRequest) (*zlm.UpdateRtpServerSSRCResponse, error) {
	addr := fmt.Sprintf("http://%s:%d", msin.Model.Ip, msin.Ports.HTTP)
	//设置zlm地址和访问密钥
	e := nodem.ztp.SetConfig(zlm.Config{
		URL:    addr,
		Secret: msin.Model.Secret,
	})
	return e.UpdateRtpServerSSRC(in)
}

func (nodem *sNodeManager) StartSendRtp(ctx context.Context, msin *gb.GbMediaServerPlayInput,
	in *zlm.SendRTPRequest) (*zlm.SendRTPResponse, error) {
	addr := fmt.Sprintf("http://%s:%d", msin.Model.Ip, msin.Ports.HTTP)
	//设置zlm地址和访问密钥
	e := nodem.ztp.SetConfig(zlm.Config{
		URL:    addr,
		Secret: msin.Model.Secret,
	})
	return e.StartSendRTP(in)
}

func (nodem *sNodeManager) StartSendRtpPassive(ctx context.Context, msin *gb.GbMediaServerPlayInput,
	in *zlm.SendRTPPassiveRequest) (*zlm.SendRTPPassiveResponse, error) {
	addr := fmt.Sprintf("http://%s:%d", msin.Model.Ip, msin.Ports.HTTP)
	//设置zlm地址和访问密钥
	e := nodem.ztp.SetConfig(zlm.Config{
		URL:    addr,
		Secret: msin.Model.Secret,
	})
	return e.StartSendRtpPassive(in)
}

func (nodem *sNodeManager) StopSendRtp(ctx context.Context, msin *gb.GbMediaServerPlayInput,
	in *zlm.StopSendRTPRequest) (*zlm.StopSendRTPResponse, error) {
	addr := fmt.Sprintf("http://%s:%d", msin.Model.Ip, msin.Ports.HTTP)
	//设置zlm地址和访问密钥
	e := nodem.ztp.SetConfig(zlm.Config{
		URL:    addr,
		Secret: msin.Model.Secret,
	})
	return e.StopSendRTP(in)
}

func (nodem *sNodeManager) AddStreamProxy(ctx context.Context, msin *gb.GbMediaServerPlayInput,
	in *zlm.AddStreamProxyRequest) (*zlm.AddStreamProxyResponse, error) {
	addr := fmt.Sprintf("http://%s:%d", msin.Model.Ip, msin.Ports.HTTP)
	//设置zlm地址和访问密钥
	e := nodem.ztp.SetConfig(zlm.Config{
		URL:    addr,
		Secret: msin.Model.Secret,
	})
	return e.AddStreamProxy(in)
}

func (nodem *sNodeManager) GetStreamProxy(ctx context.Context, msin *gb.GbMediaServerPlayInput,
	in *zlm.GetStreamProxyRequest) (*zlm.GetStreamProxyResponse, error) {
	addr := fmt.Sprintf("http://%s:%d", msin.Model.Ip, msin.Ports.HTTP)
	//设置zlm地址和访问密钥
	e := nodem.ztp.SetConfig(zlm.Config{
		URL:    addr,
		Secret: msin.Model.Secret,
	})
	return e.GetStreamProxy(in)
}

func (nodem *sNodeManager) Close(ctx context.Context) {
	g.Log().Info(ctx, "NodeManager is closing...")
	close(nodem.quit)
	g.Log().Info(ctx, "NodeManager is Closed")
}
