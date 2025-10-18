// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// GbsgfUser is the golang structure for table gbsgf_user.
type GbsgfUser struct {
	Id           int64       `json:"id"           orm:"id"            description:"用户ID"` // 用户ID
	RoleId       int64       `json:"roleId"       orm:"role_id"       description:"角色ID"` // 角色ID
	RealName     string      `json:"realName"     orm:"real_name"     description:"真实姓名"` // 真实姓名
	Username     string      `json:"username"     orm:"username"      description:"帐号"`   // 帐号
	PasswordHash string      `json:"passwordHash" orm:"password_hash" description:"密码"`   // 密码
	Salt         string      `json:"salt"         orm:"salt"          description:"密码盐"`  // 密码盐
	Avatar       string      `json:"avatar"       orm:"avatar"        description:"头像"`   // 头像
	Sex          int         `json:"sex"          orm:"sex"           description:"性别"`   // 性别
	Email        string      `json:"email"        orm:"email"         description:"邮箱"`   // 邮箱
	Mobile       string      `json:"mobile"       orm:"mobile"        description:"手机号码"` // 手机号码
	Birthday     *gtime.Time `json:"birthday"     orm:"birthday"      description:"生日"`   // 生日
	Address      string      `json:"address"      orm:"address"       description:"联系地址"` // 联系地址
	Status       int         `json:"status"       orm:"status"        description:"状态"`   // 状态
	CreatedAt    *gtime.Time `json:"createdAt"    orm:"created_at"    description:"创建时间"` // 创建时间
	UpdatedAt    *gtime.Time `json:"updatedAt"    orm:"updated_at"    description:"修改时间"` // 修改时间
}
