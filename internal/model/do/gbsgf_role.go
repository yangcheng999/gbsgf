// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// GbsgfRole is the golang structure of table gbsgf_role for DAO operations like Where/Data.
type GbsgfRole struct {
	g.Meta    `orm:"table:gbsgf_role, do:true"`
	Id        interface{} // 角色ID
	Name      interface{} // 角色名称
	Key       interface{} // 角色权限字符串
	Remark    interface{} // 备注
	Sort      interface{} // 排序
	Status    interface{} // 角色状态
	CreatedAt *gtime.Time // 创建时间
	UpdatedAt *gtime.Time // 更新时间
}
