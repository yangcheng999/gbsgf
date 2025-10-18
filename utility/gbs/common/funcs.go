// @Copyright  Copyright (c) 2025 YC
// @Author  YC <411249048@qq.com>
// @License MIT
package common

import (
	"fmt"
	"gbsgf/utility/gbs/sdp"
	"net"
	"strconv"
	"strings"
	"time"

	"github.com/gogf/gf/v2/errors/gerror"
)

// =====SDP操作相关=====
type SdpMedia struct {
	Type        string //video or audio
	RecvSdpPort int
	Formats     []string
	Protocal    string
	Setup       string //TCP主动/被动，UDP没有
	Connection  string //TCP方式新建或者复用连接，UDP没有
}

type SdpModel struct {
	PlayName  string
	RecvSdpIp string
	MVideo    *SdpMedia // 国标要求是PS复合流，所以没有音频SDP
	SSRC      string
	MainOrSub int       // 0: 主 1:子 (仅视频有用，所以拿出来)
	StartTime time.Time //回放下载用
	EndTime   time.Time //回放下载用
}

func (sdp *SdpModel) IsUdp() bool {
	if sdp.MVideo.Protocal == SDPProtocalUDP {
		return true
	} else {
		return false
	}
}

func (sdp *SdpModel) IsPassive() bool { //返回上级是被动还是主动
	if sdp.MVideo.Setup == "" || //Setup为空白的时候，是上级UDP被动模式
		sdp.MVideo.Setup == SDPMediaSetupPassive { //上级tcp被动
		return true
	} else {
		return false
	}
}

// 获得本级推流模式 isPassive: 本级是主动连发起连接，还是被动
func (sdp *SdpModel) GetLocalPushMode() (localPushMode int, isPassive bool) {
	if sdp.IsUdp() {
		// UDP模式
		if sdp.IsPassive() { // 上级被动
			localPushMode = LocalPushUdpActive // 本级主动
			isPassive = false
		} else { // 上级主动
			localPushMode = LocalPushUdpPassive // 本级被动（这个Case无效）
			isPassive = true
		}
	} else {
		// TCP模式
		if sdp.IsPassive() { //上级被动
			localPushMode = LocalPushTcpActive // 本级主动
			isPassive = false
		} else { //上级主动
			localPushMode = LocalPushTcpPassive // 本级被动
			isPassive = true
		}
	}
	return
}

type CreateRespSdpUserInfo struct {
	UserName     string
	Address      string
	ConnectionIP string
	SSRC         string //向上级推流的标识，外部决定
}

type CreateInviteSdpUserInfo struct {
	UserName        string // 可以是信令服务国标ID
	InviteOperation string // 播放/回放/下载
	Protocal        string // 标识udp或者udp：RTP/AVP
	SdpPort         int    // 收流端口
	SdpIp           string // 收流IP
	IsPassive       bool   // TCP方式推流时有效
	StreamMainOrSub int    // 0:主码流 1:子码流
	SendSSRC        string
	//设置回放标识和时间等参数
	URI       string    //附 录 F 简洁方式为：产生该历史媒体的媒体源(如某个摄像头)的设备ID
	StartTime time.Time //回放下载用
	EndTime   time.Time //回放下载用
}

