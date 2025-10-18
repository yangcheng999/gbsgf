// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

// MediaServer is the golang structure for table media_server.
type MediaServer struct {
	Id                int64  `json:"id"                orm:"id"                  description:""` //
	ServerId          string `json:"serverId"          orm:"server_id"           description:""` //
	Ip                string `json:"ip"                orm:"ip"                  description:""` //
	HookIp            string `json:"hookIp"            orm:"hook_ip"             description:""` //
	SdpIp             string `json:"sdpIp"             orm:"sdp_ip"              description:""` //
	StreamIp          string `json:"streamIp"          orm:"stream_ip"           description:""` //
	Ports             string `json:"ports"             orm:"ports"               description:""` //
	AutoConfig        int    `json:"autoConfig"        orm:"auto_config"         description:""` //
	Secret            string `json:"secret"            orm:"secret"              description:""` //
	Type              string `json:"type"              orm:"type"                description:""` //
	RtpEnable         int    `json:"rtpEnable"         orm:"rtp_enable"          description:""` //
	RtpportRange      string `json:"rtpportRange"      orm:"rtpport_range"       description:""` //
	SendRtpportRange  string `json:"sendRtpportRange"  orm:"send_rtpport_range"  description:""` //
	RecordAssistPort  int    `json:"recordAssistPort"  orm:"record_assist_port"  description:""` //
	CreateTime        string `json:"createTime"        orm:"create_time"         description:""` //
	UpdateTime        string `json:"updateTime"        orm:"update_time"         description:""` //
	HookAliveInterval int    `json:"hookAliveInterval" orm:"hook_alive_interval" description:""` //
	RecordPath        string `json:"recordPath"        orm:"record_path"         description:""` //
	RecordDay         int    `json:"recordDay"         orm:"record_day"          description:""` //
	TranscodeSuffix   string `json:"transcodeSuffix"   orm:"transcode_suffix"    description:""` //
	MediaServercol    string `json:"mediaServercol"    orm:"media_servercol"     description:""` //
}
