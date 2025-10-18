// @Copyright  Copyright (c) 2025 YC
// @Author  YC <411249048@qq.com>
// @License MIT
package catalog

import (
	"context"
	"gbsgf/internal/consts"
	"gbsgf/internal/dao"
	"gbsgf/internal/global"
	"gbsgf/internal/model/gb"
	"gbsgf/internal/service"
	"strings"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
)

type (
	sCatalog struct{}
)

func init() {
	service.RegisterCatalog(NewCatalog())
}

func NewCatalog() service.ICatalog {
	return &sCatalog{}
}

// 初始化查询目录
func (c *sCatalog) InitQuery(ctx context.Context, in *gb.CatalogInput) (catalog *gb.CatalogOutput, err error) {
	catalog = new(gb.CatalogOutput)
	if in.ShowType == consts.RegionCatalogShowType {
		//行政区划
		catalog.CatalogList, err = c.regionQuery(ctx, in)
	} else {
		//业务分组
		catalog.CatalogList, err = c.bsNsQuery(ctx, in)
	}
	catalog.DevItemList, _ = c.rootDevQuery(ctx, in.RootId)
	return
}

// 查找行政区划目录信息（主函数）
func (c *sCatalog) regionQuery(ctx context.Context, in *gb.CatalogInput) (catalog []*gb.CatalogModel, err error) {
	// 加载所有符合条件的行政区划（DeviceId长度<=8）
	var (
		chanList  []*gb.GbChannelModel
		topLevels []int
	)

	mod := dao.Channel.Ctx(ctx)
	cols := dao.Channel.Columns()
	mod = mod.Where(cols.RootId, in.RootId).
		Where(cols.ChannelType, consts.GChannelTypeRegion)
	if in.ParentID != "" {
		//查询子区划
		//行政区划的DeviceId是按层级递进的，如：110000（省）→110100（市）→110101（区）
		//所以查询子区划时用模糊查询
		mod = mod.WhereLike(cols.DeviceId, in.ParentID+"%")
		mod = mod.WhereNot(cols.DeviceId, in.ParentID) //避免查询到上级
	}
	err = mod.Scan(&chanList)
	if err != nil {
		return nil, err
	}

	catalog = make([]*gb.CatalogModel, 0)
	remaining := chanList // 初始剩余列表为全部数据

	// 定义需要作为"顶层"处理的长度顺序：2→4→6→8位
	if in.ParentID == "" {
		topLevels = []int{2, 4, 6, 8}
	} else if len(in.ParentID) == 2 {
		topLevels = []int{4, 6, 8}
	} else if len(in.ParentID) == 4 {
		topLevels = []int{6, 8}
	} else if len(in.ParentID) == 6 {
		topLevels = []int{8}
	} else {
		// 超过最大长度或者父区域长度异常，直接返回空目录
		return catalog, nil
	}

	// 循环处理每个顶层长度，直到剩余列表为空或所有顶层都处理完
	for _, topLen := range topLevels {
		if len(remaining) == 0 {
			break // 剩余列表为空，提前退出
		}

		// 以当前topLen为顶层，处理其及下属子区划，返回更新后的剩余列表
		remaining, err = c.processRegionByLength(ctx, remaining, topLen, &catalog)
		if err != nil {
			return nil, err
		}
	}

	// 若仍有剩余（如不符合2/4/6/8位的异常数据），可记录日志或特殊处理
	if len(remaining) > 0 {
		g.Log().Warning(ctx, "存在未处理的行政区划数据：", remaining)
	}

	return catalog, nil
}

// 按指定长度处理行政区划（作为顶层），返回剩余未处理的列表
func (c *sCatalog) processRegionByLength(
	ctx context.Context,
	chanList []*gb.GbChannelModel, //剩余待处理通道列表
	topLen int, // 当前作为顶层的长度（如2、4、6、8）
	catalog *[]*gb.CatalogModel,
) (remaining []*gb.GbChannelModel, err error) {
	remaining = make([]*gb.GbChannelModel, 0, len(chanList))
	topLevelItems := make([]*gb.GbChannelModel, 0)

	// 分离当前顶层（topLen位）和剩余项
	for _, item := range chanList {
		if len(item.DeviceId) == topLen {
			topLevelItems = append(topLevelItems, item)
		} else {
			remaining = append(remaining, item)
		}
	}

	// 处理每个顶层区划，并递归查询其下属子区划
	for _, topItem := range topLevelItems {
		// 添加当前顶层区划到目录
		catalogItem := &gb.CatalogModel{
			ID:       topItem.Id,
			RootId:   topItem.RootId,
			ItemID:   topItem.DeviceId,
			ItemType: consts.CatalogItemType,
			ShowType: consts.RegionCatalogShowType, //行政区划方式
			Name:     topItem.Name,
			//CatalogList
		}
		//添加到顶层数组
		*catalog = append(*catalog, catalogItem)
		// 递归查询下属子区划（按topLen+2递增，直到8位）
		// 传入剩余列表的副本，避免递归修改原剩余列表
		subRemaining := make([]*gb.GbChannelModel, len(remaining))
		copy(subRemaining, remaining)

		// 递归查询子区划（子区划长度=当前顶层+2）
		remaining = c.querySubRegion(ctx, subRemaining, topLen+2, topItem.DeviceId, &catalogItem.CatalogList)
	}

	return
}

