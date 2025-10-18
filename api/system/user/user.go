package user

import (
	"gbsgf/internal/model/form"

	"gbsgf/internal/model/system"

	"github.com/gogf/gf/v2/frame/g"
)

// 获取登录用户信息
type InfoReq struct {
	g.Meta `path:"/user/info" method:"get" tags:"用户" summary:"获取登录用户信息"`
}

type InfoRes struct {
	*system.LoginUserInfoModel
}

// LoginLogoutReq 注销登录
type LoginLogoutReq struct {
	g.Meta `path:"/user/logout" method:"post" tags:"通用" summary:"注销登录"`
}

type LoginLogoutRes struct{}

// EditReq 修改/新增
type EditReq struct {
	g.Meta `path:"/user/edit" method:"post" tags:"用户" summary:"修改/新增用户"`
	system.UserEditInput
}
type EditRes struct{}

// DeleteReq 删除
type DeleteReq struct {
	g.Meta `path:"/user/delete" method:"post" tags:"用户" summary:"删除用户"`
	system.UserDeleteInput
}
type DeleteRes struct{}

// 更新用户资料
type UpdateProfileReq struct {
	g.Meta `path:"/user/updateProfile" method:"post" tags:"用户" summary:"更新用户资料"`
	system.UserUpdateProfileInput
}

type UpdateProfileRes struct{}

// UpdatePwdReq 修改登录密码
type UpdatePwdReq struct {
	g.Meta `path:"/user/updatePwd" method:"post" tags:"用户" summary:"重置密码"`
	system.UserUpdatePwdInput
}
type UpdatePwdRes struct{}

// ResetPwdReq 重置密码
type ResetPwdReq struct {
	g.Meta `path:"/user/resetPwd" method:"post" tags:"用户" summary:"重置密码"`
	system.UserResetPwdInput
}

type ResetPwdRes struct{}

// 获取指定信息
type ViewReq struct {
	g.Meta `path:"/user/view" method:"get" tags:"用户" summary:"获取指定信息"`
	system.UserViewInput
}

type ViewRes struct {
	*system.UserViewModel
}

// 查询列表
type ListReq struct {
	g.Meta `path:"/user/list" method:"get" tags:"用户" summary:"获取用户列表"`
	system.UserListInput
}
type ListRes struct {
	List []*system.UserListModel `json:"list"   dc:"数据列表"`
	form.PageRes
}
