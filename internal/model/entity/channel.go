// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

// Channel is the golang structure for table channel.
type Channel struct {
	Id                      uint64  `json:"id"                      orm:"id"                        description:""` //
	RootId                  string  `json:"rootId"                  orm:"root_id"                   description:""` //
	DeviceId                string  `json:"deviceId"                orm:"device_id"                 description:""` //
	Name                    string  `json:"name"                    orm:"name"                      description:""` //
	Manufacturer            string  `json:"manufacturer"            orm:"manufacturer"              description:""` //
	Model                   string  `json:"model"                   orm:"model"                     description:""` //
	Owner                   string  `json:"owner"                   orm:"owner"                     description:""` //
	CivilCode               string  `json:"civilCode"               orm:"civil_code"                description:""` //
	Block                   string  `json:"block"                   orm:"block"                     description:""` //
	Address                 string  `json:"address"                 orm:"address"                   description:""` //
	Parental                int     `json:"parental"                orm:"parental"                  description:""` //
	ParentId                string  `json:"parentId"                orm:"parent_id"                 description:""` //
	SafetyWay               int     `json:"safetyWay"               orm:"safety_way"                description:""` //
	RegisterWay             int     `json:"registerWay"             orm:"register_way"              description:""` //
	Secrecy                 int     `json:"secrecy"                 orm:"secrecy"                   description:""` //
	Status                  string  `json:"status"                  orm:"status"                    description:""` //
	Longitude               float64 `json:"longitude"               orm:"longitude"                 description:""` //
	Latitude                float64 `json:"latitude"                orm:"latitude"                  description:""` //
	PtzType                 int     `json:"ptzType"                 orm:"ptz_type"                  description:""` //
	BusinessGroupId         string  `json:"businessGroupId"         orm:"business_group_id"         description:""` //
	CreateTime              string  `json:"createTime"              orm:"create_time"               description:""` //
	UpdateTime              string  `json:"updateTime"              orm:"update_time"               description:""` //
	ChannelType             int     `json:"channelType"             orm:"channel_type"              description:""` //
	SubscribeMobilePosition int     `json:"subscribeMobilePosition" orm:"subscribe_mobile_position" description:""` //
}