// 递归查询子区划（支持层级递进：如4→6→8，6→8）
// parentID：当前子区划的父级DeviceID，用于目录关联
func (c *sCatalog) querySubRegion(
	ctx context.Context,
	remainingList []*gb.GbChannelModel,
	targetLen int,
	parentID string,
	catalog *[]*gb.CatalogModel,
) (remaining []*gb.GbChannelModel) {
	// 终止条件：超过最大长度（8位）或剩余列表为空
	remaining = remainingList
	subItems := make([]*gb.GbChannelModel, 0)
	if targetLen > 8 || len(remainingList) == 0 {
		return
	}

	remaining = make([]*gb.GbChannelModel, 0, len(remainingList))
	for _, item := range remainingList {
		if len(item.DeviceId) == targetLen && strings.HasPrefix(item.DeviceId, parentID) {
			//长度满足，且前缀和父区域相同
			subItems = append(subItems, item)
		} else {
			remaining = append(remaining, item)
		}
	}

	if len(subItems) == 0 {
		// 当前层级没有targetLen长度的子区划，再加一层往下找
		subRemaining := make([]*gb.GbChannelModel, len(remaining))
		copy(subRemaining, remaining)
		remaining = c.querySubRegion(ctx, subRemaining, targetLen+2, parentID, catalog)
		return
	}

	// 处理当前层级子区划，并递归查询下一级
	for _, subItem := range subItems {
		catalogItem := &gb.CatalogModel{
			ID:       subItem.Id,
			RootId:   subItem.RootId,
			ItemID:   subItem.DeviceId,
			ItemType: consts.CatalogItemType,
			ShowType: consts.RegionCatalogShowType, //行政区划方式
			Name:     subItem.Name,
			//CatalogList
		}
		*catalog = append(*catalog, catalogItem)

		// 递归查询下一级子区划（targetLen+2）
		subRemaining := make([]*gb.GbChannelModel, len(remaining))
		copy(subRemaining, remaining)

		//更新剩余
		remaining = c.querySubRegion(ctx, subRemaining, targetLen+2, subItem.DeviceId, &catalogItem.CatalogList)
	}

	//这边再来处理一次，寻找每个层级未处理的子区划
	if targetLen < 8 && len(remaining) > 0 {
		for i := targetLen; i < 8; i += 2 {
			subRemaining := make([]*gb.GbChannelModel, len(remaining))
			copy(subRemaining, remaining)
			//内部会在继续往后找
			remaining = c.querySubRegion(ctx, subRemaining, i+2, parentID, catalog)
		}
	}

	return
}

// 查找业务分组（虚拟目录）目录信息
func (c *sCatalog) bsNsQuery(ctx context.Context, in *gb.CatalogInput) (catalog []*gb.CatalogModel, err error) {
	//查询所有业务分组
	var chanBsNsList []*gb.GbChannelModel
	cols := dao.Channel.Columns()
	mod := dao.Channel.Ctx(ctx)
	mod = mod.Where(cols.RootId, in.RootId).
		Where(cols.ChannelType, consts.GChannelTypeBSNS)
	err = mod.Scan(&chanBsNsList)
	if err != nil {
		return nil, err
	}
	catalog = make([]*gb.CatalogModel, 0)
	for _, bsItem := range chanBsNsList {
		subCatalogList := make([]*gb.CatalogModel, 0)
		catalog = append(catalog, &gb.CatalogModel{
			ID:          bsItem.Id,
			RootId:      bsItem.RootId,
			ItemID:      bsItem.DeviceId,
			ItemType:    consts.CatalogItemType,
			ShowType:    consts.BSNSCatalogShowType, //业务分组方式
			Name:        bsItem.Name,
			CatalogList: subCatalogList, //虚拟目录先不查
		})
	}
	return
}

