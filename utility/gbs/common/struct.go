// @Copyright  Copyright (c) 2025 YC
// @Author  YC <411249048@qq.com>
// @License MIT
package common

import (
	"encoding/xml"
	"gbsgf/utility/gbs/sip"
)

// =======================Response start==================================
// MessageDeviceInfoResponse 设备信息查询应答结构
type MessageDeviceInfoResponse struct {
	CmdType      string `xml:"CmdType"`
	SN           int64  `xml:"SN"`
	DeviceID     string `xml:"DeviceID"`     // 目标设备的编码(必选)
	DeviceName   string `xml:"DeviceName"`   // 目标设备的名称(可选
	Manufacturer string `xml:"Manufacturer"` // 设备生产商(可选)
	Model        string `xml:"Model"`        // 设备型号(可选)
	Firmware     string `xml:"Firmware"`     // 设备固件版本(可选)
	Result       string `xml:"Result"`       // 査询结果(必选)
}

// MessageDeviceListResponse 设备明细列表返回结构
type MessageDeviceListResponse struct {
	XMLName  xml.Name     `xml:"Response"`
	CmdType  string       `xml:"CmdType"`
	SN       int64        `xml:"SN"`
	DeviceID string       `xml:"DeviceID"`
	SumNum   int          `xml:"SumNum"`
	Item     []*GBChannel `xml:"DeviceList>Item"`
}

// 用于国标通道信息解析
type GBChannel struct {
	//所属系统平台/设备编号
	RootID string `xml:"-"`
	// DeviceID 通道编码
	DeviceID string `xml:"DeviceID"` //Item节点内部
	// Name 通道名称（设备端设置名称）
	Name            string  `xml:"Name"`
	Manufacturer    string  `xml:"Manufacturer"`
	Model           string  `xml:"Model"`
	Owner           string  `xml:"Owner"`
	CivilCode       string  `xml:"CivilCode"`       //行政编码
	Address         string  `xml:"Address"`         //安装地址
	Parental        int     `xml:"Parental"`        //当为设备时,是否有子设备(必选)1有, 0没有
	ParentID        string  `xml:"ParentID"`        //父节点ID（可标识虚拟组织父节点，相机父设备）
	SafetyWay       int     `xml:"SafetyWay"`       //信令安全模式
	RegisterWay     int     `xml:"RegisterWay"`     //注册方式
	Secrecy         int     `xml:"Secrecy"`         //保密属性(必选)缺省为0;0-不涉密,1-涉密
	Status          string  `xml:"Status"`          //在线状态ON/OFF
	Longitude       float64 `xml:"Longitude"`       //经度
	Latitude        float64 `xml:"Latitude"`        //纬度
	PTZType         int     `xml:"PTZType"`         //云台类型PTZType
	BusinessGroupID string  `xml:"BusinessGroupID"` //虚拟组织所属的业务分组ID
}

//=======================Response end==================================

// =======================Notify start==================================
// MobilePositionNotifyBody 移动位置通知xml结构
type MobilePositionNotifyBody struct {
	XMLName   xml.Name `xml:"Notify"`
	CmdType   string   `xml:"CmdType"`   // 命令类型，固定为"MobilePosition"
	SN        int64    `xml:"SN"`        // 命令序列号，最小值为1
	DeviceID  string   `xml:"DeviceID"`  // 订阅设备编号
	Time      string   `xml:"Time"`      // 产生通知时间，格式为dateTime
	Longitude float64  `xml:"Longitude"` // 经度
	Latitude  float64  `xml:"Latitude"`  // 纬度
	Speed     *float64 `xml:"Speed"`     // 速度，单位km/h（可选字段，使用指针表示可空）
	Direction *float64 `xml:"Direction"` // 方向，0°~360°（可选字段，使用指针表示可空）
	Altitude  *float64 `xml:"Altitude"`  // 海拔高度，单位m（可选字段，使用指针表示可空）
}

