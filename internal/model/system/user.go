package system

import (
	"gbsgf/internal/model/entity"
	"gbsgf/internal/model/form"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// 修改登录密码
type UserUpdatePwdInput struct {
	Id          int64  `json:"id" dc:"用户ID"`
	OldPassword string `json:"oldPassword" v:"required#原密码不能为空"  dc:"原密码"`
	NewPassword string `json:"newPassword" v:"required|length:6,16#新密码不能为空#新密码需在6~16之间"  dc:"新密码"`
}

// 重置密码
type UserResetPwdInput struct {
	Password string `json:"password" v:"required#密码不能为空"  dc:"密码"`
	Id       int64  `json:"id" dc:"用户ID"`
}

// 更新用户资料
type UserUpdateProfileInput struct {
	Avatar   string      `json:"avatar"   v:"required#头像不能为空"     dc:"头像"`
	RealName string      `json:"realName"  v:"required#真实姓名不能为空"       dc:"真实姓名"`
	Birthday *gtime.Time `json:"birthday"    dc:"生日"`
	Sex      int         `json:"sex"         dc:"性别"`
	Address  string      `json:"address"     dc:"联系地址"`
}

// 获取用户列表
type UserListInput struct {
	form.PageReq
	RoleId    int     `json:"roleId"     dc:"角色ID"`
	Username  string  `json:"username"   dc:"用户名"`
	CreatedAt []int64 `json:"createdAt"  dc:"创建时间"`
}

type UserListModel struct {
	Id           int64       `json:"id"                 orm:"id"                   description:"管理员ID"`
	RoleId       int64       `json:"roleId"             orm:"role_id"              description:"角色ID"`
	RealName     string      `json:"realName"           orm:"real_name"            description:"真实姓名"`
	Username     string      `json:"username"           orm:"username"             description:"帐号"`
	PasswordHash string      `json:"passwordHash"       orm:"password_hash"        description:"密码"`
	Salt         string      `json:"salt"               orm:"salt"                 description:"密码盐"`
	Avatar       string      `json:"avatar"             orm:"avatar"               description:"头像"`
	Sex          int         `json:"sex"                orm:"sex"                  description:"性别"`
	Email        string      `json:"email"              orm:"email"                description:"邮箱"`
	Mobile       string      `json:"mobile"             orm:"mobile"               description:"手机号码"`
	Address      string      `json:"address"            orm:"address"              description:"联系地址"`
	Remark       string      `json:"remark"             orm:"remark"               description:"备注"`
	Status       int         `json:"status"             orm:"status"               description:"状态"`
	CreatedAt    *gtime.Time `json:"createdAt"          orm:"created_at"           description:"创建时间"`
	UpdatedAt    *gtime.Time `json:"updatedAt"          orm:"updated_at"           description:"修改时间"`
}

// 修改用户
type UserEditInput struct {
	Id           int64  `json:"id"                                            dc:"用户ID"`
	RoleId       int64  `json:"roleId"    v:"required#角色不能为空"             dc:"角色ID"`
	Username     string `json:"username"   v:"required#账号不能为空"            dc:"帐号"`
	PasswordHash string `json:"passwordHash"                                  dc:"密码hash"`
	Password     string `json:"password"                                      dc:"密码"`
	RealName     string `json:"realName"                                      dc:"真实姓名"`
	Avatar       string `json:"avatar"                                        dc:"头像"`
	Sex          int    `json:"sex"                                           dc:"性别"`
	Email        string `json:"email"                                         dc:"邮箱"`
	Address      string `json:"address"                                       dc:"默认地址"`
	Mobile       string `json:"mobile"                                        dc:"手机号码"`
	Remark       string `json:"remark"                                        dc:"备注"`
	Status       int    `json:"status"                                        dc:"状态"`
}

// 新增用户
type UserAddInput struct {
	*UserEditInput
	Salt string `json:"salt"               dc:"密码盐"`
}

// 删除用户
type UserDeleteInput struct {
	Id interface{} `json:"id" v:"required#用户ID不能为空" dc:"用户ID"`
}

// 用户唯一属性
type VerifyUniqueInput struct {
	Id    int64
	Where g.Map
}

// 登录用户角色信息
type UserLoginPermissions []string

type UserViewInput struct {
	Id int64 `json:"id" dc:"用户ID"`
}

type UserViewModel struct {
	entity.GbsgfUser
	RoleName string `json:"roleName"    dc:"所属角色"`
}
