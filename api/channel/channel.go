package channel

import (
	"gbsgf/internal/model/form"
	"gbsgf/internal/model/gb"

	"github.com/gogf/gf/v2/frame/g"
)

// 查询接口（列表）
type ListReq struct {
	g.Meta `path:"/channel/list" method:"get" tags:"Channel" summary:"Get Channels"`
	gb.ListChannelInput
}
type ListRes struct {
	form.PageRes
	List []*gb.GbChannelModel `json:"list" dc:"channel list"`
}

type GetOneReq struct {
	g.Meta `path:"/channel/getone" method:"get" tags:"Channel" summary:"获取通道详情"`
	Id     string `json:"id" v:"required#通道ID不能为空" dc:"通道ID"`
}

type GetOneRes struct {
	Model *gb.GbChannelModel `json:"model" dc:"通道详情"`
}

type ChannnelPlayReq struct {
	g.Meta `path:"/channel/play" method:"post" tags:"Channel" summary:"Play Channel"`
	gb.GbChannelPlayInput
}

type ChannnelPlayRes struct {
	*gb.GbChannelPlayModel `json:"data" dc:"播放结果信息"`
}

type MobilePositionSubscribeReq struct {
	g.Meta `path:"/channel/subscribe/mobileposition" method:"post" tags:"Channel" summary:"mobile position"`
	gb.GbSubsMobilePositionInput
}

type MobilePositionSubscribeRes struct {
	*gb.GbSubsMobilePositionOutput `json:"data" dc:"订阅结果"`
}

type PTZReq struct {
	g.Meta `path:"/channel/ptz" method:"post" tags:"Channel" summary:"ptz control"`
	gb.GbChannelPTZInput
}

type PTZRes struct {
}

type PlaybackCtrStop struct {
	g.Meta `path:"/channel/playback/stop" method:"post" tags:"Channel" summary:"playback stop"`
	gb.GbPlaybackControlInput
}

type PlaybackCtrPause struct {
	g.Meta `path:"/channel/playback/pause" method:"post" tags:"Channel" summary:"playback pause"`
	gb.GbPlaybackControlInput
}

type PlaybackCtrResume struct {
	g.Meta `path:"/channel/playback/resume" method:"post" tags:"Channel" summary:"playback resume"`
	gb.GbPlaybackControlInput
}

type PlaybackCtrSeek struct {
	g.Meta `path:"/channel/playback/seek" method:"post" tags:"Channel" summary:"playback seek"`
	gb.GbPlaybackControlInput
}

type PlaybackCtrSpeed struct {
	g.Meta `path:"/channel/playback/speed" method:"post" tags:"Channel" summary:"playback speed"`
	gb.GbPlaybackControlInput
}

type PlaybackCtrRes struct {
}