// 查找未进行行政区划和业务分组划分，直接在下级跟目录下面的设备
func (c *sCatalog) rootDevQuery(ctx context.Context, rootId string) (devList []*gb.DevItemModel, err error) {
	var chanList []*gb.GbChannelModel
	cols := dao.Channel.Columns()
	mod := dao.Channel.Ctx(ctx)
	//附 录 O
	//! --若上传目录中有此设备的父设备则应填写父设备ID,若无父设备则应填写系统ID;若设
	//备属于某虚拟组织下,则应同时填写虚拟组织ID;各个ID之间用“/”分隔。--
	mod = mod.Where(cols.RootId, rootId).WhereLike(cols.ParentId, "%"+rootId+"%").
		WhereNot(cols.ChannelType, consts.GChannelTypeBSNS) //业务分组的父属性也是rootId（系统ID）
	mod.Scan(&chanList)
	if err != nil {
		return nil, err
	}

	for _, chItem := range chanList {
		//设备没有业务分组字段
		var hsSubItem bool = false
		if chItem.Parental == 1 {
			hsSubItem = true //还有子设备
		}
		devItem := &gb.DevItemModel{
			ID:            chItem.Id,
			RootId:        chItem.RootId,
			ItemID:        chItem.DeviceId,
			ItemType:      consts.DeviceItemType,
			Name:          chItem.Name,
			DevType:       1, //TODO: 细分
			DevHasSubItem: hsSubItem,
		}
		devList = append(devList, devItem)
	}

	return
}

// 目录下面的子设备查询
func (c *sCatalog) CatalogDevItemQuery(ctx context.Context, in *gb.CatalogSubItemInput) (subItemOut *gb.CatalogSubItemOutput, err error) {
	if in.ShowType == consts.RegionCatalogShowType {
		subItemOut, err = c.regionCatalogDevItemQuery(ctx, in)
	} else {
		subItemOut, err = c.bsNsCatalogDevItemQuery(ctx, in)
	}
	return
}

func (c *sCatalog) regionCatalogDevItemQuery(ctx context.Context, in *gb.CatalogSubItemInput) (subItemOut *gb.CatalogSubItemOutput, err error) {
	// 行政区划显示方式
	// 只查询该行政区划的所属设备（所有行政区划都在初始化查询时查完了）
	var chanList []*gb.GbChannelModel
	cols := dao.Channel.Columns()
	modCh := dao.Channel.Ctx(ctx)
	modCh = modCh.Where(cols.RootId, in.RootId).Where(cols.CivilCode, in.CatalogID)
	err = modCh.Scan(&chanList)
	if err != nil {
		return nil, err
	}

	// 查询该行政区划下的所有子区划（包括自己），用于过滤设备
	regionInput := &gb.CatalogInput{
		RootId:   in.RootId,    //所属设备国标ID
		ParentID: in.CatalogID, //这里填充父区划ID，说明是查询子区划
		ShowType: consts.RegionCatalogShowType,
	}
	regionList, err := c.regionQuery(ctx, regionInput)
	if err != nil {
		return nil, err
	}
	subItemOut = &gb.CatalogSubItemOutput{}

	//组织子目录列表
	subItemOut.SubCatList = make([]*gb.CatalogSubModel, 0)
	for _, rItem := range regionList {
		subCatalog := &gb.CatalogSubModel{
			ID:       rItem.ID,
			RootId:   rItem.RootId, //所属设备国标ID
			ItemID:   rItem.ItemID,
			ItemType: consts.CatalogItemType,       //目录类型
			ShowType: consts.RegionCatalogShowType, //行政区划方式
			Name:     rItem.Name,
		}
		subItemOut.SubCatList = append(subItemOut.SubCatList, subCatalog)
	}

	//组织设备列表
	subItemOut.DevItemList = make([]*gb.DevItemModel, 0)
	for _, chItem := range chanList {
		var hsSubItem bool = false
		if chItem.Parental == 1 {
			hsSubItem = true //还有子设备
		}
		devItem := &gb.DevItemModel{
			ID:            chItem.Id,
			RootId:        chItem.RootId,   //通道所属设备国标ID
			ItemID:        chItem.DeviceId, //通道ID
			ItemType:      consts.DeviceItemType,
			Name:          chItem.Name,
			DevType:       1, //TODO: 细分
			DevHasSubItem: hsSubItem,
		}

		subItemOut.DevItemList = append(subItemOut.DevItemList, devItem)
	}

	return
}

