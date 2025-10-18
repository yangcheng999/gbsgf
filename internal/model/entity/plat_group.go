// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

// PlatGroup is the golang structure for table plat_group.
type PlatGroup struct {
	Id              int    `json:"id"              orm:"id"                description:""` //
	ParentId        int    `json:"parentId"        orm:"parent_id"         description:""` //
	Name            string `json:"name"            orm:"name"              description:""` //
	Code            string `json:"code"            orm:"code"              description:""` //
	SortIdx         int    `json:"sortIdx"         orm:"sort_idx"          description:""` //
	GroupType       int    `json:"groupType"       orm:"group_type"        description:""` //
	BusinessGroupId int    `json:"businessGroupId" orm:"business_group_id" description:""` //
}
