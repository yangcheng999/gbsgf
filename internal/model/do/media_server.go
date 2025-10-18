// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
)

// MediaServer is the golang structure of table media_server for DAO operations like Where/Data.
type MediaServer struct {
	g.Meta            `orm:"table:media_server, do:true"`
	Id                interface{} //
	ServerId          interface{} //
	Ip                interface{} //
	HookIp            interface{} //
	SdpIp             interface{} //
	StreamIp          interface{} //
	Ports             interface{} //
	AutoConfig        interface{} //
	Secret            interface{} //
	Type              interface{} //
	RtpEnable         interface{} //
	RtpportRange      interface{} //
	SendRtpportRange  interface{} //
	RecordAssistPort  interface{} //
	CreateTime        interface{} //
	UpdateTime        interface{} //
	HookAliveInterval interface{} //
	RecordPath        interface{} //
	RecordDay         interface{} //
	TranscodeSuffix   interface{} //
	MediaServercol    interface{} //
}