// CatalogNotifyBody 目录通知xml结构
type CatalogNotifyBody struct {
	XMLName  xml.Name       `xml:"Notify"`
	CmdType  string         `xml:"CmdType"`  // 命令类型，固定为"Catalog"
	SN       int64          `xml:"SN"`       // 命令序列号，最小值为1
	DeviceID string         `xml:"DeviceID"` // 订阅设备编号
	SumNum   int            `xml:"SumNum"`
	Item     []*CatalogItem `xml:"DeviceList>Item"`
}

// 用于通知目录信息解析
type CatalogItem struct {
	DeviceID     string `xml:"DeviceID"` //Item节点内部
	Event        string `xml:"Event"`
	Name         string `xml:"Name"`
	Manufacturer string `xml:"Manufacturer"`
	Model        string `xml:"Model"`
	Owner        string `xml:"Owner"`
	CivilCode    string `xml:"CivilCode"`   //行政编码
	Address      string `xml:"Address"`     //安装地址
	Parental     int    `xml:"Parental"`    //当为设备时,是否有子设备(必选)1有, 0没有
	RegisterWay  int    `xml:"RegisterWay"` //注册方式
	Secrecy      int    `xml:"Secrecy"`     //保密属性(必选)缺省为0;0-不涉密,1-涉密
	Status       string `xml:"Status"`      //在线状态ON/OFF
}

//=======================Notify end==================================

//===================订阅请求 start=====================================

// 上级订阅者信息
type UPSubscriberInfo struct {
	SubsType    SubscriberType
	PlatGbId    string
	PlatId      uint64
	CallID      string
	DownCallID  string
	DeviceID    string //上级订阅的设备，预存
	SN          int64
	Expires     int //过期时间
	NotifyProxy DownNotifyProxy
	BusinessId  string //业务标识，例如关闭的时候，可以在外部找到映射清理外部资源
}

type MobilePositionSubcribeInfo struct {
	DeviceID  string // 设备
	ChannelID string // 通道ID（如果订阅是通道，则有效）
	SN        int64
	Interval  int
}

type MobilePositionSpecificInfo struct {
	Interval int //移动订阅特有信息
}

//===================订阅请求 end=======================================

//=======================Control start==================================

type SnapShot struct {
	SnapNum   int    `xml:"SnapNum"`   // 连拍张数(必选)，最多10张，当手动抓拍时，取值为1
	Interval  int    `xml:"Interval"`  // 单张抓拍间隔时间，单位：秒(必选)，取值范围:最短1秒
	UploadURL string `xml:"UploadURL"` // 抓拍图像上传路径(必选)
	SessionID string `xml:"SessionID"` // 会话ID，由平台生成，用于关联抓拍的图像与平台请求(必选)
}

// 设备配置 A.2.3.2.1
type DeviceConfigRequest struct {
	XMLName        xml.Name  `xml:"Control"`
	CmdType        string    `xml:"CmdType"`  // 命令类型：设备配置查询(必选)
	SN             int32     `xml:"SN"`       // 命令序列号(必选)
	DeviceID       string    `xml:"DeviceID"` // 目标设备编码(必选)
	SnapShotConfig *SnapShot `xml:"SnapShotConfig"`
}

func NewDeviceConfig(deviceID string) *DeviceConfigRequest {
	return &DeviceConfigRequest{
		CmdType:  sip.CmdTypeDeviceConfig,
		SN:       1,
		DeviceID: deviceID,
	}
}

func (d *DeviceConfigRequest) SetSN(sn int32) *DeviceConfigRequest {
	d.SN = sn
	return d
}

func (d *DeviceConfigRequest) SetSnapShotConfig(snapShot *SnapShot) *DeviceConfigRequest {
	d.SnapShotConfig = snapShot
	return d
}

func (d *DeviceConfigRequest) Marshal() []byte {
	b, _ := xml.Marshal(d)
	return b
}

//=======================Control end==================================
