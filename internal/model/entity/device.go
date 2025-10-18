// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

// Device is the golang structure for table device.
type Device struct {
	Id                               uint64 `json:"id"                               orm:"id"                                  description:""` //
	DeviceId                         string `json:"deviceId"                         orm:"device_id"                           description:""` //
	Name                             string `json:"name"                             orm:"name"                                description:""` //
	Manufacturer                     string `json:"manufacturer"                     orm:"manufacturer"                        description:""` //
	Model                            string `json:"model"                            orm:"model"                               description:""` //
	Firmware                         string `json:"firmware"                         orm:"firmware"                            description:""` //
	Transport                        string `json:"transport"                        orm:"transport"                           description:""` //
	StreamMode                       string `json:"streamMode"                       orm:"stream_mode"                         description:""` //
	OnLine                           int    `json:"onLine"                           orm:"on_line"                             description:""` //
	RegisterTime                     string `json:"registerTime"                     orm:"register_time"                       description:""` //
	KeepaliveTime                    string `json:"keepaliveTime"                    orm:"keepalive_time"                      description:""` //
	Ip                               string `json:"ip"                               orm:"ip"                                  description:""` //
	Port                             int    `json:"port"                             orm:"port"                                description:""` //
	CreateTime                       string `json:"createTime"                       orm:"create_time"                         description:""` //
	UpdateTime                       string `json:"updateTime"                       orm:"update_time"                         description:""` //
	Expires                          int    `json:"expires"                          orm:"expires"                             description:""` //
	SubscribeCycleForCatalog         int    `json:"subscribeCycleForCatalog"         orm:"subscribe_cycle_for_catalog"         description:""` //
	SubscribeCycleForMobilePosition  int    `json:"subscribeCycleForMobilePosition"  orm:"subscribe_cycle_for_mobile_position" description:""` //
	MobilePositionSubmissionInterval int    `json:"mobilePositionSubmissionInterval" orm:"mobile_position_submission_interval" description:""` //
	SubscribeCycleForAlarm           int    `json:"subscribeCycleForAlarm"           orm:"subscribe_cycle_for_alarm"           description:""` //
	HostAddress                      string `json:"hostAddress"                      orm:"host_address"                        description:""` //
	Charset                          string `json:"charset"                          orm:"charset"                             description:""` //
	SsrcCheck                        int    `json:"ssrcCheck"                        orm:"ssrc_check"                          description:""` //
	GeoCoordSys                      string `json:"geoCoordSys"                      orm:"geo_coord_sys"                       description:""` //
	MediaServerId                    string `json:"mediaServerId"                    orm:"media_server_id"                     description:""` //
	CustomName                       string `json:"customName"                       orm:"custom_name"                         description:""` //
	SdpIp                            string `json:"sdpIp"                            orm:"sdp_ip"                              description:""` //
	LocalIp                          string `json:"localIp"                          orm:"local_ip"                            description:""` //
	Password                         string `json:"password"                         orm:"password"                            description:""` //
	AsMessageChannel                 int    `json:"asMessageChannel"                 orm:"as_message_channel"                  description:""` //
	HeartBeatInterval                int    `json:"heartBeatInterval"                orm:"heart_beat_interval"                 description:""` //
	HeartBeatCount                   int    `json:"heartBeatCount"                   orm:"heart_beat_count"                    description:""` //
	PositionCapability               int    `json:"positionCapability"               orm:"position_capability"                 description:""` //
	BroadcastPushAfterAck            int    `json:"broadcastPushAfterAck"            orm:"broadcast_push_after_ack"            description:""` //
	ServerId                         string `json:"serverId"                         orm:"server_id"                           description:""` //
	ChShowType                       int    `json:"chShowType"                       orm:"ch_show_type"                        description:""` //
	AreaId                           int    `json:"areaId"                           orm:"area_id"                             description:""` //
}
