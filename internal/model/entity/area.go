// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

// Area is the golang structure for table area.
type Area struct {
	Id       int64  `json:"id"       orm:"id"        description:""` //
	Name     string `json:"name"     orm:"name"      description:""` //
	ParentId int64  `json:"parentId" orm:"parent_id" description:""` //
	SortIdx  int    `json:"sortIdx"  orm:"sort_idx"  description:""` //
}
