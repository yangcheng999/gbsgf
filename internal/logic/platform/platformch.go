package platform

import (
	"context"
	"fmt"
	"gbsgf/internal/consts"
	"gbsgf/internal/dao"
	"gbsgf/internal/model/entity"
	"gbsgf/internal/model/gb"
	"gbsgf/internal/service"
	"sort"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/text/gstr"
)

type (
	sPlatformCh struct{}
)

func init() {
	service.RegisterPlatformCh(NewPlatformCh())
}

func NewPlatformCh() service.IPlatformCh {
	return &sPlatformCh{}
}

// 新增
func (s *sPlatformCh) Add(ctx context.Context, in *gb.GbCascadedPlatformChAddInput) (out *gb.GbPlatformChModel, err error) {
	var (
		lastId int64
		exist  bool
	)
	cols := dao.CascadedPlatformCh.Columns()
	data := g.Map{
		cols.CasPlatId:  in.CasPlatId,
		cols.PlatChanId: in.PlatChanId,
	}
	exist, _ = dao.CascadedPlatformCh.Ctx(ctx).
		Where(cols.CasPlatId, in.CasPlatId).
		Where(cols.PlatChanId, in.PlatChanId).Exist()
	if exist {
		err = gerror.New("已共享")
		return
	}
	// 新增
	lastId, err = dao.CascadedPlatformCh.Ctx(ctx).InsertAndGetId(data)
	if err != nil {
		return
	}

	// 返回结果
	out = &gb.GbPlatformChModel{
		CascadedPlatformCh: &entity.CascadedPlatformCh{
			Id:         lastId,
			CasPlatId:  in.CasPlatId,
			PlatChanId: in.PlatChanId,
		},
	}
	return
}

func (c *sPlatformCh) List(ctx context.Context, in *gb.ListPlatformChInput) (list []*gb.GbPlatformChModel, totalCount int, err error) {
	return
}

func (s *sPlatformCh) Delete(ctx context.Context, in *gb.GbPlatformChDeleteInput) (err error) {
	_, err = dao.CascadedPlatformCh.Ctx(ctx).Where("id", in.Id).Delete()
	if err != nil {
		return
	}

	return
}

func (c *sPlatformCh) GetOneByReportChannelId(ctx context.Context, platId uint64, reportChannel string) (out *gb.GbPlatformLinkedChModel, err error) {
	//先查找plat_channel
	cols := dao.CascadedPlatformCh.Columns()
	pChCols := dao.PlatChannel.Columns()
	chCols := dao.Channel.Columns()
	casTable := dao.CascadedPlatformCh.Table()
	pchTable := dao.PlatChannel.Table()

	innerJoinCondition := fmt.Sprintf("%s.%s=%s.%s",
		casTable,
		cols.PlatChanId,
		pchTable,
		pChCols.Id)
	fileds := fmt.Sprintf("%s.%s,%s.*",
		casTable,
		cols.CasPlatId,
		pchTable)

	var platCh []*entity.PlatChannel
	//如果不加pchTable+"."，会默认加上主表CascadedPlatformCh前缀
	err = dao.CascadedPlatformCh.Ctx(ctx).
		InnerJoin(pchTable, innerJoinCondition).
		Fields(fileds).
		Where(cols.CasPlatId, platId).
		Where(pchTable+"."+pChCols.CustomDeviceId, reportChannel).
		Scan(&platCh)

	if err != nil {
		g.Log().Error(ctx, "GetOneByReportChannelId err:%v", err)
		return
	}
	if len(platCh) == 0 {
		g.Log().Error(ctx, "GetOneByReportChannelId data not exist, platId=%d, reportChannel=%s",
			platId, reportChannel)
		return
	}
	if len(platCh) > 1 {
		g.Log().Warning(ctx, "GetOneByReportChannelId multiple pieces of data, platId=%d, reportChannel=%s",
			platId, reportChannel)
	}

	var ch *entity.Channel
	//通道查出的通道ID查下级设备和通道信息
	err = dao.Channel.Ctx(ctx).Where(chCols.Id, platCh[0].ChannelId).Scan(&ch)
	if err != nil {
		g.Log().Error(ctx, "GetOneByReportChannelId ChannelId:%s err:%v ", platCh[0].ChannelId, err)
		return
	}

	out = &gb.GbPlatformLinkedChModel{
		LinkedRootId:   ch.RootId,
		LinkedDeviceId: ch.DeviceId,
	}
	return
}

