// @Copyright  Copyright (c) 2025 YC
// @Author  YC <411249048@qq.com>
// @License MIT
package gbs

import (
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
	gbstk           *GBStack
	resp            *sip.Response
	inviteTarget    *TargetChannel
	deviceId        string
	channelId       string
	streamMainOrSub int
	streamId        string                          //流ID
	transId         string                          //事务ID
	ms              *gb.GbMediaServerPlayInput      //推流媒体服务
	createTime      time.Time                       //创建时间，用于流状态检测
	SdpInfo         *common.CreateInviteSdpUserInfo // SDP所需信息
	SendSSRC        string                          //上级管理SSRC，用于回放流ID创建，本级管理
	RespSSRC        string                          //下级回复SSRC，用于SSRC检测机制
	streamRwm       *sync.RWMutex                   //流列表操作要同步, 防止多次关闭，造成资源管理混乱
	streamClosed    bool                            //流是否被关闭了，防止重复关闭通道引发Panic
}

func (inp *InvitePlayRes) Close() {
	inp.streamRwm.Lock()
	defer inp.streamRwm.Unlock()
	if !inp.streamClosed { //防止被关多次
		inp.streamClosed = true
		g.Log().Info(inp.gbstk.ctx, inp.streamId, "stream closed. ssrc recycling", inp.SendSSRC)
		if inp.SdpInfo.InviteOperation == common.SDPPlay {
			inp.gbstk.realSSRCPool.Put(inp.SendSSRC) //实时视频回收ssrc
		} else {
			inp.gbstk.playbackSSRCPool.Put(inp.SendSSRC) //历史视频回收ssrc
		}
	}
}

// 当前系统中存在的流列表
type StreamsList struct {
	//key事务标识，value是播放回复的对象
	InviteTransMap *conc.Map[string, *InvitePlayRes] //该对象可以处理下级主动结束的会话
	//key是流ID，value是播放状态
	InviteStreamMap *conc.Map[string, *InvitePlayRes] //该对象可以响应流超时处理
}

// 获取信息可直接操作内部元素
// 添加删除都走下面的方法走
func (stl *StreamsList) AddStream(inv *InvitePlayRes) {
	stl.InviteTransMap.Store(inv.transId, inv)
	stl.InviteStreamMap.Store(inv.streamId, inv)
}

func (stl *StreamsList) RemoveByTransID(transID string) {
	if inv, ok := stl.InviteTransMap.Load(transID); ok {
		stl.InviteTransMap.Delete(transID)
		stl.InviteStreamMap.Delete(inv.streamId)
		inv.Close()
	}
}

func (stl *StreamsList) RemoveByStreamID(streamId string) {
	if inv, ok := stl.InviteStreamMap.Load(streamId); ok {
		stl.InviteStreamMap.Delete(streamId)
		stl.InviteTransMap.Delete(inv.transId)
		inv.Close()
	}
}

// 定时检查未正常删除和关闭的播放结果
// 检查规则：
// 0. 检查对象是，StreamResp中创建时间超过60秒对象
// 1. 定时通过流媒体服务接口listRtpServer，列出所有流媒体所有流的信息，组成主键为streamId的map结构RTPServerMap
// 2. 用StreamResp信息去RTPServerMap中检查自己是否还存在，不存在则释放该会话
func (gapi *GBStack) CheckStreams() {
	// 周期执行流检查
	//ticker := time.NewTicker(10 * time.Second) //test
	ticker := time.NewTicker(60 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-gapi.ctx.Done(): // 支持上下文取消
			g.Log().Info(gapi.ctx, "CheckStreams stopped")
			return
		case <-ticker.C:
			g.Log().Info(gapi.ctx, "starting stream check...")
			if gapi.streamList.InviteStreamMap.Len() == 0 {
				g.Log().Info(gapi.ctx, "have no play result")
				continue
			}
			// 步骤1: 获取当前所有活跃的RTSP流信息，组成streamId->流信息的映射
			// 调用流媒体服务接口listRtpServer
			rtspServerMap, err := gapi.listRtpServerMap()
			if err != nil {
				g.Log().Error(gapi.ctx, "failed to get rtp server map", "error", err)
				continue
			}
			// 步骤2: 检查InviteStreamMap中所有流是否有效
			gapi.checkAndCleanStreams(rtspServerMap)
		}
	}
}

// listRtpServerMap 调用流媒体服务接口，返回streamId为键的映射
func (gapi *GBStack) listRtpServerMap() (map[string]interface{}, error) {
	// 实际实现中调用gb.GbMediaServerPlayInput的listRtpServer接口
	// Key: streamID
	activeStreams := make(map[string]interface{})

	mslist, err := service.MediaServer().List(gapi.ctx)
	if err != nil || len(mslist) == 0 {
		return nil, gerror.New("failed to list media servers")
	}
	for _, ms := range mslist {
		//将mediaServer的ports属性Json反序列化
		mediaports, err := global.ParseMediaPorts(ms.Ports)
		if err != nil {
			g.Log().Error(gapi.ctx, "端口反序列化错误", err)
			return nil, gerror.New("端口反序列化错误")
		}

		msin := &gb.GbMediaServerPlayInput{
			Ports: mediaports,
			Model: ms,
		}

		resp, err := service.NodeManager().ListRtpServerInfo(gapi.ctx, msin, &zlm.ListRTPServerRequest{})
		if err != nil {
			g.Log().Error(gapi.ctx, "ListRtpServerInfo异常 ServerId", ms.ServerId, "IP", ms.MediaServer.Ip, " err:", err)
			return nil, gerror.New("ListRtpServerInfo异常")
		}

		for _, data := range resp.Data {
			activeStreams[data.StreamID] = nil //值暂时无用
		}
	}

	return activeStreams, nil
}

// checkAndCleanStreams 检查并清理无效的流会话
func (gapi *GBStack) checkAndCleanStreams(activeStreams map[string]interface{}) {
	// 收集需要删除的流ID
	var streamsToDelete []string

	// 遍历所有流会话
	gapi.streamList.InviteStreamMap.Range(func(streamId string, res *InvitePlayRes) bool {
		// 检查条件1: 创建时间大于一定时间的播放结果
		if time.Since(res.createTime) > 60*time.Second {
			// 检查条件2: 不在活跃流列表中
			if _, exists := activeStreams[streamId]; !exists {
				g.Log().Info(gapi.ctx, "stream expired or not active, will clean up",
					"streamId", streamId,
					"createTime", res.createTime,
					"elapsed", time.Since(res.createTime).Seconds())

				streamsToDelete = append(streamsToDelete, streamId)
			}
		}
		return true // 继续遍历
	})

	// 批量清理无效流会话
	for _, streamId := range streamsToDelete {
		gapi.cleanupStream(streamId)
	}
}

// cleanupStream 清理流相关的所有资源
func (gapi *GBStack) cleanupStream(streamId string) {
	// 从InviteStreamMap中获取流信息
	if res, ok := gapi.streamList.InviteStreamMap.Load(streamId); ok {
		// 通过checkAndCleanStreams判断，需要清理的都是没有流的，所以不需要关闭操作
		// 流映射中删除
		gapi.streamList.RemoveByStreamID(streamId)
		// 目前对下级没有ssrc管理回收机制
		// 给下级发送Bye
		byeReq := gapi.svr.NewRequestFromResponse(res.inviteTarget, sip.MethodBYE, res.resp)
		gapi.sipsvr.Request(byeReq)
		g.Log().Info(gapi.ctx, "stream cleaned up successfully. Send bye.", "streamId", streamId)
	}
}