func ParseSDP(sdp *sdp.Message) (model *SdpModel, err error) {
	sdpModel := &SdpModel{}
	switch strings.ToLower(sdp.Name) {
	case strings.ToLower(SDPPlay):
		sdpModel.PlayName = SDPPlay
	case strings.ToLower(SDPPlayback):
		sdpModel.PlayName = SDPPlayback
	case strings.ToLower(SDPDownload):
		sdpModel.PlayName = SDPDownload
	default:
		err = gerror.New("playname illegal")
		return
	}

	sdpModel.RecvSdpIp = string(sdp.Origin.Address)
	ip := net.ParseIP(sdpModel.RecvSdpIp)
	if ip == nil {
		err = gerror.New("recvSdpIp illegal")
		return
	}

	if sdpModel.PlayName == SDPPlayback ||
		sdpModel.PlayName == SDPDownload {
		if sdp.Timing == nil || len(sdp.Timing) == 0 {
			err = gerror.New("no timing info")
			return
		}
		sdpModel.StartTime = sdp.Timing[0].Start
		sdpModel.EndTime = sdp.Timing[0].End
	}

	if len(sdp.Medias) == 0 {
		err = gerror.New("no media info")
		return
	}

	sdpModel.MainOrSub = 0
	for _, media := range sdp.Medias {
		if media.Description.Protocol != SDPProtocalUDP &&
			media.Description.Protocol != SDPProtocalTCP {
			err = gerror.New("Unsupported protocol: " + media.Description.Protocol)
			return
		}
		if media.Description.Type == SDPVideo {
			sdpModel.MVideo = &SdpMedia{
				Type:        SDPVideo,
				RecvSdpPort: media.Description.Port,
				Protocal:    media.Description.Protocol,
				Formats:     media.Description.Formats, //这个先不协商
				Setup:       media.Attribute(SDPMediaSetup),
				Connection:  media.Attribute(SDPMediaConnection),
			}
			if sdpModel.MVideo.Setup != "" && //UDP方式可以有，也可以没有，没有默认UDP主动
				sdpModel.MVideo.Setup != SDPMediaSetupPassive &&
				sdpModel.MVideo.Setup != SDPMediaSetupActive {
				err = gerror.New("Unsupported Setup: " + sdpModel.MVideo.Setup)
				return
			}
			mainOrSub := media.Attribute(SDPMediaStream)
			if mainOrSub != "" {
				sdpModel.MainOrSub, _ = strconv.Atoi(mainOrSub)
			}
		} else if media.Description.Type == SDPAudio {
			//do nothing
		} else {
			err = gerror.New("Unsupported media type: " + media.Title + ". supported: video")
			return
		}
	}

	if sdpModel.MVideo == nil {
		err = gerror.New("no video media")
		return
	}

	sdpModel.SSRC = sdp.SSRC

	return sdpModel, nil
}

// Invite回复200OK, 带的SDP信息
func CreateRespSDP(sdpModel *SdpModel, userInfo *CreateRespSdpUserInfo) *sdp.Message {
	var (
		medias sdp.Medias
	)
	medias = make(sdp.Medias, 0)

	sendSdpPort := 0 //TODO：暂时先不指定端口，先用随机端口，待考量方案
	if sdpModel.MVideo != nil {
		mVideo := sdp.Media{
			Description: sdp.MediaDescription{
				Type:     SDPVideo,
				Port:     sendSdpPort,
				Formats:  []string{SDPSupportedVideoFormat96},
				Protocol: sdpModel.MVideo.Protocal,
			},
		}
		mVideo.AddAttribute(SDPMediaSendonly)
		//外部设置好了或者Invite指令带的信息
		//TCP被动是SDPMediaSetupPassive
		//TCP主动是SDPMediaSetupActive
		if sdpModel.MVideo.Setup != "" {
			//setup 标识该SDP发送者是主动还是被动发起连接
			//所以发起方是被动，我方就是主动
			setup := SDPMediaSetupPassive
			if sdpModel.MVideo.Setup == SDPMediaSetupPassive {
				setup = SDPMediaSetupActive
			}
			mVideo.AddAttribute(SDPMediaSetup, setup)
			mVideo.AddAttribute(SDPMediaConnection, SDPMediaConnectionNew) //固定new
		}
		mVideo.AddAttribute(SDPRtpmap, SDPSupportedVideoFormat96, SDPSupportedVideoFormat96PS) //附 录 C
		medias = append(medias, mVideo)
	}

	// defining message
	msg := &sdp.Message{
		Origin: sdp.Origin{
			Username:    userInfo.UserName, // 信令服务器id
			NetworkType: "IN",
			AddressType: "IP4",
			Address:     userInfo.Address,
		},
		Name: sdpModel.PlayName,
		Connection: sdp.ConnectionData{
			NetworkType: "IN",
			AddressType: "IP4",
			IP:          net.ParseIP(userInfo.ConnectionIP),
		},
		Timing: []sdp.Timing{ //TODO：回放时，是否能简单带回
			{},
		},
		Medias: medias,
		SSRC:   userInfo.SSRC,
	}

	return msg
}

