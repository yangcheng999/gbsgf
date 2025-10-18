// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

// PlatRegion is the golang structure for table plat_region.
type PlatRegion struct {
	Id       int    `json:"id"       orm:"id"        description:""` //
	ParentId int    `json:"parentId" orm:"parent_id" description:""` //
	Name     string `json:"name"     orm:"name"      description:""` //
	Code     string `json:"code"     orm:"code"      description:""` //
	SortIdx  int    `json:"sortIdx"  orm:"sort_idx"  description:""` //
}
