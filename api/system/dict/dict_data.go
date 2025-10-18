package dict

import (
	"gbsgf/internal/model/form"
	"gbsgf/internal/model/system"

	"github.com/gogf/gf/v2/frame/g"
)

// 修改/新增字典数据
type DataEditReq struct {
	g.Meta `path:"/dictData/edit" method:"post" tags:"字典数据" summary:"修改/新增字典数据"`
	system.DictDataEditInput
}

type DataEditRes struct{}

// 删除字典数据
type DataDeleteReq struct {
	g.Meta `path:"/dictData/delete" method:"post" tags:"字典数据" summary:"删除字典数据"`
	system.DictDataDeleteInput
}

type DataDeleteRes struct{}

// 查询列表
type DataListReq struct {
	g.Meta `path:"/dictData/list" method:"get" tags:"字典数据" summary:"获取字典数据列表"`
	system.DictDataListInput
}

type DataListRes struct {
	List []*system.DictDataListModel `json:"list"   dc:"数据列表"`
	form.PageRes
}

type DataSelectReq struct {
	g.Meta `path:"/dictData/option/{Type}" method:"get" tags:"字典数据" summary:"获取指定字典选项"`
	system.DataSelectInput
}

type DataSelectRes system.DataSelectModel

type DataSelectsReq struct {
	g.Meta `path:"/dictData/options" method:"get" tags:"字典数据" summary:"获取多个字典选项"`
	Types  []string `json:"types"`
}

type DataSelectsRes map[string]system.DataSelectModel
