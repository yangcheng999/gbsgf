package gb

// 初始查询 start---
// 目录查询请求
type CatalogInput struct {
	RootId   string `json:"rootId" dc:"所属设备国标ID"`
	ParentID string `json:"parentId" dc:"父目录ID，根目录不传"` //行政区划的时候用于查询子区划
	ShowType int    `json:"showType" dc:"显示类型，1：行政区划 2：业务分组"`
}

// 目录查询结果
type CatalogModel struct {
	ID          uint64          `json:"id" dc:"主键"`
	RootId      string          `json:"rootId" dc:"所属设备国标ID"`
	ItemID      string          `json:"itemId" dc:"项目国标ID"` // 业务分组/行政区划
	ItemType    string          `json:"itemType" dc:"项目类型：catalog"`
	ShowType    int             `json:"showType" description:"显示类型，1：行政区划 2：业务分组"`
	Name        string          `json:"name" dc:"目录名称"`
	CatalogList []*CatalogModel `json:"catalogList" dc:"子目录列表"`
}

type CatalogOutput struct {
	CatalogList []*CatalogModel `json:"catalogList" dc:"目录列表（最大4层）"`
	DevItemList []*DevItemModel `json:"devItemList" dc:"设备列表"`
}

// 初始查询 end---

// 子目录查询 start---
// 查询行政区划/业务分组下面挂载的设备
type CatalogSubItemInput struct {
	RootId    string `json:"rootId" dc:"所属设备国标ID"`
	CatalogID string `json:"catalogId" dc:"父目录ID"`
	ShowType  int    `json:"showType" description:"显示类型，1：行政区划 2：业务分组"`
	//TODO: 是否查询通道规划状态
}

// 目录查询结果
type CatalogSubModel struct {
	ID       uint64 `json:"id" dc:"主键"`
	RootId   string `json:"rootId" dc:"所属设备国标ID"`
	ItemID   string `json:"itemId" dc:"项目国标ID"` // 行政区划/虚拟目录
	ItemType string `json:"itemType" dc:"项目类型：catalog"`
	ShowType int    `json:"showType" description:"显示类型，1：行政区划 2：业务分组"`
	Name     string `json:"name" dc:"目录名称"`
}

type CatalogSubItemOutput struct {
	SubCatList  []*CatalogSubModel `json:"subCatList" dc:"子目录列表（单层）"`
	DevItemList []*DevItemModel    `json:"devItemList" dc:"设备列表"`
}

// 子目录查询 end---

// 设备子设备查询 start---
// 设备的Parental为1时，说明该设备还管理着子设备，用这个查询
type DevSubItemInput struct {
	RootId string `json:"rootId" dc:"所属设备国标ID"`
	DevID  string `json:"devId" dc:"父设备ID"`
}

type DevItemModel struct {
	ID            uint64 `json:"id" dc:"主键"`
	RootId        string `json:"rootId" dc:"所属设备国标ID"`
	ItemID        string `json:"itemId"  dc:"子项目国标ID（设备子项目默认是设备类型）"`
	ItemType      string `json:"itemType" dc:"项目类型:device"`
	Name          string `json:"name" dc:"设备名称"`
	DevType       int    `json:"devType" dc:"设备类型："` //TODO：细分设备类型
	DevHasSubItem bool   `json:"devHasSubItem" dc:"设备是否有子项目（终端叶子节点，不能继续查询）"`
}

// 设备子设备查询 end---
