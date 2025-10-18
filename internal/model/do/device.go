// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
)

// Device is the golang structure of table device for DAO operations like Where/Data.
type Device struct {
	g.Meta                           `orm:"table:device, do:true"`
	Id                               interface{} //
	DeviceId                         interface{} //
	Name                             interface{} //
	Manufacturer                     interface{} //
	Model                            interface{} //
	Firmware                         interface{} //
	Transport                        interface{} //
	StreamMode                       interface{} //
	OnLine                           interface{} //
	RegisterTime                     interface{} //
	KeepaliveTime                    interface{} //
	Ip                               interface{} //
	Port                             interface{} //
	CreateTime                       interface{} //
	UpdateTime                       interface{} //
	Expires                          interface{} //
	SubscribeCycleForCatalog         interface{} //
	SubscribeCycleForMobilePosition  interface{} //
	MobilePositionSubmissionInterval interface{} //
	SubscribeCycleForAlarm           interface{} //
	HostAddress                      interface{} //
	Charset                          interface{} //
	SsrcCheck                        interface{} //
	GeoCoordSys                      interface{} //
	MediaServerId                    interface{} //
	CustomName                       interface{} //
	SdpIp                            interface{} //
	LocalIp                          interface{} //
	Password                         interface{} //
	AsMessageChannel                 interface{} //
	HeartBeatInterval                interface{} //
	HeartBeatCount                   interface{} //
	PositionCapability               interface{} //
	BroadcastPushAfterAck            interface{} //
	ServerId                         interface{} //
	ChShowType                       interface{} //
	AreaId                           interface{} //
}
