package zlmwebhook

import (
	"gbsgf/internal/model/zlm"

	"github.com/gogf/gf/v2/frame/g"
)

// 服务保活
type OnServerKeepaliveReq struct {
	g.Meta `path:"/on_server_keepalive" method:"post" tags:"zlm_webhook" summary:"OnServerKeepalive"`
	zlm.OnServerKeepaliveInput
}

type OnServerKeepaliveRes struct {
	*zlm.DefaultOutput
}

// 流发布
type OnPublishReq struct {
	g.Meta `path:"/on_publish" method:"post" tags:"zlm_webhook" summary:"OnPublish"`
	zlm.OnPublishInput
}

type OnPublishRes struct {
	*zlm.OnPublishOutput
}

// 流播放
type OnPlayReq struct {
	g.Meta `path:"/on_play" method:"post" tags:"zlm_webhook" summary:"OnPlay"`
	zlm.OnPublishInput
}

type OnPlayRes struct {
	*zlm.DefaultOutput
}

// 流无人观看
type OnStreamNoneReaderReq struct {
	g.Meta `path:"/on_stream_none_reader" method:"post" tags:"zlm_webhook" summary:"OnStreamNoneReader"`
	zlm.OnStreamNoneReaderInput
}
type OnStreamNoneReaderRes struct {
	*zlm.OnStreamNoneReaderOutput
}

// 服务器超时事件
type OnRTPServerTimeoutReq struct {
	g.Meta `path:"/on_rtp_server_timeout" method:"post" tags:"zlm_webhook" summary:"OnRTPServerTimeout"`
	zlm.OnRTPServerTimeoutInput
}
type OnRTPServerTimeoutRes struct {
	*zlm.DefaultOutput
}

// 流发生变化
type OnStreamChangedReq struct {
	g.Meta `path:"/on_stream_changed" method:"post" tags:"zlm_webhook" summary:"OnStreamChanged"`
	zlm.OnStreamChangedInput
}
type OnStreamChangedRes struct {
	*zlm.DefaultOutput
}

// 推流被动停止
type OnSendRtpStoppedReq struct {
	g.Meta `path:"/on_send_rtp_stopped" method:"post" tags:"zlm_webhook" summary:"SendRtpStopped"`
	zlm.OnStreamChangedInput
}
type OnSendRtpStoppedRes struct {
	*zlm.DefaultOutput
}
