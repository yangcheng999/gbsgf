// @Copyright  Copyright (c) 2025 YC
// @Author  YC <411249048@qq.com>
// @License MIT
package cascade

import (
	"context"
	"gbsgf/internal/model/gb"
	"gbsgf/internal/service"
	"gbsgf/utility/gbs"
	"gbsgf/utility/gbs/common"
	"gbsgf/utility/gbs/sip"
	"sync"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/ixugo/goddd/pkg/conc"
	"github.com/jinzhu/copier"
)

type ClientManager struct {
	ctx context.Context //全局上下文
	//key是上级平台国标ID，只是连接对象
	platformConMap   *conc.Map[string, *Client]
	cfg              *gbs.SipConfig
	subsProxy        common.UPSubscribeProxy
	realSSRCPool     *common.SSRCPool //实时播放流标识池
	playbackSSRCPool *common.SSRCPool //回放下载流标识池
	streamList       *StreamsList     //向上推流统一管理
}

var sMng *ClientManager

// 国标服务实例
func MgrInstance() *ClientManager {
	if sMng == nil {
		panic("gbsvr uninitialized.")
	}
	return sMng
}

func NewClientManager(ctx context.Context) (*ClientManager, func()) {
	var conf gbs.SipConfig
	g.Cfg().MustGet(ctx, "sip").Scan(&conf)
	mng := &ClientManager{
		ctx:              ctx,
		platformConMap:   &conc.Map[string, *Client]{},
		cfg:              &conf,
		realSSRCPool:     common.NewSSRCPool(ctx, 0, conf.Domain, 10000),
		playbackSSRCPool: common.NewSSRCPool(ctx, 1, conf.Domain, 10000),
		streamList: &StreamsList{
			ctx:               ctx,
			InviteTransMap:    &conc.Map[string, *InvitePlayRes]{},
			InviteSendSSRCMap: &conc.Map[string, *InvitePlayRes]{},
			InviteProcessMap:  make(map[string]chan int),
			InviteProcessLock: &sync.RWMutex{},
		},
	}
	sMng = mng //赋值全局访问
	mng.LoadPlatform()
	go mng.streamList.CheckStreams()
	return mng, mng.Close
}

func (mng *ClientManager) Close() {
	mng.platformConMap.Range(func(key string, value *Client) bool {
		value.Close()
		return true
	})
	mng.platformConMap.Clear()
}

func (mng *ClientManager) addNewPlatform(plat *gb.GbCascadedPlatformEditInput) {
	var (
		transType int = sip.ClientTransportUDP //默认UDP
		clientIp  string
	)

	if plat.Transport == "TCP" {
		transType = sip.ClientTransportTCP
	}

	clientIp = plat.ClientIp
	if clientIp == "" {
		clientIp = mng.cfg.IP //如果未配置，则填写配置文件IP
	}

	if plat.Expires == "" {
		plat.Expires = "3600"
	}

	params := &sip.CreateInputParam{
		TransType:    transType,
		SipId:        mng.cfg.Id,
		ClientIp:     clientIp,        //这个要支持配置，因为对方可能看到我的地址可能是Nat过的
		ClientPort:   plat.ClientPort, //0表示随机
		ServerIp:     plat.ServerIp,
		ServerPort:   plat.ServerPort,
		PlatformGbId: plat.ServerGbId,
		PlatId:       plat.ID,
	}

	cparams := &CascadeClientParam{
		ctx:          mng.ctx,
		cfg:          mng.cfg,
		subsProxy:    mng.subsProxy,
		params:       params,
		platformInfo: plat,
	}

	client := NewClient(mng, cparams)

	mng.platformConMap.Store(plat.ServerGbId, client)
}

func (mng *ClientManager) LoadPlatform() {
	list, _ := service.Platform().GetAll(mng.ctx)
	for _, plat := range list {
		dstPlatform := new(gb.GbCascadedPlatformEditInput)
		err := copier.Copy(dstPlatform, plat.CascadedPlatform)
		if err != nil {
			g.Log().Error(mng.ctx, "EditPlatform copy error", err)
			continue
		}
		mng.addNewPlatform(dstPlatform)
	}
}

func (mng *ClientManager) EditPlatform(in *gb.GbCascadedPlatformEditInput) {
	//LoadAndDelete如果对象不存在，loaded也是true
	client, _ := mng.platformConMap.LoadAndDelete(in.ServerGbId)
	if client != nil {
		//如果存在，先停止现有的
		client.Close()
	}
	mng.addNewPlatform(in)
}

func (mng *ClientManager) SetSubsProxy(proxy common.UPSubscribeProxy) {
	mng.subsProxy = proxy
}

func (mng *ClientManager) RtpSendStop(ssrc string) {
	//向上级发送Bye
	invPlayRes, ok := mng.streamList.InviteSendSSRCMap.Load(ssrc)
	if ok {
		//Bye指令，找到则移除
		byeReq := invPlayRes.cli.NewRequestFromResponse(sip.MethodBYE, invPlayRes.resp)
		invPlayRes.cli.sipUac.Request(byeReq)
		mng.streamList.RemoveBySSRC(ssrc)
	} else {
		g.Log().Info(mng.ctx, "invPlayRes load fail. ssrc:", ssrc)
	}
}
