// @Copyright  Copyright (c) 2025 YC
// @Author  YC <411249048@qq.com>
// @License MIT
package common

const (
	DeviceStatusON  = "ON"
	DeviceStatusOFF = "OFF"
	defaultLimit    = 20
	defaultSort     = "-addtime"
	TimeLayout      = "2006-01-02 15:04:05"
)

// 订阅者类型-----------
type SubscriberType int

const (
	SubscriberTypeLocal   SubscriberType = 1 //本地订阅（保存数据库，或者推送）
	SubscriberTypeCascade SubscriberType = 2 //级联订阅（向上级报送）
)

// 流ID首字段标识 Type为下面的常量值
// 实时：Type_DeviceId_ChannelId_主子码流标识
// 回放：Type_DeviceId_ChannelId_开始时间戳_结束时间戳
// 下载：Type_DeviceId_ChannelId_开始时间戳_结束时间戳
const (
	StreamPlayType     = 1
	StreamPlaybackType = 2
	StreamDownloadType = 3
)

// SDP相关
const (
	SDPPlay     = "Play"
	SDPPlayback = "Playback"
	SDPDownload = "Download"

	SDPVideo = "video"
	SDPAudio = "audio"

	SDPProtocalUDP = "RTP/AVP"
	SDPProtocalTCP = "TCP/RTP/AVP"

	// 附录F SDP定义
	// TCP连接方式(表示本 SDP发送者在 RTPoverTCP连接建立时是主动还是被动发起 TCP连接,“active”为主动,“passive”为被动)
	SDPMediaSetup        = "setup"
	SDPMediaSetupPassive = "passive"
	SDPMediaSetupActive  = "active"

	// 附录F，固定使用connection:new (表示采用 RTPoverTCP传输时新建或重用原来的 TCP连接）
	SDPMediaConnection    = "connection"
	SDPMediaConnectionNew = "new"

	SDPMediaStream = "stream" //2016
	//SDPMediaStream = "streamnumber" //2022

	SDPMediaSendonly = "sendonly"
	SDPMediaRecvonly = "recvonly"

	SDPRtpmap                    = "rtpmap"
	SDPSupportedVideoFormat96    = "96" //PS/90000
	SDPSupportedVideoFormat96PS  = "PS/90000"
	SDPSupportedAudioFormat0     = "0" //PCMU/8000
	SDPSupportedAudioFormat0PCMU = "PCMU/8000"
	SDPSupportedAudioFormat8     = "8" //PCMA/8000
	SDPSupportedAudioFormat8PCMA = "PCMA/8000"

	//下面是本级流媒体支持的几种模式：
	LocalPushTcpActive  = 0 // tcp主动模式，tcp客户端主动连接对方并发送rtp（对于上级来说，使用的是Tcp被动模式）
	LocalPushUdpActive  = 1 // udp主动模式，主动发送数据给对方（上级国标UDP模式）
	LocalPushTcpPassive = 2 // tcp被动模式，tcp服务器，等待对方连接并回复rtp（对于上级来说，使用的是Tcp被动模式）
	LocalPushUdpPassive = 3 // udp被动方式，等待对方发送nat打洞包，然后回复rtp至打洞包源地址（国标标准暂无明确说明）
)
