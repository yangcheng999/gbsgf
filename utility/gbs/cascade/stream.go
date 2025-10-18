// @Copyright  Copyright (c) 2025 YC
// @Author  YC <411249048@qq.com>
// @License MIT
package cascade

import (
	"context"
	"gbsgf/internal/consts"
	"gbsgf/internal/global"
	"gbsgf/internal/model/gb"
	"gbsgf/internal/service"
	"gbsgf/utility/gbs/common"
	"gbsgf/utility/gbs/sip"
	"gbsgf/utility/zlm"
	"sync"
	"time"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/ixugo/goddd/pkg/conc"
)

type InvitePlayRes struct {
	playRes      *gb.GbChannelPlayModel //当前播放结果
	resp         *sip.Response          //Invite回复的200OK，可用于主动回复Bye
	ssrc         string                 //本级域管理的ssrc，用于标识推流
	transId      string
	inviteSDP    *common.SdpModel
	createTime   time.Time //创建时间
	cli          *Client
	streamChan   chan int      //等流注册成功信号
	streamRwm    *sync.RWMutex //流列表操作要同步
	streamClosed bool          //流是否被关闭了，防止重复关闭通道引发Panic
}

func (inp *InvitePlayRes) Close() {
	inp.streamRwm.Lock()
	defer inp.streamRwm.Unlock()
	if !inp.streamClosed { //防止被关多次
		close(inp.streamChan)
		inp.streamClosed = true
		g.Log().Info(inp.cli.ctx, inp.playRes.StreamId, "stream closed. ssrc recycling", inp.ssrc)
		if inp.inviteSDP.PlayName == common.SDPPlay {
			inp.cli.mng.realSSRCPool.Put(inp.ssrc) //实时视频回收ssrc
		} else {
			inp.cli.mng.playbackSSRCPool.Put(inp.ssrc) //历史视频回收ssrc
		}
	}
}

// 当前系统中存在的流列表
type StreamsList struct {
	ctx context.Context //全局上下文
	//key: 唯一会话ID value：播放结果信息
	//利用该信息Ack的时候，能找到这个流，Byte的时候也能找到这个流
	InviteTransMap *conc.Map[string, *InvitePlayRes]
	//key: 推流SSRC value：播放结果信息
	//推流被动停止的时候，可以找到该流播放结果, 推流标识，可以唯一确定一路推流
	InviteSendSSRCMap *conc.Map[string, *InvitePlayRes]

	//key: 唯一会话ID value：任意值
	//保证同一个业务对象，同时只有一个在进行invite和ack交互，直到完成交互操作
	InviteProcessMap  map[string]chan int
	InviteProcessLock *sync.RWMutex
}

// 判断是否可以进行Invite操作, 该方法仅用于限制实时
func (stl *StreamsList) CanProcessInvite(streamId string) bool {
	stl.InviteProcessLock.Lock()
	defer stl.InviteProcessLock.Unlock()
	_, exists := stl.InviteProcessMap[streamId]
	if exists {
		return false
	} else {
		ch := make(chan int, 1)
		stl.InviteProcessMap[streamId] = ch
		go func() {
			for {
				select {
				case <-ch:
					//外部执行了RemoveInviteProcess
					return
				case <-time.After(20 * time.Second):
					//20秒后Invite-Ack的事务就过期了
					stl.RemoveInviteProcess(streamId)
					return
				}
			}
		}()
		return true
	}
}

func (stl *StreamsList) RemoveInviteProcess(streamId string) {
	stl.InviteProcessLock.Lock()
	defer stl.InviteProcessLock.Unlock()
	ch, exists := stl.InviteProcessMap[streamId]
	if exists {
		close(ch)
		delete(stl.InviteProcessMap, streamId)
	}
}

// 获取信息可直接操作内部元素
// 添加删除都走下面的方法走
func (stl *StreamsList) AddStream(inv *InvitePlayRes) {
	stl.InviteTransMap.Store(inv.transId, inv)
	stl.InviteSendSSRCMap.Store(inv.ssrc, inv)
}

func (stl *StreamsList) RemoveByTransID(transID string) {
	if inv, ok := stl.InviteTransMap.Load(transID); ok {
		stl.InviteTransMap.Delete(transID)
		stl.InviteSendSSRCMap.Delete(inv.ssrc)
		inv.Close()
	}
}

func (stl *StreamsList) RemoveBySSRC(ssrc string) {
	if inv, ok := stl.InviteSendSSRCMap.Load(ssrc); ok {
		stl.InviteSendSSRCMap.Delete(ssrc)
		stl.InviteTransMap.Load(ssrc)
		inv.Close()
	}
}

