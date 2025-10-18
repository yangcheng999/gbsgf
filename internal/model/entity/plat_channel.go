// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

// PlatChannel is the golang structure for table plat_channel.
type PlatChannel struct {
	Id                 int64   `json:"id"                 orm:"id"                  description:""` //
	ChannelId          int64   `json:"channelId"          orm:"channel_id"          description:""` //
	CustomDeviceId     string  `json:"customDeviceId"     orm:"custom_device_id"    description:""` //
	CustomName         string  `json:"customName"         orm:"custom_name"         description:""` //
	CustomManufacturer string  `json:"customManufacturer" orm:"custom_manufacturer" description:""` //
	CustomModel        string  `json:"customModel"        orm:"custom_model"        description:""` //
	CustomOwner        string  `json:"customOwner"        orm:"custom_owner"        description:""` //
	CustomCivilCode    string  `json:"customCivilCode"    orm:"custom_civil_code"   description:""` //
	CustomBlock        string  `json:"customBlock"        orm:"custom_block"        description:""` //
	CustomAddress      string  `json:"customAddress"      orm:"custom_address"      description:""` //
	CustomParental     int     `json:"customParental"     orm:"custom_parental"     description:""` //
	CustomParentId     string  `json:"customParentId"     orm:"custom_parent_id"    description:""` //
	CustomSafetyWay    int     `json:"customSafetyWay"    orm:"custom_safety_way"   description:""` //
	CustomRegisterWay  int     `json:"customRegisterWay"  orm:"custom_register_way" description:""` //
	CustomSecrecy      int     `json:"customSecrecy"      orm:"custom_secrecy"      description:""` //
	CustomStatus       string  `json:"customStatus"       orm:"custom_status"       description:""` //
	CustomLongitude    float64 `json:"customLongitude"    orm:"custom_longitude"    description:""` //
	CustomLatitude     float64 `json:"customLatitude"     orm:"custom_latitude"     description:""` //
	CustomPtzType      int     `json:"customPtzType"      orm:"custom_ptz_type"     description:""` //
	GroupId            int     `json:"groupId"            orm:"group_id"            description:""` //
	RegionId           int     `json:"regionId"           orm:"region_id"           description:""` //
	SortIdx            int     `json:"sortIdx"            orm:"sort_idx"            description:""` //
}
