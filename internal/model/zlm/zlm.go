package zlm

//流注册事件
type StreamArriveEvent struct {
	Stream   string
	ServerID string
}

//推流被动停止事件
type StreamSendStopEvent struct {
	Stream   string
	ServerID string
	SSRC     string //本级向上级推流的ssrc，统一管理，不会重复
}

//收流超时事件
type StreamTimeoutEvent struct {
	Stream   string
	ServerID string
	SSRC     string //本级接收下级推流的ssrc，由上下级协商，下级回复的优先
}

// 通用回复
type DefaultOutput struct {
	Code int    `json:"code"` // 错误代码，0 代表允许推流
	Msg  string `json:"msg"`  // 不允许推流时的错误提示
}

// 媒体服务保活
// 服务器定时上报时间，上报间隔可配置
type OnServerKeepaliveInput struct {
	Data          KeepAliveData `json:"data"`
	HookIndex     int           `json:"hook_index"`
	MediaServerID string        `json:"mediaServerId"`
}

type KeepAliveData struct {
	Buffer                int `json:"Buffer"`
	BufferLikeString      int `json:"BufferLikeString"`
	BufferList            int `json:"BufferList"`
	BufferRaw             int `json:"BufferRaw"`
	Frame                 int `json:"Frame"`
	FrameImp              int `json:"FrameImp"`
	MediaSource           int `json:"MediaSource"`
	MultiMediaSourceMuxer int `json:"MultiMediaSourceMuxer"`
	RtmpPacket            int `json:"RtmpPacket"`
	RtpPacket             int `json:"RtpPacket"`
	Socket                int `json:"Socket"`
	TCPClient             int `json:"TcpClient"`
	TCPServer             int `json:"TcpServer"`
	TCPSession            int `json:"TcpSession"`
	UDPServer             int `json:"UdpServer"`
	UDPSession            int `json:"UdpSession"`
}

// 流发生变化
// 流注册或注销时触发此事件；
type OnStreamChangedInput struct {
	Regist           bool       `json:"regist"`
	AliveSecond      int        `json:"aliveSecond"`
	App              string     `json:"app"`
	BytesSpeed       int        `json:"bytesSpeed"`
	CreateStamp      int        `json:"createStamp"`
	MediaServerID    string     `json:"mediaServerId"`
	OriginSock       OriginSock `json:"originSock"`
	OriginType       int        `json:"originType"`
	OriginTypeStr    string     `json:"originTypeStr"`
	OriginURL        string     `json:"originUrl"`
	ReaderCount      int        `json:"readerCount"`
	Schema           string     `json:"schema"`
	Stream           string     `json:"stream"`
	TotalReaderCount int        `json:"totalReaderCount"`
	Tracks           []Tracks   `json:"tracks"`
	Vhost            string     `json:"vhost"`
}

type OriginSock struct {
	Identifier string `json:"identifier"`
	LocalIP    string `json:"local_ip"`
	LocalPort  int    `json:"local_port"`
	PeerIP     string `json:"peer_ip"`
	PeerPort   int    `json:"peer_port"`
}

type Tracks struct {
	Channels    int     `json:"channels,omitempty"`
	CodecID     int     `json:"codec_id"`
	CodecIDName string  `json:"codec_id_name"`
	CodecType   int     `json:"codec_type"`
	Ready       bool    `json:"ready"`
	SampleBit   int     `json:"sample_bit,omitempty"`
	SampleRate  int     `json:"sample_rate,omitempty"`
	Fps         float32 `json:"fps,omitempty"`
	Height      int     `json:"height,omitempty"`
	Width       int     `json:"width,omitempty"`
}

// 流发布/流播放
// 播放流时会触发此事件。如果流不存在，则首先触发 on_play 事件，然后触发 on_stream_not_found 事件
// 播放rtsp流时，如果该流开启了rtsp专用认证（on_rtsp_realm），则不会触发on_play事件
type OnPublishInput struct {
	MediaServerID string `json:"mediaServerId"`
	App           string `json:"app"`
	ID            string `json:"id"`     // TCP 链接唯一 ID
	IP            string `json:"ip"`     // 推流器 ip
	Params        string `json:"params"` // 推流 url 参数
	Port          int    `json:"port"`   // 推流器端口号
	Schema        string `json:"schema"` // 推流的协议，可能是 rtsp、rtmp
	Stream        string `json:"stream"`
	Vhost         string `json:"vhost"` // 流虚拟主机
}

type OnPublishOutput struct {
	*DefaultOutput
	AddMuteAudio   *bool   `json:"add_mute_audio,omitempty"`
	ContinuePushMs *int    `json:"continue_push_ms,omitempty"`
	EnableAudio    *bool   `json:"enable_audio,omitempty"`
	EnableFmp4     *bool   `json:"enable_fmp4,omitempty"`
	EnableHls      *bool   `json:"enable_hls,omitempty"`
	EnableHlsFmp4  *bool   `json:"enable_hls_fmp4,omitempty"`
	EnableMp4      *bool   `json:"enable_mp4,omitempty"`
	EnableRtmp     *bool   `json:"enable_rtmp,omitempty"`
	EnableRtsp     *bool   `json:"enable_rtsp,omitempty"`
	EnableTs       *bool   `json:"enable_ts,omitempty"`
	HlsSavePath    *string `json:"hls_save_path,omitempty"`
	ModifyStamp    *bool   `json:"modify_stamp,omitempty"`
	Mp4AsPlayer    *bool   `json:"mp4_as_player,omitempty"`
	Mp4MaxSecond   *int    `json:"mp4_max_second,omitempty"`
	Mp4SavePath    *string `json:"mp4_save_path,omitempty"`
	AutoClose      *bool   `json:"auto_close,omitempty"`
	StreamReplace  *string `json:"stream_replace,omitempty"`
}

// 流无人观看，协议 schema 是随机的，看哪种协议最晚注册
type OnStreamNoneReaderInput struct {
	App           string `json:"app"`           // 流应用名
	Schema        string `json:"schema"`        // rtsp 或 rtmp
	Stream        string `json:"stream"`        // 流 ID
	Vhost         string `json:"vhost"`         // 流虚拟主机
	MediaServerID string `json:"mediaServerId"` // 服务器 id,通过配置文件设置
}

type OnStreamNoneReaderOutput struct {
	Code  int  `json:"code"`
	Close bool `json:"close"`
}

// 服务器超时事件
// openRtpServer接口调用后，rtp server长时间未收到数据
type OnRTPServerTimeoutInput struct {
	LocalPort     int    `json:"local_port"`    // 本地端口
	ReUsePort     bool   `json:"re_use_port"`   // 是否端口复用
	SSRC          uint32 `json:"ssrc"`          // 流SSRC
	App           string `json:"app"`           // 流应用名
	StreamID      string `json:"stream_id"`     // 流ID
	TCPMode       int    `json:"tcp_mode"`      // 收流模式
	MediaServerID string `json:"mediaServerId"` // 服务器 id,通过配置文件设置
}

type OnSendRtpStoppedInput struct {
	App           string `json:"app"`    // 流应用名
	Stream        string `json:"stream"` // 流 ID
	Vhost         string `json:"vhost"`  // 流虚拟主机
	SSRC          string `json:"ssrc"`   //
	OriginType    int    `json:"originType"`
	OriginTypeStr string `json:"originTypeStr"`
	OriginUrl     string `json:"originUrl"`
	Msg           string `json:"msg"`
	Err           int    `json:"err"`
	MediaServerID string `json:"mediaServerId"` // 服务器 id,通过配置文件设置
}
