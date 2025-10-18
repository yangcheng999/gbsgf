package gb

import (
	"gbsgf/internal/model/entity"
	"gbsgf/internal/model/form"
)

type GbCascadedPlatformEditInput struct {
	ID                  uint64 `json:"id" dc:"主键"`
	Enable              int    `json:"enable" dc:"是否启用，0-禁用，1-启用"`
	Name                string `json:"name" v:"length:1,255" dc:"平台名称"`
	ServerGbId          string `json:"serverGbId" v:"required|length:1,50" dc:"平台国标编号"`
	ServerGbDomain      string `json:"serverGbDomain" v:"length:1,50" dc:"平台国标域"`
	ServerIp            string `json:"serverIp" v:"length:1,50" dc:"服务器IP地址"`
	ServerPort          int    `json:"serverPort" v:"between:1,65535" dc:"服务器端口"`
	ClientIp            string `json:"clientIp" v:"length:1,50" dc:"下级IP地址，可填Nat地址"`
	ClientPort          int    `json:"clientPort" v:"between:1,65535" dc:"下级端口"`
	Username            string `json:"username" v:"length:1,255" dc:"用户名"`
	Password            string `json:"password" v:"length:1,50" dc:"密码"`
	Expires             string `json:"expires" v:"length:1,50" dc:"有效期"`
	KeepTimeout         string `json:"keepTimeout" v:"length:1,50" dc:"保持超时时间"`
	Transport           string `json:"transport" v:"in:UDP,TCP" dc:"传输协议（UDP/TCP）"`
	CivilCode           string `json:"civilCode" v:"length:1,50" dc:"行政区域代码"`
	Manufacturer        string `json:"manufacturer" v:"length:1,255" dc:"生产厂商"`
	Model               string `json:"model" v:"length:1,255" dc:"型号"`
	Address             string `json:"address" v:"length:1,255" dc:"地址"`
	CharacterSet        string `json:"characterSet" v:"length:1,50" dc:"字符集"`
	Rtcp                int    `json:"rtcp"  v:"in:0,1" dc:"是否启用RTCP，0-禁用，1-启用"`
	OnLine              int    `json:"onLine" dc:"在线状态，0-离线，1-在线"`
	RegisterWay         int    `json:"registerWay" dc:"注册方式"`
	Secrecy             int    `json:"secrecy" dc:"保密等级"`
	CreateTime          string `json:"createTime" v:"length:1,50" dc:"创建时间"`
	UpdateTime          string `json:"updateTime" v:"length:1,50" dc:"更新时间"`
	CatalogWithPlatform int    `json:"catalogWithPlatform" v:"in:0,1" dc:"是否包含平台目录，0-不包含，1-包含"`
	CatalogWithGroup    int    `json:"catalogWithGroup" v:"in:0,1" dc:"是否包含分组目录，0-不包含，1-包含"`
	CatalogWithRegion   int    `json:"catalogWithRegion" v:"in:0,1" dc:"是否包含区域目录，0-不包含，1-包含"`
	AutoPushChannel     int    `json:"autoPushChannel" dc:"是否自动推送通道，0-不自动，1-自动"`
}

// 设备查询输入参数
type ListPlatformInput struct {
	form.PageReq
	ServerGbId string `json:"serverGbId" dc:"平台国标ID"`
	Name       string `json:"name" dc:"平台名称"`
}

// 查询结果记录
type GbPlatformModel struct {
	*entity.CascadedPlatform
}

// 删除设备输入参数
type GbPlatformDeleteInput struct {
	Id interface{} `json:"id" v:"required#ID不能为空" dc:"平台ID"`
}
