package gb

import "gbsgf/internal/model/entity"

type PlatRegionReqInput struct {
	ParentID  int64 `json:"parentId" dc:"父区划记录ID"`
	CasPlatID int64 `json:"casPlatID" dc:"平台ID，传值，则返回值的DevListWithShare有效"`
}

type PlatRegionOutput struct {
	RegionList       []*entity.PlatRegion           `json:"regionList" dc:"区划列表"`
	DevList          []*entity.PlatChannel          `json:"devList" dc:"设备列表"`
	DevListWithShare []*PlatChannelWithSharedStatus `json:"devListWithShare" dc:"设备列表（包含平台共享状态）"`
}

type PlatRegionModel struct {
	*entity.PlatRegion `json:"region" dc:"区划信息"`
}

type PlatRegionAddInput struct {
	Name     string `json:"name"     v:"required" dc:"区划名称"`
	Code     string `json:"code"     v:"required" dc:"区划编码"`
	ParentId int64  `json:"parentId" v:"required" description:"父区划ID"`
	SortIdx  int    `json:"sortIdx"  description:"排序字段"`
}

type PlatRegionDeleteInput struct {
	Id interface{} `json:"id" v:"required#区划ID不能为空" dc:"区划ID"`
}

// 配置区划查询
type ConfSubRegionReqInput struct {
	ParentID string `json:"parentId" dc:"父区划ID不填写，就是查最顶层区划"`
}

type ConfRegionModel struct {
	Code       string `json:"code" dc:"编码"`
	Name       string `json:"name" dc:"名称"`
	ParentCode string `json:"parentCode" dc:"父编码名称"`
}
