// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// GbsgfDictType is the golang structure of table gbsgf_dict_type for DAO operations like Where/Data.
type GbsgfDictType struct {
	g.Meta    `orm:"table:gbsgf_dict_type, do:true"`
	Id        interface{} // 字典类型ID
	Pid       interface{} // 父类字典类型ID
	Name      interface{} // 字典类型名称
	Type      interface{} // 字典类型
	Sort      interface{} // 排序
	Remark    interface{} // 备注
	Status    interface{} // 字典类型状态
	CreatedAt *gtime.Time // 创建时间
	UpdatedAt *gtime.Time // 更新时间
}
