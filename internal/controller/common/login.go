package common

import (
	"context"

	apicommon "gbsgf/api/common"
	"gbsgf/internal/library/captcha"
	"gbsgf/internal/service"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/util/gconv"
)

var (
	Login = cLogin{}
)

type cLogin struct{}

// Captcha 登录验证码
func (c *cLogin) Captcha(ctx context.Context, _ *apicommon.LoginCaptchaReq) (res *apicommon.LoginCaptchaRes, err error) {
	cid, base64 := captcha.Generate(ctx)
	res = &apicommon.LoginCaptchaRes{Cid: cid, Base64: base64}
	return
}

// AccountLogin 账号登录
func (c *cLogin) AccountLogin(ctx context.Context, req *apicommon.AccountLoginReq) (res *apicommon.AccountLoginRes, err error) {
	if !captcha.Verify(req.Cid, req.Code) {
		err = gerror.New("验证码错误")
		return
	}

	model, err := service.User().AccountLogin(ctx, &req.AccountLoginInput)
	if err != nil {
		return
	}

	err = gconv.Scan(model, &res)
	return
}
