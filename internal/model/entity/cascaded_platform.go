// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

// CascadedPlatform is the golang structure for table cascaded_platform.
type CascadedPlatform struct {
	Id                  uint64 `json:"id"                  orm:"id"                    description:""` //
	Enable              int    `json:"enable"              orm:"enable"                description:""` //
	Name                string `json:"name"                orm:"name"                  description:""` //
	ServerGbId          string `json:"serverGbId"          orm:"server_gb_id"          description:""` //
	ServerGbDomain      string `json:"serverGbDomain"      orm:"server_gb_domain"      description:""` //
	ServerIp            string `json:"serverIp"            orm:"server_ip"             description:""` //
	ServerPort          int    `json:"serverPort"          orm:"server_port"           description:""` //
	ClientIp            string `json:"clientIp"            orm:"client_ip"             description:""` //
	ClientPort          int    `json:"clientPort"          orm:"client_port"           description:""` //
	Username            string `json:"username"            orm:"username"              description:""` //
	Password            string `json:"password"            orm:"password"              description:""` //
	Expires             string `json:"expires"             orm:"expires"               description:""` //
	KeepTimeout         string `json:"keepTimeout"         orm:"keep_timeout"          description:""` //
	Transport           string `json:"transport"           orm:"transport"             description:""` //
	CivilCode           string `json:"civilCode"           orm:"civil_code"            description:""` //
	Manufacturer        string `json:"manufacturer"        orm:"manufacturer"          description:""` //
	Model               string `json:"model"               orm:"model"                 description:""` //
	Address             string `json:"address"             orm:"address"               description:""` //
	CharacterSet        string `json:"characterSet"        orm:"character_set"         description:""` //
	Rtcp                int    `json:"rtcp"                orm:"rtcp"                  description:""` //
	OnLine              int    `json:"onLine"              orm:"on_line"               description:""` //
	RegisterWay         int    `json:"registerWay"         orm:"register_way"          description:""` //
	Secrecy             int    `json:"secrecy"             orm:"secrecy"               description:""` //
	CreateTime          string `json:"createTime"          orm:"create_time"           description:""` //
	UpdateTime          string `json:"updateTime"          orm:"update_time"           description:""` //
	CatalogWithPlatform int    `json:"catalogWithPlatform" orm:"catalog_with_platform" description:""` //
	CatalogWithGroup    int    `json:"catalogWithGroup"    orm:"catalog_with_group"    description:""` //
	CatalogWithRegion   int    `json:"catalogWithRegion"   orm:"catalog_with_region"   description:""` //
	AutoPushChannel     int    `json:"autoPushChannel"     orm:"auto_push_channel"     description:""` //
}