func CreateInviteSDP(userInfo *CreateInviteSdpUserInfo) *sdp.Message {
	var (
		timing []sdp.Timing
	)
	timing = make([]sdp.Timing, 0)

	video := sdp.Media{
		Description: sdp.MediaDescription{
			Type:     SDPVideo,
			Port:     userInfo.SdpPort,
			Formats:  []string{SDPSupportedVideoFormat96},
			Protocol: userInfo.Protocal,
		},
	}
	video.AddAttribute(SDPMediaRecvonly)

	if userInfo.Protocal == SDPProtocalTCP {
		if userInfo.IsPassive {
			video.AddAttribute(SDPMediaSetup, SDPMediaSetupPassive)
			video.AddAttribute(SDPMediaConnection, SDPMediaConnectionNew)
		} else {
			video.AddAttribute(SDPMediaSetup, SDPMediaSetupActive)
			video.AddAttribute(SDPMediaConnection, SDPMediaConnectionNew)
		}
	}

	video.AddAttribute(SDPRtpmap, SDPSupportedVideoFormat96, SDPSupportedVideoFormat96PS) //附 录 C

	//stream:0 （主码流）
	//stream:1 （子码流）
	if userInfo.InviteOperation == SDPPlay {
		//实时有效
		if userInfo.StreamMainOrSub == 0 {
			video.AddAttribute(SDPMediaStream, "0")
		} else {
			video.AddAttribute(SDPMediaStream, "1")
		}
	}

	sendSSRC := userInfo.SendSSRC
	// defining message
	msg := &sdp.Message{
		Origin: sdp.Origin{
			Username:    userInfo.UserName, // 信令服务器id
			NetworkType: "IN",
			AddressType: "IP4",
			Address:     userInfo.SdpIp,
		},
		Name: userInfo.InviteOperation,
		Connection: sdp.ConnectionData{
			NetworkType: "IN",
			AddressType: "IP4",
			IP:          net.ParseIP(userInfo.SdpIp),
		},
		Medias: []sdp.Media{video},
		SSRC:   sendSSRC,
	}

	if userInfo.InviteOperation == SDPPlayback ||
		userInfo.InviteOperation == SDPDownload {
		//回放属性
		timing = append(timing, sdp.Timing{
			Start: userInfo.StartTime,
			End:   userInfo.EndTime,
		})
		msg.Timing = timing
		msg.URI = userInfo.URI
	}

	return msg
}

// =====SDP操作相关=====
type StreamInfo struct {
	Type            int
	DeviceId        string
	ChannelId       string
	StreamMainOrSub int //实时
	StartTimestamp  int64
	EndTimestamp    int64
}

func ConvSDPNameToStreamType(playName string) int {
	switch playName {
	case SDPPlay:
		return StreamPlayType
	case SDPPlayback:
		return StreamPlaybackType
	case SDPDownload:
		return StreamDownloadType
	}
	return 0
}

func GenRealStreamID(si *StreamInfo) (streamId string) {
	return fmt.Sprintf("%d_%s_%s_%d", si.Type, si.DeviceId, si.ChannelId, si.StreamMainOrSub)
}

func GenPlaybackStreamID(si *StreamInfo, seq uint64) (streamId string) {
	return fmt.Sprintf("%d_%s_%s_%d_%d_%d", si.Type, si.DeviceId, si.ChannelId, si.StartTimestamp, si.EndTimestamp, seq)
}

func ParseDevChannelByStreamId(streamId string) (si *StreamInfo, err error) {
	parts := strings.Split(streamId, "_")
	if len(parts) != 4 && len(parts) != 6 {
		err = gerror.New("流格式不正确：" + streamId)
		return
	}
	si = &StreamInfo{}
	si.Type, err = strconv.Atoi(parts[0])
	if err != nil {
		return
	}
	si.DeviceId = parts[1]
	si.ChannelId = parts[2]
	switch si.Type {
	case StreamPlayType:
		si.StreamMainOrSub, err = strconv.Atoi(parts[3])
		if err != nil {
			return
		}
	case StreamPlaybackType, StreamDownloadType:
		si.StartTimestamp, err = strconv.ParseInt(parts[3], 10, 64)
		if err != nil {
			return
		}
		si.EndTimestamp, err = strconv.ParseInt(parts[4], 10, 64)
		if err != nil {
			return
		}
		//忽略Seq
	}
	return
}
