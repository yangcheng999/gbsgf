package zlm

const (
	openRtpServer       = `/index/api/openRtpServer`
	closeRtpServer      = `/index/api/closeRtpServer`
	getRtpInfo          = `/index/api/getRtpInfo`
	listRtpSender       = `/index/api/listRtpSender`
	listRtpServer       = `/index/api/listRtpServer`
	updateRtpServerSSRC = `/index/api/updateRtpServerSSRC`
	getMediaInfo        = `/index/api/getMediaInfo`
	startSendRtp        = `/index/api/startSendRtp`
	startSendPassiveRtp = `/index/api/startSendRtpPassive`
	stopSendRtp         = `/index/api/stopSendRtp`
	getSnapshot         = `/index/api/getSnap`
)

type OpenRTPServerResponse struct {
	Code int    `json:"code"`
	Msg  string `json:"msg"`
	Port int    `json:"port"` // 接收端口，方便获取随机端口号
}
type OpenRTPServerRequest struct {
	Port     int    `json:"port"`      // 接收端口，0 则为随机端口
	TCPMode  int8   `json:"tcp_mode"`  // 0 udp 模式，1 tcp 被动模式, 2 tcp 主动模式。 (兼容 enable_tcp 为 0/1)
	StreamID string `json:"stream_id"` // 该端口绑定的流 ID，该端口只能创建这一个流(而不是根据 ssrc 创建多个)
}

// 创建 GB28181 RTP 接收端口，如果该端口接收数据超时，则会自动被回收(不用调用 closeRtpServer 接口)
func (ztp *ZLMTranport) OpenRTPServer(in *OpenRTPServerRequest) (*OpenRTPServerResponse, error) {
	body, err := struct2map(in)
	if err != nil {
		return nil, err
	}
	var resp OpenRTPServerResponse
	if err := ztp.post(openRtpServer, body, &resp); err != nil {
		return nil, err
	}
	if err := ztp.ErrHandle(resp.Code, resp.Msg); err != nil {
		return nil, err
	}
	return &resp, nil
}

type CloseRTPServerRequest struct {
	StreamID string `json:"stream_id"` // 调用 openRtpServer 接口时提供的流 ID
}

type CloseRTPServerResponse struct {
	Code int `json:"code"`
	Hit  int `json:"hit"` // 是否找到记录并关闭
}

// 关闭 GB28181 RTP 接收端口
func (ztp *ZLMTranport) CloseRTPServer(in *CloseRTPServerRequest) (*CloseRTPServerResponse, error) {
	body, err := struct2map(in)
	if err != nil {
		return nil, err
	}
	var resp CloseRTPServerResponse
	if err := ztp.post(closeRtpServer, body, &resp); err != nil {
		return nil, err
	}
	if err := ztp.ErrHandle(resp.Code, "rtp close err"); err != nil {
		return nil, err
	}
	return &resp, nil
}

type GetRTPInfoRequest struct {
	StreamID string `json:"stream_id"` // 调用 openRtpServer 接口时提供的流 ID
}

type GetRTPInfoResponse struct {
	Code  int  `json:"code"`
	Exist bool `json:"exist"` // 流是否存在
}

type ListRTPSendRequest struct {
	VHost  string `json:"vhost"`  //__defaultVhost__
	App    string `json:"app"`    //
	Stream string `json:"stream"` //
}

type ListRTPSendResponse struct {
	Data []string `json:"data"` //ssrc的数组
}

type ListRTPServerRequest struct {
}

type RTPServerData struct {
	VHost    string `json:"vhost"`     //__defaultVhost__
	App      string `json:"app"`       //
	StreamID string `json:"stream_id"` //
	Port     int    `json:"Port"`      //
}

type ListRTPServerResponse struct {
	Data []RTPServerData `json:"data"` //ssrc的数组
}

type SendRTPRequest struct {
	VHost   string `json:"vhost"`    //__defaultVhost__
	App     string `json:"app"`      //
	Stream  string `json:"stream"`   //
	SSRC    string `json:"ssrc"`     //
	DstUrl  string `json:"dst_url"`  //
	DstPort int    `json:"dst_port"` //
	IsUdp   bool   `json:"is_udp"`   //
}

type SendRTPResponse struct {
	Code int    `json:"code"`
	Msg  string `json:"msg"`
}

type SendRTPPassiveRequest struct {
	VHost  string `json:"vhost"`  //__defaultVhost__
	App    string `json:"app"`    //
	Stream string `json:"stream"` //
	SSRC   string `json:"ssrc"`   //
}

type SendRTPPassiveResponse struct {
	Code int    `json:"code"`
	Msg  string `json:"msg"`
}

type UpdateRtpServerSSRCRequest struct {
	VHost    string `json:"vhost"` //__defaultVhost__
	App      string `json:"app"`   //rtp
	StreamID string `json:"stream_id"`
	SSRC     string `json:"ssrc"`
}

