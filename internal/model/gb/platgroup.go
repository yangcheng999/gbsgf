package gb

import "gbsgf/internal/model/entity"

type PlatGroupReqInput struct {
	ParentID  int64 `json:"parentId" dc:"父分组ID"`
	CasPlatID int64 `json:"casPlatID" dc:"平台ID，传值，则返回值的DevListWithShare有效"`
}

type PlatGroupOutput struct {
	GroupList        []*entity.PlatGroup            `json:"groupList" dc:"分组列表"`
	DevList          []*entity.PlatChannel          `json:"devList" dc:"设备列表"`
	DevListWithShare []*PlatChannelWithSharedStatus `json:"devListWithShare" dc:"设备列表（包含平台共享状态）"`
}

type PlatGroupModel struct {
	*entity.PlatGroup `json:"group" dc:"分组信息"`
}

// 当父节点是业务分组时，ParentCode和BusinessGroupCode相同
type PlatGroupReportModel struct {
	entity.PlatGroup
	ParentCode        string `json:"parentCode"          orm:"parent_code"           description:""`
	ParentType        int    `json:"parentType"          orm:"parent_type"           description:""`
	BusinessGroupCode string `json:"businessGroupCode"   orm:"business_group_code"   description:""`
}

type PlatGroupAddInput struct {
	Name     string `json:"name"     v:"required" dc:"分组名称"`
	Code     string `json:"code"     v:"required" dc:"分组编码"`
	ParentId int    `json:"parentId" v:"required" description:"父分组ID"`
	SortIdx  int    `json:"sortIdx"  description:"排序字段"`
}

type PlatGroupAddRes struct {
	ID int `json:"id" dc:"添加的信息ID"`
}

type PlatGroupDeleteInput struct {
	Id interface{} `json:"id" v:"required#分组ID不能为空" dc:"分组ID"`
}