func (c *sCatalog) bsNsCatalogDevItemQuery(ctx context.Context, in *gb.CatalogSubItemInput) (subItemOut *gb.CatalogSubItemOutput, err error) {
	// 业务分组显示方式
	var chanList []*gb.GbChannelModel
	cols := dao.Channel.Columns()
	mod := dao.Channel.Ctx(ctx)
	channelType := global.GetChannelType(in.CatalogID)
	subItemOut = &gb.CatalogSubItemOutput{}
	if channelType == consts.GChannelTypeBSNS {
		// 如果父目录是业务分组，则只能查询到关联的虚拟组织（业务分组不挂设备）
		mod = mod.Where(cols.RootId, in.RootId).
			Where(cols.ParentId, ""). //业务分组下面第一层的虚拟组织不填写该项目
			Where(cols.BusinessGroupId, in.CatalogID)
		err = mod.Scan(&chanList)
		if err != nil {
			return nil, err
		}

		for _, chItem := range chanList {
			subCatalog := &gb.CatalogSubModel{
				ID:       chItem.Id,
				RootId:   chItem.RootId,
				ItemID:   chItem.DeviceId,
				ItemType: consts.CatalogItemType,
				ShowType: consts.BSNSCatalogShowType, //业务分组方式
				Name:     chItem.Name,
			}
			subItemOut.SubCatList = append(subItemOut.SubCatList, subCatalog)
		}
	} else if channelType == consts.GChannelTypeVGroup {
		// 如果父目录是虚拟组织，则能查询到虚拟组织下面的虚拟组织和挂载的设备
		// 模糊查询是因为，设备的ParentId可能是组合的，如：【摄像机父设备/虚拟组织】
		mod = mod.Where(cols.RootId, in.RootId).WhereLike(cols.ParentId, "%"+in.CatalogID+"%")
		err = mod.Scan(&chanList)
		if err != nil {
			return nil, err
		}

		for _, chItem := range chanList {
			if chItem.BusinessGroupId == "" {
				//设备没有业务分组字段
				var hsSubItem bool = false
				if chItem.Parental == 1 {
					hsSubItem = true //还有子设备
				}
				devItem := &gb.DevItemModel{
					ID:            chItem.Id,
					RootId:        chItem.RootId,
					ItemID:        chItem.DeviceId,
					ItemType:      consts.DeviceItemType,
					Name:          chItem.Name,
					DevType:       1, //TODO: 细分
					DevHasSubItem: hsSubItem,
				}
				subItemOut.DevItemList = append(subItemOut.DevItemList, devItem)
			} else {
				//有业务分组字段的是目录
				subCatalog := &gb.CatalogSubModel{
					ID:       chItem.Id,
					RootId:   chItem.RootId,
					ItemID:   chItem.DeviceId,
					ItemType: consts.CatalogItemType,
					ShowType: consts.BSNSCatalogShowType, //业务分组方式
					Name:     chItem.Name,
				}
				subItemOut.SubCatList = append(subItemOut.SubCatList, subCatalog)
			}
		}
	} else {
		err = gerror.New("Unexpected type CatalogID")
	}
	return
}

// 设备的子设备查询
func (c *sCatalog) DevSubItemQuery(ctx context.Context, in *gb.DevSubItemInput) (devList []*gb.DevItemModel, err error) {
	var chanList []*gb.GbChannelModel
	cols := dao.Channel.Columns()
	mod := dao.Channel.Ctx(ctx)
	//附 录 O
	//! --若上传目录中有此设备的父设备则应填写父设备ID,若无父设备则应填写系统ID;若设
	//备属于某虚拟组织下,则应同时填写虚拟组织ID;各个ID之间用“/”分隔。--
	mod = mod.Where(cols.RootId, in.RootId).WhereLike(cols.ParentId, "%"+in.DevID+"%")
	mod.Scan(&chanList)
	if err != nil {
		return nil, err
	}

	for _, chItem := range chanList {
		//设备没有业务分组字段
		var hsSubItem bool = false
		if chItem.Parental == 1 {
			hsSubItem = true //还有子设备
		}
		devItem := &gb.DevItemModel{
			ID:            chItem.Id,
			RootId:        chItem.RootId,
			ItemID:        chItem.DeviceId,
			ItemType:      consts.DeviceItemType,
			Name:          chItem.Name,
			DevType:       1, //TODO: 细分
			DevHasSubItem: hsSubItem,
		}
		devList = append(devList, devItem)
	}

	return
}
