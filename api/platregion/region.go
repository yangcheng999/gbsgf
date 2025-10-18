package platregion

import (
	"gbsgf/internal/model/gb"

	"github.com/gogf/gf/v2/frame/g"
)

type PlatRegionReq struct {
	g.Meta `path:"/platregion/query" method:"get" tags:"PlatRegion" summary:"Get PlatRegion Info"`
	gb.PlatRegionReqInput
}
type PlatRegionRes struct {
	PlatRegionOut *gb.PlatRegionOutput `json:"out" dc:"查询区划信息（包含自区划和子设备）"`
}

// 新增
type AddReq struct {
	g.Meta `path:"/platregion/add" method:"post" tags:"PlatRegion" summary:"修改/新增区划"`
	gb.PlatRegionAddInput
}

type AddRes struct {
	PlatRegionModel *gb.PlatRegionModel `json:"platRegionModel" dc:"修改/新增区划返回结果"`
}

// 删除
type DeleteReq struct {
	g.Meta `path:"/platregion/delete" method:"post" tags:"PlatRegion" summary:"删除区划"`
	gb.PlatRegionDeleteInput
}
type DeleteRes struct{}

type ListConfSubRegionReq struct {
	g.Meta `path:"/conf/subregion/list" method:"get" tags:"Config Region" summary:"获取配置的子区划"`
	gb.ConfSubRegionReqInput
}
type ListConfSubRegionRes struct {
	List []*gb.ConfRegionModel `json:"list" dc:"subregion list"`
}
