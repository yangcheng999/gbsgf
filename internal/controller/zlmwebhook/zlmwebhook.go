package zlmwebhook

import (
	"context"
	hookapi "gbsgf/api/zlmwebhook"
	"gbsgf/internal/service"
)

var (
	ZLMWebHook = zlmWebHook{}
)

type zlmWebHook struct{}

// 服务保活
func (c *zlmWebHook) OnServerKeepalive(ctx context.Context, req *hookapi.OnServerKeepaliveReq) (res *hookapi.OnServerKeepaliveRes, err error) {
	res = new(hookapi.OnServerKeepaliveRes)
	res.DefaultOutput, err = service.ZlmWebHook().OnServerKeepalive(ctx, &req.OnServerKeepaliveInput)
	return
}

// 流发布
func (c *zlmWebHook) OnPublish(ctx context.Context, req *hookapi.OnPublishReq) (res *hookapi.OnPublishRes, err error) {
	res = new(hookapi.OnPublishRes)
	res.OnPublishOutput, err = service.ZlmWebHook().OnPublish(ctx, &req.OnPublishInput)
	return
}

// 流播放
func (c *zlmWebHook) OnPlay(ctx context.Context, req *hookapi.OnPlayReq) (res *hookapi.OnPlayRes, err error) {
	res = new(hookapi.OnPlayRes)
	res.DefaultOutput, err = service.ZlmWebHook().OnPlay(ctx, &req.OnPublishInput)
	return
}

// 流无人观看
func (c *zlmWebHook) OnStreamNoneReader(ctx context.Context, req *hookapi.OnStreamNoneReaderReq) (res *hookapi.OnStreamNoneReaderRes, err error) {
	res = new(hookapi.OnStreamNoneReaderRes)
	res.OnStreamNoneReaderOutput, err = service.ZlmWebHook().OnStreamNoneReader(ctx, &req.OnStreamNoneReaderInput)
	return
}

// 服务器超时事件
func (c *zlmWebHook) OnRTPServerTimeout(ctx context.Context, req *hookapi.OnRTPServerTimeoutReq) (res *hookapi.OnRTPServerTimeoutRes, err error) {
	res = new(hookapi.OnRTPServerTimeoutRes)
	res.DefaultOutput, err = service.ZlmWebHook().OnRTPServerTimeout(ctx, &req.OnRTPServerTimeoutInput)
	return
}

// 流发生变化
func (c *zlmWebHook) OnStreamChanged(ctx context.Context, req *hookapi.OnStreamChangedReq) (res *hookapi.OnStreamChangedRes, err error) {
	res = new(hookapi.OnStreamChangedRes)
	res.DefaultOutput, err = service.ZlmWebHook().OnStreamChanged(ctx, &req.OnStreamChangedInput)
	return
}
