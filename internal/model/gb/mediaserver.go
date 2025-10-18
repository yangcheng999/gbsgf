package gb

import (
	"gbsgf/internal/model/entity"
)

// 查询输入参数
type LisMeidaServerInput struct {
}

// 查询结果记录
type GbMediaServerModel struct {
	*entity.MediaServer
}

// 删除输入参数
type GBMediaServerDeleteInput struct {
	ServerID interface{} `json:"serverId" v:"required#ID不能为空" dc:"媒体服务ID"`
}

// 新增/修改
type GbMediaServerEditInput struct {
	ID                int    `json:"id" dc:"主键"`
	ServerID          string `json:"serverId" v:"required|length:1,255" dc:"业务ID，和流媒体服务ID对应"`
	Ip                string `json:"ip" v:"length:1,50" dc:"媒体服务器IP地址, 信令服务通信访问媒体服务用"`
	HookIp            string `json:"hookIp" v:"length:1,50" dc:"回调IP地址, 媒体服务向信令服务推送信息 "`
	SdpIp             string `json:"sdpIp" v:"length:1,50" dc:"SDP协议IP地址，下级推流目标地址"`
	StreamIp          string `json:"streamIp" v:"length:1,50" dc:"拉流播放用流地址IP"`
	Ports             string `json:"ports" v:"required|length:1,255" dc:"端口配置，JSON格式字符串"`
	AutoConfig        int    `json:"autoConfig" v:"in:0,1" dc:"是否自动配置，0-否，1-是，默认0"`
	Secret            string `json:"secret" v:"length:1,50" dc:"密钥"`
	Type              string `json:"type" v:"length:1,50" dc:"服务器类型，默认zlm"`
	RtpEnable         int    `json:"rtpEnable" v:"in:0,1" dc:"是否启用RTP，0-否，1-是，默认0"`
	RtpportRange      string `json:"rtpportRange" v:"length:1,50" dc:"RTP端口范围"`
	SendRtpportRange  string `json:"sendRtpportRange" v:"length:1,50" dc:"发送RTP端口范围"`
	RecordAssistPort  int    `json:"recordAssistPort" v:"between:1,65535" dc:"录像辅助端口"`
	CreateTime        string `json:"createTime" v:"length:1,50" dc:"创建时间"`
	UpdateTime        string `json:"updateTime" v:"length:1,50" dc:"更新时间"`
	HookAliveInterval int    `json:"hookAliveInterval" v:"min:0" dc:"回调心跳间隔时间"`
	RecordPath        string `json:"recordPath" v:"length:1,255" dc:"录像存储路径"`
	RecordDay         int    `json:"recordDay" v:"min:0" dc:"录像保存天数，默认7天"`
	TranscodeSuffix   string `json:"transcodeSuffix" v:"length:1,255" dc:"转码后缀"`
}

type MediaServerPorts struct {
	HTTP     int `json:"http"`
	HTTPS    int `json:"https"`
	RTMP     int `json:"rtmp"`
	FLV      int `json:"flv"`
	FLVs     int `json:"flvs"`
	WsFLV    int `json:"ws_flv"`
	WsFLVs   int `json:"ws_flvs"`
	RTMPs    int `json:"rtmps"`
	RTPPorxy int `json:"rtpporxy"`
	RTSP     int `json:"rtsp"`
	RTSPs    int `json:"rtsps"`
}

// 播放用媒体服务输入参数
type GbMediaServerPlayInput struct {
	Ports *MediaServerPorts   //json反序列化后的端口信息
	Model *GbMediaServerModel //原始服务信息
}

// 负载均衡获取时的输出参数
type GbMediaServerLoadBalanceModel struct {
	Ports *MediaServerPorts   //json反序列化后的端口信息
	Model *GbMediaServerModel //原始服务信息
}

// 删除输入参数
type GbMediaServerDeleteInput struct {
	Id interface{} `json:"id" v:"required#设备ID不能为空" dc:"媒体服务ID"`
}
