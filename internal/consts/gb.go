package consts

// 国标用常亮
const (
	StreamVHost = "__defaultVhost__"
	StreamAPP   = "rtp"
)

const (
	//这里重新定义是为了前端好理解，规避SDP知识
	//国标操作类型
	OPRealPlay = "Play"
	OPPlayback = "Playback"
	OPDownload = "Download"
)

const (
	GTimeFormat = "Y-m-d H:i:s"
)

const (
	GChannelTypeUndefined = 0 //未定义的
	GChannelTypeRegion    = 1 //行政区划
	GChannelTypeBSNS      = 2 //业务分组
	GChannelTypeVGroup    = 3 //虚拟组织
	//TODO：其他类型
)

const (
	RegionCatalogShowType = 1 //行政区划方式显示
	BSNSCatalogShowType   = 2 //虚拟组织方式显示
)

const (
	BSNSGroupType = 1 //业务分组
	BSNSVOrgType  = 2 //虚拟组织
)

const (
	CatalogItemType = "catalog"
	DeviceItemType  = "device"
)
