package common

import (
	"gbsgf/internal/model"

	"github.com/gogf/gf/v2/frame/g"
)

// SiteConfigReq 获取配置
type SiteConfigReq struct {
	g.Meta `path:"/site/config" method:"get" tags:"通用" summary:"获取配置"`
}

type SiteConfigRes struct {
	Version string `json:"version"        dc:"系统版本"`
	WsAddr  string `json:"wsAddr"         dc:"客户端websocket地址"`
	Domain  string `json:"domain"         dc:"对外域名"`
	Mode    string `json:"mode"           dc:"运行模式"`
}

// 获取登录配置（因为是配置，所以放在该文件）
type SiteLoginConfigReq struct {
	g.Meta `path:"/site/loginConfig" method:"get" tags:"通用" summary:"获取登录配置"`
}

type SiteLoginConfigRes struct {
	*model.LoginConfig
}

type SitePingReq struct {
	g.Meta `path:"/site/ping" method:"get" tags:"通用" summary:"ping"`
}

type SitePingRes struct{}
