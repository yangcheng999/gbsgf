package zlm

const (
	addStreamProxy = "/index/api/addStreamProxy"
	getProxyInfo   = "/index/api/getProxyInfo"
)

type AddStreamProxyRequest struct {
	Vhost         string  `json:"vhost"`
	App           string  `json:"app"`
	Stream        string  `json:"stream"`
	URL           string  `json:"url"`
	RetryCount    int     `json:"retry_count"` // 拉流重试次数，默认为-1 无限重试
	RTPType       int     `json:"rtp_type"`
	TimeoutSec    float32 `json:"timeout_sec"`
	EnableHLS     bool    `json:"enable_hls,omitempty"`
	EnableHLSFMP4 bool    `json:"enable_hls_fmp4,omitempty"`
	EnableMP4     bool    `json:"enable_mp4,omitempty"`
	EnableRTSP    bool    `json:"enable_rtsp,omitempty"`
	EnableRTMP    bool    `json:"enable_rtmp,omitempty"`
	EnableTS      bool    `json:"enable_ts,omitempty"`
	EnableFMP4    bool    `json:"enable_fmp4,omitempty"`
	HLSDemand     bool    `json:"hls_demand,omitempty"`
	RTSPDemand    bool    `json:"rtsp_demand,omitempty"`
	RTMPDemand    bool    `json:"rtmp_demand,omitempty"`
	TSDemand      bool    `json:"ts_demand,omitempty"`
	FMP4Demand    bool    `json:"fmp4_demand,omitempty"`
	EnableAudio   bool    `json:"enable_audio,omitempty"`
	AddMuteAudio  bool    `json:"add_mute_audio,omitempty"`
	MP4SavePath   string  `json:"mp4_save_path,omitempty"`
	MP4MaxSecond  int     `json:"mp4_max_second,omitempty"`
	MP4AsPlayer   bool    `json:"mp4_as_player,omitempty"`
	HLSSavePath   string  `json:"hls_save_path,omitempty"`
	ModifyStamp   int     `json:"modify_stamp,omitempty"`
	AutoClose     bool    `json:"auto_close,omitempty"` // 无人观看是否自动关闭流(不触发无人观看 hook)
}

type AddStreamProxyResponse struct {
	FixedHeader
	Data struct {
		Key string `json:"key"`
	} `json:"data"`
}

type GetStreamProxyRequest struct {
	Key string `json:"key"`
}

type GetStreamProxyResponse struct {
	FixedHeader
	Data struct {
		Status      string `json:"status"`
		LiveSecs    string `json:"liveSecs"`
		RePullCount string `json:"rePullCount"`
	} `json:"data"`
}

// 添加流代理
func (ztp *ZLMTranport) AddStreamProxy(in *AddStreamProxyRequest) (*AddStreamProxyResponse, error) {
	body, err := struct2map(in)
	if err != nil {
		return nil, err
	}
	var resp AddStreamProxyResponse
	if err := ztp.post(addStreamProxy, body, &resp); err != nil {
		return nil, err
	}
	if err := ztp.ErrHandle(resp.Code, resp.Msg); err != nil {
		return nil, err
	}
	return &resp, nil
}

// 查找流代理
func (ztp *ZLMTranport) GetStreamProxy(in *GetStreamProxyRequest) (*GetStreamProxyResponse, error) {
	body, err := struct2map(in)
	if err != nil {
		return nil, err
	}
	var resp GetStreamProxyResponse
	if err := ztp.post(getProxyInfo, body, &resp); err != nil {
		return nil, err
	}
	if err := ztp.ErrHandle(resp.Code, resp.Msg); err != nil {
		return nil, err
	}
	return &resp, nil
}
