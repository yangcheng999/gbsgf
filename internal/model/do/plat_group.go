// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
)

// PlatGroup is the golang structure of table plat_group for DAO operations like Where/Data.
type PlatGroup struct {
	g.Meta          `orm:"table:plat_group, do:true"`
	Id              interface{} //
	ParentId        interface{} //
	Name            interface{} //
	Code            interface{} //
	SortIdx         interface{} //
	GroupType       interface{} //
	BusinessGroupId interface{} //
}
