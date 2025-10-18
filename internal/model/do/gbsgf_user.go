// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// GbsgfUser is the golang structure of table gbsgf_user for DAO operations like Where/Data.
type GbsgfUser struct {
	g.Meta       `orm:"table:gbsgf_user, do:true"`
	Id           interface{} // 用户ID
	RoleId       interface{} // 角色ID
	RealName     interface{} // 真实姓名
	Username     interface{} // 帐号
	PasswordHash interface{} // 密码
	Salt         interface{} // 密码盐
	Avatar       interface{} // 头像
	Sex          interface{} // 性别
	Email        interface{} // 邮箱
	Mobile       interface{} // 手机号码
	Birthday     *gtime.Time // 生日
	Address      interface{} // 联系地址
	Status       interface{} // 状态
	CreatedAt    *gtime.Time // 创建时间
	UpdatedAt    *gtime.Time // 修改时间
}
