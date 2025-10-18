// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// GbsgfBlacklist is the golang structure for table gbsgf_blacklist.
type GbsgfBlacklist struct {
	Id        int64       `json:"id"        orm:"id"         description:"黑名单ID"` // 黑名单ID
	Ip        string      `json:"ip"        orm:"ip"         description:"IP地址"`  // IP地址
	Remark    string      `json:"remark"    orm:"remark"     description:"备注"`    // 备注
	Status    int         `json:"status"    orm:"status"     description:"状态"`    // 状态
	CreatedAt *gtime.Time `json:"createdAt" orm:"created_at" description:"创建时间"`  // 创建时间
	UpdatedAt *gtime.Time `json:"updatedAt" orm:"updated_at" description:"更新时间"`  // 更新时间
}
