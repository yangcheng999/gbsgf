package device

import (
	"gbsgf/internal/model/gb"

	"github.com/gogf/gf/v2/frame/g"
)

type AreaReq struct {
	g.Meta `path:"/area/query" method:"get" tags:"Area" summary:"Get Area Info"`
	gb.AreaReqInput
}
type AreaRes struct {
	AreaOut *gb.AreaOutput `json:"areaOutput" dc:"查询区域信息（包含自区域和子设备）"`
}

// 修改/新增
type EditReq struct {
	g.Meta `path:"/area/edit" method:"post" tags:"Area" summary:"修改/新增区域"`
	gb.AreaEditInput
}

type EditRes struct {
	AreaModel *gb.AreaModel `json:"areaModel" dc:"修改/新增区域返回结果"`
}

// 删除
type DeleteReq struct {
	g.Meta `path:"/area/delete" method:"post" tags:"Area" summary:"删除区域"`
	gb.AreaDeleteInput
}
type DeleteRes struct{}
