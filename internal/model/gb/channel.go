package gb

import (
	"gbsgf/internal/model/entity"
	"gbsgf/internal/model/form"
	"gbsgf/utility/gbs/sip"
)

// 一般是设备上报的信息
// ParentID，BusinessGroupID说明：
// =业务分组：
// ==ParentID：所属的系统ID
// =虚拟组织：
// ==ParentID：父节点虚拟组织ID，BusinessGroupID：虚拟组织所属的业务分组ID
// =设备目录：
// ==ParentID：摄像机父设备/虚拟组织
// ==业务分组不能直接挂载通道，要挂载虚拟组织，再挂载通道
type GbChannelEditInput struct {
	ID              int64   `json:"id" dc:"主键"`
	RootId          string  `json:"rootId"   v:"required|length:1,50" dc:"通道所属设备/系统平台"`
	DeviceID        string  `json:"deviceId" v:"required|length:1,50" dc:"设备国标编号"`
	Name            string  `json:"name" v:"length:1,255" dc:"名称"`
	Manufacturer    string  `json:"manufacturer" v:"length:1,50" dc:"生产厂商"`
	Model           string  `json:"model" v:"length:1,50" dc:"型号"`
	Owner           string  `json:"owner" v:"length:1,50" dc:"设备归属"`
	CivilCode       string  `json:"civilCode" v:"length:1,50" dc:"行政区域代码"`
	Block           string  `json:"block" v:"length:1,50" dc:"组织机构代码"`
	Address         string  `json:"address" v:"length:1,50" dc:"设备安装地址"`
	Parental        int     `json:"parental" v:"in:0,1" dc:"是否有子设备 1有, 0没有"`
	ParentID        string  `json:"parentId" v:"length:1,100" dc:"父设备/区域/系统ID"`
	SafetyWay       int     `json:"safetyWay" v:"min:0" dc:"安全接入方式"`
	RegisterWay     int     `json:"registerWay" v:"min:0" dc:"注册方式"`
	Secrecy         int     `json:"secrecy" v:"in:0,1" dc:"保密等级：0-不保密，1-保密"`
	Status          string  `json:"status" v:"in:ON,OFF" dc:"设备状态：ON-在线，OFF-离线"`
	Longitude       float64 `json:"longitude" dc:"经度"`
	Latitude        float64 `json:"latitude" dc:"纬度"`
	PtzType         int     `json:"ptzType" v:"min:0" dc:"PTZ控制类型"`
	BusinessGroupID string  `json:"businessGroupId" v:"length:1,255" dc:"业务分组ID"`
	CreateTime      string  `json:"createTime" v:"required|length:1,50" dc:"创建时间"`
	UpdateTime      string  `json:"updateTime" v:"required|length:1,50" dc:"更新时间"`
	ChannelType     int     `json:"channelType" dc:"通道类型，默认0"`
}

// 设备查询输入参数
type ListChannelInput struct {
	form.PageReq
	RootId   string `json:"rootId" dc:"所属设备ID"`
	DeviceID string `json:"deviceId" dc:"通道国标ID"`
	Name     string `json:"name" dc:"通道名称"`
}

// 查询结果记录
type GbChannelModel struct {
	*entity.Channel
}

// 删除设备输入参数
type GBChannelDeleteInput struct {
	Id interface{} `json:"id" v:"required#设备ID不能为空" dc:"设备ID"`
}

// 通道播放输入参数
// TODO：这里有个问题要思考，下级已经有流是UDP传输的，而上级要求使用TCP推流
// 是否采用该流进行转发，不转发的话，上下级都使用TCP重新推流的话，那么流ID就要加上传输协议标识
// 如果直接转发的话，那么所谓的tcp就只影响上级和本级之间的推流方式，而不影响下级。
// 这样的话，仅上级改成TCP推流，下级使用UDP的话，UDP丢包导致花屏改成TCP的解决方案存在链路协议一致性问题。
type GbChannelPlayInput struct {
	DeviceID        string `json:"rootId" description:"国标设备ID"`
	ChannelID       string `json:"deviceId" description:"通道ID"`
	StreamMainOrSub int    `json:"streamMainOrSub" description:"流类型 0-主码流 1-子码流"`
	OperationType   string `json:"operationType" description:"操作类型:Play / Playback / Download"`
	StartTimestamp  int64  `json:"startTimestamp" description:"播放开始时间戳"`
	EndTimestamp    int64  `json:"endTimestamp" description:"播放结束时间戳"`
}

type GbChannelPlayModel struct {
	Url         string                         `json:"url" dc:"播放地址"`
	StreamId    string                         `json:"streamId" dc:"流标识，用于对视频控制"` //内部使用
	SSRC        string                         `json:"-"`                         //内部使用
	MediaServer *GbMediaServerLoadBalanceModel `json:"-"`                         //内部使用
	SdpIP       string                         `json:"-"`                         //这个由流媒体和设备两方面决定，所以拿出
	SipRes      *sip.DownRequestResult         `json:"-"`                         //内部使用
}

// 移动位置订阅
type GbSubsMobilePositionInput struct {
	ID        int64  `json:"id" dc:"主键"`
	DeviceID  string `json:"rootId" description:"设备国标ID"`
	ChannelID string `json:"deviceId" description:"通道国标ID"`
	SubsFlag  bool   `json:"subsFlag" description:"订阅标识 true 订阅 false 解除订阅"`
}

type GbSubsMobilePositionOutput struct {
	Result bool `json:"result" description:"订阅结果"`
}

type GbChannelPTZInput struct {
	DeviceID  string `json:"rootId" description:"国标设备ID"`
	ChannelID string `json:"deviceId" description:"通道ID"`
	CmdCode   int    `json:"cmdCode" description:"PTZ指令码"`
	Param1    int    `json:"param1" description:"指令格式中的字节5, 范围0-255"`
	Param2    int    `json:"param2" description:"指令格式中的字节6, 范围0-255"`
	Param3    int    `json:"param3" description:"指令格式中的字节7高4位, 范围0-15"`
}

// 目录订阅删除逻辑用
type GbDeleteChannelInput struct {
	DeviceID  string
	ChannelID string
}

// ====回放控制相关 start
type GbPlaybackControlInput struct {
	DeviceID  string  `json:"rootId" description:"国标设备ID"`
	ChannelID string  `json:"deviceId" description:"通道ID"`
	StreamID  string  `json:"streamId" description:"流ID（播放接口返回）"`
	SeekTime  int64   `json:"seekTime" description:"仅Seek接口用，跳放偏移量，单位s"`
	Speed     float32 `json:"speed" description:"仅倍速接口用，倍速0.25 0.5 1、2、4、8"`
}

//====回放控制相关 end