func (c *sPlatformCh) GetReportInfoByPlatID(ctx context.Context, platId uint64) (chList []*entity.PlatChannel,
	grpList []*gb.PlatGroupReportModel,
	regionList []*entity.PlatRegion,
	err error) {
	chCols := dao.PlatChannel.Columns()
	casChCols := dao.CascadedPlatformCh.Columns()
	//查找出平台共享的所有通道
	var chTempList []*entity.PlatChannel
	sqlSelectFields := fmt.Sprintf("%s.*, %s.%s ",
		dao.PlatChannel.Table(),
		dao.CascadedPlatformCh.Table(),
		casChCols.CasPlatId)
	err = dao.CascadedPlatformCh.Ctx(ctx).InnerJoinOnFields(dao.PlatChannel.Table(),
		casChCols.PlatChanId, "=", chCols.Id).Fields(sqlSelectFields).
		Where(casChCols.CasPlatId, platId).
		Order(chCols.SortIdx + " asc").Scan(&chTempList)
	if err != nil {
		return
	}

	//获取所有相关的区划和分组ID
	regionIds := make(map[int]struct{})
	groupIds := make(map[int]struct{})
	for _, v := range chTempList {
		if v.RegionId > 0 {
			regionIds[v.RegionId] = struct{}{} //空结构体
		}
		if v.GroupId > 0 {
			groupIds[v.GroupId] = struct{}{}
		}
	}

	//用于记录所有已经处理过的区域和分组ID，防止重复查询
	handlededRegionIds := make(map[int]struct{})
	handledGroupIds := make(map[int]struct{})

	//用于记录所有的相关连的区域和分组
	linkedRegion := make(map[string]*entity.PlatRegion)
	linkedGroup := make(map[string]*gb.PlatGroupReportModel)

	for key, _ := range regionIds {
		getRegionWithParents(ctx, key, handlededRegionIds, linkedRegion)
	}

	for key, _ := range groupIds {
		getGroupWithParents(ctx, key, handledGroupIds, linkedGroup)
	}

	//map转列表，并排序
	grpList = make([]*gb.PlatGroupReportModel, 0)
	if len(linkedGroup) > 1 {
		for _, group := range linkedGroup {
			grpList = append(grpList, group)
		}
		sort.Slice(grpList, func(i, j int) bool {
			return grpList[i].Code < grpList[j].Code // 按 Code 字符串字典序升序
		})
	}

	//map转列表，并排序
	regionList = make([]*entity.PlatRegion, 0)
	if len(linkedRegion) > 1 {
		for _, region := range linkedRegion {
			regionList = append(regionList, region)
		}
		sort.Slice(regionList, func(i, j int) bool {
			return regionList[i].Code < regionList[j].Code // 按 Code 字符串字典序升序
		})
	}

	return chTempList, grpList, regionList, err
}

func getRegionWithParents(ctx context.Context, id int, hdlIds map[int]struct{}, lkRegion map[string]*entity.PlatRegion) {
	var err error
	_, exists := hdlIds[id]
	if exists {
		//这个groupId已经处理过了
		return
	}
	hdlIds[id] = struct{}{} //记录处理

	var region *entity.PlatRegion
	// 查询当前分组
	err = dao.PlatRegion.Ctx(ctx).Where(dao.PlatRegion.Columns().Id, id).Scan(&region)
	if err != nil {
		g.Log().Error(ctx, "getRegionWithParents err = %v", err)
		return
	}
	if region == nil {
		g.Log().Error(ctx, "region == nil id = %d", id)
		return
	}
	// 存入Map（code为键）
	lkRegion[region.Code] = region

	// 若有父节点且未查询过，继续递归
	if region.ParentId != -1 && region.ParentId != 0 {
		// 检查父节点是否已在Map中，避免重复查询
		getRegionWithParents(ctx, region.ParentId, hdlIds, lkRegion)
	}
	return
}

func getGroupWithParents(ctx context.Context, id int, hdlIds map[int]struct{}, lkGroup map[string]*gb.PlatGroupReportModel) {
	// 查询当前分组
	var err error
	_, exists := hdlIds[id]
	if exists {
		//这个groupId已经处理过了
		return
	}
	hdlIds[id] = struct{}{} //记录处理

	g1Cols := dao.PlatGroup.Columns()
	g2Cols := dao.PlatGroup.Columns()
	g3Cols := dao.PlatGroup.Columns()

	var groupReport *gb.PlatGroupReportModel
	var group *entity.PlatGroup
	err = dao.PlatGroup.Ctx(ctx).Where(g1Cols.Id, id).Scan(&group)
	if err != nil {
		g.Log().Error(ctx, "getGroupWithParents 0 err = %v", err)
		return
	}
	if group.GroupType == consts.BSNSGroupType {
		//业务分组是最顶层，不能联合查询（BusinessGroupId为-1）
		groupReport = &gb.PlatGroupReportModel{
			PlatGroup: *group,
			//其余字段用不着
		}
	} else {
		// 查询当前分组
		innerJoinCondition1 := fmt.Sprintf("%s.%s=%s.%s",
			"g1",
			g1Cols.ParentId,
			"g2",
			g2Cols.Id)
		innerJoinCondition2 := fmt.Sprintf("%s.%s=%s.%s",
			"g1",
			g1Cols.BusinessGroupId,
			"g3",
			g3Cols.Id)

		sqlSelectFields := fmt.Sprintf(`%s.*, %s.%s as parent_code, %s.%s as parent_type,
  %s.%s as business_group_code `,
			"g1",
			"g2", g2Cols.Code,
			"g2", g2Cols.GroupType,
			"g3", g3Cols.Code)

		err = dao.PlatGroup.Ctx(ctx).As("g1").
			InnerJoin(gstr.Join([]string{dao.PlatGroup.Table(), "g2"}, " "), innerJoinCondition1).
			InnerJoin(gstr.Join([]string{dao.PlatGroup.Table(), "g3"}, " "), innerJoinCondition2).
			Fields(sqlSelectFields).
			Where("g1."+g1Cols.Id, id).
			Scan(&groupReport) //取指针地址，这样在内部直接赋予内存空间

		if err != nil {
			g.Log().Error(ctx, "getGroupWithParents 1 err = %v", err)
			return
		}
		if groupReport == nil {
			g.Log().Error(ctx, "groupReport == nil id = %d", id)
			return
		}
	}

	// 存入Map（code为键）
	lkGroup[groupReport.Code] = groupReport

	// 若有父节点且未查询过，继续递归
	if groupReport.ParentId != -1 && groupReport.ParentId != 0 {
		// 检查父节点是否已在Map中，避免重复查询
		getGroupWithParents(ctx, groupReport.ParentId, hdlIds, lkGroup)
	}
}
