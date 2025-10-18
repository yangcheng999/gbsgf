package system

import (
	"context"
	apiuser "gbsgf/api/system/user"
	"gbsgf/internal/library/contexts"
	"gbsgf/internal/library/token"
	"gbsgf/internal/model/system"
	"gbsgf/internal/service"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/net/ghttp"
)

var (
	User = cUser{}
)

type cUser struct{}

// 登录用户信息
func (c *cUser) UserInfo(ctx context.Context, _ *apiuser.InfoReq) (res *apiuser.InfoRes, err error) {
	data, err := service.User().LoginUserInfo(ctx)
	if err != nil {
		return
	}

	res = new(apiuser.InfoRes)
	res.LoginUserInfoModel = data
	return
}

// Logout 注销登录
func (c *cUser) Logout(ctx context.Context, _ *apiuser.LoginLogoutReq) (res *apiuser.LoginLogoutRes, err error) {
	err = token.Logout(ghttp.RequestFromCtx(ctx))
	return
}

// 更新用户资料
func (c *cUser) UpdateProfile(ctx context.Context, req *apiuser.UpdateProfileReq) (res *apiuser.UpdateProfileRes, err error) {
	err = service.User().UpdateProfile(ctx, &req.UserUpdateProfileInput)
	return
}

// 修改登录密码
func (c *cUser) UpdatePwd(ctx context.Context, req *apiuser.UpdatePwdReq) (res *apiuser.UpdatePwdRes, err error) {
	var userId = contexts.Get(ctx).User.Id
	if userId <= 0 {
		err = gerror.New("获取用户信息失败！")
		return
	}

	err = service.User().UpdatePwd(ctx, &system.UserUpdatePwdInput{
		Id:          userId,
		OldPassword: req.OldPassword,
		NewPassword: req.NewPassword,
	})
	return
}

// 重置密码
func (c *cUser) ResetPwd(ctx context.Context, req *apiuser.ResetPwdReq) (res *apiuser.ResetPwdRes, err error) {
	err = service.User().ResetPwd(ctx, &req.UserResetPwdInput)
	return
}

// 删除用户
func (c *cUser) Delete(ctx context.Context, req *apiuser.DeleteReq) (res *apiuser.DeleteRes, err error) {
	err = service.User().Delete(ctx, &req.UserDeleteInput)
	return
}

// 修改/新增用户
func (c *cUser) Edit(ctx context.Context, req *apiuser.EditReq) (res *apiuser.EditRes, err error) {
	err = service.User().Edit(ctx, &req.UserEditInput)
	return
}

// 获取指定用户信息
func (c *cUser) View(ctx context.Context, req *apiuser.ViewReq) (res *apiuser.ViewRes, err error) {
	data, err := service.User().View(ctx, &req.UserViewInput)
	if err != nil {
		return
	}

	res = new(apiuser.ViewRes)
	res.UserViewModel = data
	return
}

// 查看用户列表
func (c *cUser) List(ctx context.Context, req *apiuser.ListReq) (res *apiuser.ListRes, err error) {
	list, totalCount, err := service.User().List(ctx, &req.UserListInput)
	if err != nil {
		return
	}

	res = new(apiuser.ListRes)
	res.List = list
	res.PageRes.Pack(req, totalCount)
	return
}
