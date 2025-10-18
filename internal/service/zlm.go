// ================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// You can delete these comments if you wish manually maintain this interface file.
// ================================================================================

package service

import (
	"context"
	"gbsgf/internal/model/zlm"
)

type (
	IZlmWebHook interface {
		// 流变化监测
		AddStreamObserver(ctx context.Context, arevent zlm.StreamArriveEvent, streamChan chan int)
		DeleteStreamObserver(ctx context.Context, arevent zlm.StreamArriveEvent)
		OnServerKeepalive(ctx context.Context, in *zlm.OnServerKeepaliveInput) (out *zlm.DefaultOutput, err error)
		OnStreamChanged(ctx context.Context, in *zlm.OnStreamChangedInput) (out *zlm.DefaultOutput, err error)
		OnPlay(ctx context.Context, in *zlm.OnPublishInput) (out *zlm.DefaultOutput, err error)
		OnPublish(ctx context.Context, in *zlm.OnPublishInput) (out *zlm.OnPublishOutput, err error)
		OnStreamNoneReader(ctx context.Context, in *zlm.OnStreamNoneReaderInput) (out *zlm.OnStreamNoneReaderOutput, err error)
		// 见zlm的RtpSession，创建完RtpServer，没有流或者中途断流超时都会触发该事件
		OnRTPServerTimeout(ctx context.Context, in *zlm.OnRTPServerTimeoutInput) (out *zlm.DefaultOutput, err error)
		// 推流被动停止，见zlm的RtpSender，tcp断开连接或者udp的rtcp回复超时，会触发该事件
		OnSendRtpStopped(ctx context.Context, in *zlm.OnSendRtpStoppedInput) (out *zlm.DefaultOutput, err error)
	}
)

var (
	localZlmWebHook IZlmWebHook
)

func ZlmWebHook() IZlmWebHook {
	if localZlmWebHook == nil {
		panic("implement not found for interface IZlmWebHook, forgot register?")
	}
	return localZlmWebHook
}

func RegisterZlmWebHook(i IZlmWebHook) {
	localZlmWebHook = i
}
