package gb

import "gbsgf/internal/model/entity"

type AreaReqInput struct {
	ParentID string `json:"parentId" dc:"父区域ID"`
}

type AreaOutput struct {
	AreaList []*entity.Area   `json:"areaList" dc:"区域列表"`
	DevList  []*entity.Device `json:"devList" dc:"设备列表"`
}

type AreaModel struct {
	*entity.Area `json:"area" dc:"区域信息"`
}

type AreaEditInput struct {
	ID       int    `json:"id" dc:"主键"`
	Name     string `json:"name"     v:"required" dc:"区域名称"`           //
	ParentId int64  `json:"parentId" v:"required" description:"父区域ID"` //
	SortIdx  int    `json:"sortIdx"  description:"排序字段"`               //
}

type AreaEditRes struct {
	ID int `json:"id" dc:"添加的信息ID"`
}

type AreaDeleteInput struct {
	Id interface{} `json:"id" v:"required#区域ID不能为空" dc:"区域ID"`
}