type UpdateRtpServerSSRCResponse struct {
	Code int    `json:"code"`
	Msg  string `json:"msg"`
}

type StopSendRTPRequest struct {
	VHost  string `json:"vhost"`  //__defaultVhost__
	App    string `json:"app"`    //
	Stream string `json:"stream"` //
	SSRC   string `json:"ssrc"`   //如果ssrc为空，是关闭所有推流
}

type StopSendRTPResponse struct {
	Code int    `json:"code"`
	Msg  string `json:"msg"`
}

type GetMediaInfoRequest struct {
	Schema string `json:"schema"` //rtsp
	VHost  string `json:"vhost"`  //__defaultVhost__
	App    string `json:"app"`    //rtp
	Stream string `json:"stream"` //
}

type GetMeidaInfoResponse struct {
	Code             int    `json:"code"`
	Schema           string `json:"schema"`
	VHost            string `json:"vhost"`
	App              string `json:"app"`
	Stream           string `json:"stream"`
	CreateStamp      int64  `json:"createStamp"`
	AliveSecond      uint64 `json:"aliveSecond"`
	BytesSpeed       int    `json:"bytesSpeed"`
	ReaderCount      int    `json:"readerCount"`
	TotalReaderCount int    `json:"totalReaderCount"`
	OriginType       int    `json:"originType"`
	OriginTypeStr    string `json:"originTypeStr"`
	OriginUrl        string `json:"originUrl"`
	IsRecordingMP4   bool   `json:"isRecordingMP4"`
	IsRecordingHLS   bool   `json:"isRecordingHLS"`
}

func (ztp *ZLMTranport) GetMediaInfo(in *GetMediaInfoRequest) (*GetMeidaInfoResponse, error) {
	body, err := struct2map(in)
	if err != nil {
		return nil, err
	}
	var resp GetMeidaInfoResponse
	err = ztp.post(getMediaInfo, body, &resp)
	return &resp, err
}

func (ztp *ZLMTranport) GetRTPInfo(in *GetRTPInfoRequest) (*GetRTPInfoResponse, error) {
	body, err := struct2map(in)
	if err != nil {
		return nil, err
	}
	var resp GetRTPInfoResponse
	err = ztp.post(getRtpInfo, body, &resp)
	return &resp, err
}

func (ztp *ZLMTranport) ListRtpServer(in *ListRTPServerRequest) (*ListRTPServerResponse, error) {
	body, err := struct2map(in)
	if err != nil {
		return nil, err
	}
	var resp ListRTPServerResponse
	err = ztp.post(listRtpServer, body, &resp)
	return &resp, err
}

func (ztp *ZLMTranport) ListRtpSender(in *ListRTPSendRequest) (*ListRTPSendResponse, error) {
	body, err := struct2map(in)
	if err != nil {
		return nil, err
	}
	var resp ListRTPSendResponse
	err = ztp.post(listRtpSender, body, &resp)
	return &resp, err
}

func (ztp *ZLMTranport) UpdateRtpServerSSRC(in *UpdateRtpServerSSRCRequest) (*UpdateRtpServerSSRCResponse, error) {
	body, err := struct2map(in)
	if err != nil {
		return nil, err
	}
	var resp UpdateRtpServerSSRCResponse
	err = ztp.post(updateRtpServerSSRC, body, &resp)
	return &resp, err
}

func (ztp *ZLMTranport) StartSendRTP(in *SendRTPRequest) (*SendRTPResponse, error) {
	body, err := struct2map(in)
	if err != nil {
		return nil, err
	}
	var resp SendRTPResponse
	err = ztp.post(startSendRtp, body, &resp)
	return &resp, err
}

func (ztp *ZLMTranport) StartSendRtpPassive(in *SendRTPPassiveRequest) (*SendRTPPassiveResponse, error) {
	body, err := struct2map(in)
	if err != nil {
		return nil, err
	}
	var resp SendRTPPassiveResponse
	err = ztp.post(startSendPassiveRtp, body, &resp)
	return &resp, err
}

func (ztp *ZLMTranport) StopSendRTP(in *StopSendRTPRequest) (*StopSendRTPResponse, error) {
	body, err := struct2map(in)
	if err != nil {
		return nil, err
	}
	var resp StopSendRTPResponse
	err = ztp.post(stopSendRtp, body, &resp)
	return &resp, err
}

type GetSnapRequest struct {
	URL        string `json:"url"`
	TimeoutSec int    `json:"timeout_sec"` // 截图失败超时时间
	ExpireSec  int    `json:"expire_sec"`  // 截图过期时间
}

// GetSnap 获取截图或生成实时截图并返回
func (ztp *ZLMTranport) GetSnap(in GetSnapRequest) ([]byte, error) {
	body, err := struct2map(in)
	if err != nil {
		return nil, err
	}
	return ztp.post2(getSnapshot, body)
}
