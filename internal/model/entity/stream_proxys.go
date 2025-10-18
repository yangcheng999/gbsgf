// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

// StreamProxys is the golang structure for table stream_proxys.
type StreamProxys struct {
	Id            int64  `json:"id"            orm:"id"              description:""` //
	GbId          string `json:"gbId"          orm:"gb_id"           description:""` //
	App           string `json:"app"           orm:"app"             description:""` //
	Stream        string `json:"stream"        orm:"stream"          description:""` //
	MediaServerId string `json:"mediaServerId" orm:"media_server_id" description:""` //
	Url           string `json:"url"           orm:"url"             description:""` //
	TimeoutSec    int    `json:"timeoutSec"    orm:"timeout_sec"     description:""` //
	RtpType       string `json:"rtpType"       orm:"rtp_type"        description:""` //
	EnabledAudio  int    `json:"enabledAudio"  orm:"enabled_audio"   description:""` //
	AutoClose     int    `json:"autoClose"     orm:"auto_close"      description:""` //
	CreateTime    string `json:"createTime"    orm:"create_time"     description:""` //
	UpdateTime    string `json:"updateTime"    orm:"update_time"     description:""` //
	StreamKey     string `json:"streamKey"     orm:"stream_key"      description:""` //
	Enabled       int    `json:"enabled"       orm:"enabled"         description:""` //
}
