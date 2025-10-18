// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
)

// GbsgfRoleMenu is the golang structure of table gbsgf_role_menu for DAO operations like Where/Data.
type GbsgfRoleMenu struct {
	g.Meta `orm:"table:gbsgf_role_menu, do:true"`
	RoleId interface{} // 角色ID
	MenuId interface{} // 菜单ID
}