// 定时检查未正常删除和关闭的播放结果
// 检查规则：
// 0. 检查对象是，invPlayResMap中创建时间超过30秒对象
// 1. 定时通过流媒体服务接口listRtpSender，列出所有流媒体推流的信息，组成主键为ssrc的map结构RTPSendSSRCMap
// 2. 用invPlayResMap信息去RTPSenderMap中查找自己是否还存在
func (st *StreamsList) CheckStreams() {
	// 周期执行推流检查，时间和下级推流检测错开
	//ticker := time.NewTicker(10 * time.Second) //test
	ticker := time.NewTicker(85 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-st.ctx.Done(): // 可替换为实际上下文
			g.Log().Info(st.ctx, "stream check stopped")
			return
		case <-ticker.C:
			//推流信息同步代价比较大，所以当播放结果数量异常大的时候，再做
			//防止ssrc消耗完
			//if st.InviteSendSSRCMap.Len() == 0 { //test
			if st.InviteSendSSRCMap.Len() > 200 { //一般并发不会有这么大
				g.Log().Info(st.ctx, "no active streams to check")
				continue
			}

			// 步骤1: 获取所有活跃推流的SSRC映射
			activeSsrcMap, err := st.listRTPSenderMap()
			if err != nil {
				g.Log().Error(st.ctx, "failed to get active rtp sender map", "error", err)
				continue
			}

			//检查并清理无效推流
			st.checkAndCleanInvalidStreams(activeSsrcMap)
		}
	}
}

// listRTPSenderMap 调用流媒体接口获取活跃推流，返回SSRC为键的映射
func (st *StreamsList) listRTPSenderMap() (map[string]interface{}, error) {
	activeSsrcs := make(map[string]interface{})

	// 1. 获取所有媒体服务器列表（假设通过类似方法获取）
	msList, err := service.MediaServer().List(st.ctx)
	if err != nil || len(msList) == 0 {
		return nil, gerror.New("failed to list media servers")
	}

	// 2. 遍历每个媒体服务器查询活跃推流
	for _, ms := range msList {
		// 解析媒体服务器端口信息
		mediaPorts, err := global.ParseMediaPorts(ms.Ports)
		if err != nil {
			g.Log().Error(st.ctx, "parse media ports failed", "serverId", ms.ServerId, "error", err)
			return nil, gerror.New("parse media ports failed")
		}

		msin := &gb.GbMediaServerPlayInput{
			Ports: mediaPorts,
			Model: ms,
		}

		resp, err := service.NodeManager().ListRtpServerInfo(st.ctx, msin, &zlm.ListRTPServerRequest{})
		if err != nil {
			g.Log().Error(st.ctx, "ListRtpServerInfo异常 ServerId", ms.ServerId, "IP", ms.MediaServer.Ip, " err:", err)
			return nil, gerror.New("ListRtpServerInfo异常")
		}

		for _, data := range resp.Data {
			// 调用listRtpSender接口查询推流信息
			req := &zlm.ListRTPSendRequest{
				VHost:  consts.StreamVHost,
				App:    consts.StreamAPP,
				Stream: data.StreamID,
			}

			resp, err := service.NodeManager().ListRtpSendInfo(st.ctx, msin, req)

			if err != nil {
				g.Log().Error(st.ctx, "list rtp sender failed", "serverId", ms.ServerId, "error", err)
				return nil, gerror.New("list rtp sender failed")
			}

			//收集活跃推流的SSRC
			for _, ssrc := range resp.Data {
				activeSsrcs[ssrc] = nil
			}
		}
	}

	return activeSsrcs, nil
}

// checkAndCleanInvalidStreams 检查并清理无效的推流会话
func (st *StreamsList) checkAndCleanInvalidStreams(activeSsrcs map[string]interface{}) {
	var ssrcsToClean []string

	// 遍历所有推流会话（按SSRC映射）
	st.InviteSendSSRCMap.Range(func(ssrc string, res *InvitePlayRes) bool {
		// 创建时间超过一定的间隔
		if time.Since(res.createTime) > 1*time.Second { //test
			//if time.Since(res.createTime) > 85*time.Second {
			// 检查条件2: 不在活跃推流列表中
			if _, exists := activeSsrcs[ssrc]; !exists {
				g.Log().Info(res.cli.ctx, "inactive stream detected, will clean up",
					"ssrc", ssrc,
					"streamId", res.playRes.StreamId,
					"createTime", res.createTime,
					"elapsed", time.Since(res.createTime).Seconds())

				ssrcsToClean = append(ssrcsToClean, ssrc)
			}
		}
		return true // 继续遍历
	})

	// 批量清理无效推流
	for _, ssrc := range ssrcsToClean {
		st.cleanupStreamBySSRC(ssrc)
	}
}

// cleanupStreamBySSRC 根据SSRC清理推流相关资源
func (st *StreamsList) cleanupStreamBySSRC(ssrc string) {
	// 从SSRC映射中获取推流信息
	if res, ok := st.InviteSendSSRCMap.Load(ssrc); ok {
		// 关闭流通道并回收SSRC
		st.RemoveBySSRC(ssrc)
		g.Log().Info(st.ctx, "stream cleaned up successfully", "ssrc", ssrc, "streamId", res.playRes.StreamId)

		// 发送BYE请求终止会话（如果有响应对象）
		if res.resp != nil && res.cli != nil {
			byeReq := res.cli.NewRequestFromResponse(sip.MethodBYE, res.resp)
			res.cli.sipUac.Request(byeReq)
		}
	}
}
