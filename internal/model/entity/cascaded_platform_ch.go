// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

// CascadedPlatformCh is the golang structure for table cascaded_platform_ch.
type CascadedPlatformCh struct {
	Id         int64 `json:"id"         orm:"id"           description:""` //
	CasPlatId  int64 `json:"casPlatId"  orm:"cas_plat_id"  description:""` //
	PlatChanId int64 `json:"platChanId" orm:"plat_chan_id" description:""` //
}
