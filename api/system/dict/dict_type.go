package dict

import (
	"gbsgf/internal/model/system"

	"github.com/gogf/gf/v2/frame/g"
)

// 字典类型树
type TypeTreeReq struct {
	g.Meta `path:"/dictType/tree" tags:"字典类型" method:"get" summary:"字典类型树列表"`
}

type TypeTreeRes struct {
	List []*system.DictTypeTree `json:"list"   dc:"数据列表"`
}

// 修改/新增字典数据
type TypeEditReq struct {
	g.Meta `path:"/dictType/edit" method:"post" tags:"字典类型" summary:"修改/新增字典类型"`
	system.DictTypeEditInput
}

type TypeEditRes struct{}

// 删除字典类型
type TypeDeleteReq struct {
	g.Meta `path:"/dictType/delete" method:"post" tags:"字典类型" summary:"删除字典类型"`
	system.DictTypeDeleteInput
}

type TypeDeleteRes struct{}
