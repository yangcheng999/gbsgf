package common

import (
	"gbsgf/internal/model/system"

	"github.com/gogf/gf/v2/frame/g"
)

// 获取登录验证码
type LoginCaptchaReq struct {
	g.Meta `path:"/login/captcha" method:"get" tags:"通用" summary:"获取登录验证码"`
}

type LoginCaptchaRes struct {
	Cid    string `json:"cid" dc:"验证码ID"`
	Base64 string `json:"base64" dc:"验证码"`
}

// AccountLoginReq 提交账号登录
type AccountLoginReq struct {
	g.Meta `path:"/login/accountLogin" method:"post" tags:"通用" summary:"账号登录"`
	system.AccountLoginInput
}

type AccountLoginRes struct {
	*system.LoginModel
}
