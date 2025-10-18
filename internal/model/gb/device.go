package gb

import (
	"gbsgf/internal/model/entity"
	"gbsgf/internal/model/form"
)

// 这里为什么不用Entity,因为Entity是数据库表的映射，而这里是国标设备的接口输入模型，有校验等额外的功能。
type GbDeviceEditInput struct {
	ID                               int    `json:"id" dc:"主键"`
	DeviceID                         string `json:"deviceId" v:"required|length:1,50" dc:"设备国标编号"`
	Name                             string `json:"name" v:"length:1,255" dc:"名称"`
	Manufacturer                     string `json:"manufacturer" v:"length:1,255" dc:"生产厂商"`
	Model                            string `json:"model" v:"length:1,255" dc:"型号"`
	Firmware                         string `json:"firmware" v:"length:1,255" dc:"固件版本"`
	Transport                        string `json:"transport" v:"in:UDP,TCP" dc:"传输协议（UDP/TCP）"`
	StreamMode                       string `json:"streamMode" v:"in:UDP,TCP-ACTIVE,TCP-PASSIVE" dc:"数据流传输模式"`
	IP                               string `json:"ip" v:"length:1,50" dc:"IP"`
	Port                             int    `json:"port" v:"between:1,65535" dc:"端口"`
	HostAddress                      string `json:"hostAddress" v:"length:1,50" dc:"wan地址"`
	HeartBeatInterval                int    `json:"heartBeatInterval,omitempty" v:"min:0" dc:"心跳间隔"`
	HeartBeatCount                   int    `json:"heartBeatCount,omitempty" v:"min:0" dc:"心跳超时次数"`
	PositionCapability               int    `json:"positionCapability" v:"in:0,1,2" dc:"定位功能支持情况。取值:0-不支持;1-支持GPS定位;2-支持北斗定位"`
	Expires                          int    `json:"expires" v:"min:0" dc:"注册有效期"`
	MediaServerId                    string `json:"mediaServerId" v:"length:1,50" dc:"设备使用的媒体id, 默认为null"`
	Charset                          string `json:"charset" v:"in:UTF-8,GB2312" dc:"符集, 支持 UTF-8 与 GB2312"`
	SubscribeCycleForCatalog         int    `json:"subscribeCycleForCatalog" v:"min:0" dc:"目录订阅周期(秒)，0为不订阅"`
	SubscribeCycleForMobilePosition  int    `json:"subscribeCycleForMobilePosition" v:"min:0" dc:"移动位置订阅周期(秒)，通道订阅通也使用此配置"`
	MobilePositionSubmissionInterval int    `json:"mobilePositionSubmissionInterval" v:"min:1" dc:"移动设备位置信息上报时间间隔,单位:秒,默认值5"`
	SubscribeCycleForAlarm           int    `json:"subscribeCycleForAlarm" v:"min:0" dc:"报警心跳时间订阅周期(秒)，0为不订阅"`
	SsrcCheck                        int    `json:"ssrcCheck"  v:"in:0,1" dc:"是否开启ssrc校验，默认关闭，开启可以防止串流"`
	GeoCoordSys                      string `json:"geoCoordSys" v:"in:WGS84,GCJ02" dc:"地理坐标系， 目前支持 WGS84,GCJ02"`
	Password                         string `json:"password" v:"length:1,255" dc:"密码"`
	SdpIp                            string `json:"sdpIp" v:"length:1,50" dc:"收流IP"`
	LocalIp                          string `json:"localIp" v:"length:1,50" dc:"SIP交互IP（设备访问平台的IP）"`
	AsMessageChannel                 int    `json:"asMessageChannel" dc:"是否作为消息通道"`
	BroadcastPushAfterAck            int    `json:"broadcastPushAfterAck" dc:"控制语音对讲流程，释放收到ACK后发流"`
	ServerId                         string `json:"serverId" v:"length:1,255" dc:"所属服务Id"`
	ChShowType                       string `json:"chShowType" v:"in:1,2" dc:"目录通道显示方式：取值:1-行政区划 2-业务分组"`
}

// 注册的时候带的设备信息
type GbDeviceRegisterInput struct {
	DeviceID string
	Ip       string
	Port     int
}

// 设备信息查询的时候带的信息
type GbDeviceDeviceInfoInput struct {
	DeviceID string
	//DeviceName
	DeviceName string
	// Manufacturer 制造厂商
	Manufacturer string
	// Firmware 固件版本
	Firmware string
	// Model 型号
	Model string
}

// 设备查询输入参数
type ListDeviceInput struct {
	form.PageReq
	DeviceID string `json:"device_id" dc:"设备国标ID"`
	Name     string `json:"name" dc:"设备名称"`
}

// 查询结果记录
type GbDeviceModel struct {
	*entity.Device
}

// 删除设备输入参数
type GbDeviceDeleteInput struct {
	Id interface{} `json:"id" v:"required#设备ID不能为空" dc:"设备ID"`
}

type GbDeviceQueryChannelInput struct {
	DeviceID string `json:"device_id" v:"required#设备国标ID不能为空" dc:"设备国标ID"`
}

// 设备配置信息更新
type GbDeviceConfigDownloadBasicParam struct {
	HeartBeatInterval  int
	HeartBeatCount     int
	PositionCapability int
}

// TODO：设备可能也有移动位置订阅

// 目录订阅，目前仅做整个下级平台的订阅
type GbSubsCatalogInput struct {
	ID            int64  `json:"id" dc:"主键"`
	DeviceID      string `json:"rootId" description:"国标设备ID"`
	SubsObjectID  string `json:"deviceId" description:"订阅对象ID"`
	SubsCycleSecs int    `json:"subsCycleSecs" v:"min:0" description:"订阅周期（秒）"`
}

type GbSubsCatalogOutput struct {
	Result bool `json:"result" description:"订阅结果"`
}

type UpdateDeviceAreaInput struct {
	IDList []int64 `json:"idList" dc:"设备ID"`
	AreaID int64   `json:"areaId" v:"required#区域ID不能为空" dc:"区域ID"`
}
