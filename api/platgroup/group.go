package platgroup

import (
	"gbsgf/internal/model/gb"

	"github.com/gogf/gf/v2/frame/g"
)

type PlatGroupReq struct {
	g.Meta `path:"/platgroup/query" method:"get" tags:"PlatGroup" summary:"Get PlatGroup Info"`
	gb.PlatGroupReqInput
}
type PlatGroupRes struct {
	PlatGroupOut *gb.PlatGroupOutput `json:"out" dc:"查询分组信息（包含分组和子设备）"`
}

// 新增
type AddReq struct {
	g.Meta `path:"/platgroup/add" method:"post" tags:"PlatGroup" summary:"新增分组"`
	gb.PlatGroupAddInput
}

type AddRes struct {
	PlatGroupModel *gb.PlatGroupModel `json:"platgroupModel" dc:"新增分组返回结果"`
}

// 删除
type DeleteReq struct {
	g.Meta `path:"/platgroup/delete" method:"post" tags:"PlatGroup" summary:"删除分组"`
	gb.PlatGroupDeleteInput
}
type DeleteRes struct{}
