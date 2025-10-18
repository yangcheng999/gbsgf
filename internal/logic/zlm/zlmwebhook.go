// @Copyright  Copyright (c) 2025 YC
// @Author  YC <411249048@qq.com>
// @License MIT
package zlm

import (
	"context"
	"gbsgf/internal/model/zlm"
	"gbsgf/internal/service"
	"gbsgf/utility/gbs"
	"gbsgf/utility/gbs/cascade"
	"gbsgf/utility/gbs/common"
	"strings"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/ixugo/goddd/pkg/conc"
)

type (
	sZlmWebHook struct {
		//暂且设计实现同一业务对象路流，同时只能有一个监听者
		streamArriveNotify conc.Map[zlm.StreamArriveEvent, chan int]
	}
)

func init() {
	service.RegisterZlmWebHook(NewZlmWebHook())
}

func NewZlmWebHook() service.IZlmWebHook {
	return &sZlmWebHook{}
}

func newDefaultOutputOK() *zlm.DefaultOutput {
	return &zlm.DefaultOutput{Code: 0, Msg: "success"}
}

// 流变化监测
func (s *sZlmWebHook) AddStreamObserver(ctx context.Context, arevent zlm.StreamArriveEvent, streamChan chan int) {
	s.streamArriveNotify.Store(arevent, streamChan)
}

func (s *sZlmWebHook) DeleteStreamObserver(ctx context.Context, arevent zlm.StreamArriveEvent) {
	s.streamArriveNotify.Delete(arevent)
}

func (s *sZlmWebHook) OnServerKeepalive(ctx context.Context, in *zlm.OnServerKeepaliveInput) (out *zlm.DefaultOutput, err error) {
	service.NodeManager().Keepalive(ctx, in.MediaServerID)
	out = newDefaultOutputOK()
	return
}

func (s *sZlmWebHook) OnStreamChanged(ctx context.Context, in *zlm.OnStreamChangedInput) (out *zlm.DefaultOutput, err error) {
	g.Log().Info(ctx, "流状态变化", "app", in.App, "stream", in.Stream, "schema", in.Schema, "mediaServerID", in.MediaServerID)
	if strings.ToLower(in.Schema) == "rtsp" {
		if in.Regist {
			//流注册
			arevent := zlm.StreamArriveEvent{
				Stream:   in.Stream,
				ServerID: in.MediaServerID,
			}
			//这里采用等的机制
			if ch, ok := s.streamArriveNotify.Load(arevent); ok {
				g.Log().Info(ctx, "流注册通知 app", in.App, "stream", in.Stream, "schema", in.Schema, "mediaServerID", in.MediaServerID)
				ch <- 1 //通知流注册成功
				s.streamArriveNotify.Delete(arevent)
			}
		} else {
			//流注销
			//TODO:
		}
	}
	return
}

func (s *sZlmWebHook) OnPlay(ctx context.Context, in *zlm.OnPublishInput) (out *zlm.DefaultOutput, err error) {
	// 这里也能做鉴权，看业务需要
	out = newDefaultOutputOK()
	return
}

func (s *sZlmWebHook) OnPublish(ctx context.Context, in *zlm.OnPublishInput) (out *zlm.OnPublishOutput, err error) {
	g.Log().Info(ctx, "推流鉴权", "app", in.App, "stream", in.Stream, "schema", in.Schema, "mediaServerID", in.MediaServerID)
	//TODO: 推流鉴权
	out = &zlm.OnPublishOutput{
		DefaultOutput: newDefaultOutputOK(),
	}
	return
}

// 无人观看停止/收流超时停止 复用
func (s *sZlmWebHook) stopPlay(ctx context.Context, streamId string) {
	g.Log().Info(ctx, "stopRealPlay streamId", streamId)
	streamInfo, err := common.ParseDevChannelByStreamId(streamId)
	if err == nil {
		g.Log().Info(ctx, "Sip StopPlay", streamId)
		gbs.Instance().STK.StopPlay(streamInfo, streamId)
	} else {
		g.Log().Error(ctx, "流ID格式不正确, 未执行Sip停止流程")
	}
}

func (s *sZlmWebHook) OnStreamNoneReader(ctx context.Context, in *zlm.OnStreamNoneReaderInput) (out *zlm.OnStreamNoneReaderOutput, err error) {
	g.Log().Info(ctx, "无人观看", "app", in.App, "stream", in.Stream, "mediaServerID", in.MediaServerID)
	//无人观看时，停止下级推流
	if in.App == "rtp" {
		s.stopPlay(ctx, in.Stream)
	}
	out = &zlm.OnStreamNoneReaderOutput{Close: true}
	return
}

// 见zlm的RtpSession，创建完RtpServer，没有流或者中途断流超时都会触发该事件
func (s *sZlmWebHook) OnRTPServerTimeout(ctx context.Context, in *zlm.OnRTPServerTimeoutInput) (out *zlm.DefaultOutput, err error) {
	g.Log().Info(ctx, "rtp 收流超时", "local_port", in.LocalPort, "ssrc", in.SSRC, "stream_id", in.StreamID, "mediaServerID", in.MediaServerID)
	out = newDefaultOutputOK()
	g.Log().Info(ctx, "rtp 收流超时 ssrc", in.SSRC)
	//和无人观看一样，执行停止播放组合操作
	if in.App == "rtp" {
		s.stopPlay(ctx, in.StreamID)
	}
	return
}

// 推流被动停止，见zlm的RtpSender，tcp断开连接或者udp的rtcp回复超时，会触发该事件
func (s *sZlmWebHook) OnSendRtpStopped(ctx context.Context, in *zlm.OnSendRtpStoppedInput) (out *zlm.DefaultOutput, err error) {
	g.Log().Info(ctx, "rtp 收流超时 OnSendRtpStopped", in)
	out = newDefaultOutputOK()
	if in.App == "rtp" {
		cascade.MgrInstance().RtpSendStop(in.SSRC)
	}
	return
}
