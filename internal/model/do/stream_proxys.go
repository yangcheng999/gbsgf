// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
)

// StreamProxys is the golang structure of table stream_proxys for DAO operations like Where/Data.
type StreamProxys struct {
	g.Meta        `orm:"table:stream_proxys, do:true"`
	Id            interface{} //
	GbId          interface{} //
	App           interface{} //
	Stream        interface{} //
	MediaServerId interface{} //
	Url           interface{} //
	TimeoutSec    interface{} //
	RtpType       interface{} //
	EnabledAudio  interface{} //
	AutoClose     interface{} //
	CreateTime    interface{} //
	UpdateTime    interface{} //
	StreamKey     interface{} //
	Enabled       interface{} //
}
