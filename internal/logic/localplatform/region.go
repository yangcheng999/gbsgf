// @Copyright  Copyright (c) 2025 YC
// @Author  YC <411249048@qq.com>
// @License MIT
package localplatform

import (
	"context"
	"fmt"
	"gbsgf/internal/dao"
	"gbsgf/internal/library/gbregion"
	"gbsgf/internal/model/entity"
	"gbsgf/internal/model/gb"
	"gbsgf/internal/service"
	"sort"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
)

type (
	sPlatRegion struct{}
)

func init() {
	service.RegisterPlatRegion(NewPlatRegion())
}

func NewPlatRegion() service.IPlatRegion {
	return &sPlatRegion{}
}

// QueryPlatRegion 查询行政区划信息（包含子区划）
func (s *sPlatRegion) QueryPlatRegion(ctx context.Context, in *gb.PlatRegionReqInput) (out *gb.PlatRegionOutput, err error) {
	cols := dao.PlatRegion.Columns()
	chCols := dao.PlatChannel.Columns()
	casChCols := dao.CascadedPlatformCh.Columns()
	out = &gb.PlatRegionOutput{
		RegionList: make([]*entity.PlatRegion, 0),
	}

	// 查询当前父级下的所有子区划
	var regionList []*entity.PlatRegion

	err = dao.PlatRegion.Ctx(ctx).
		Where(cols.ParentId, in.ParentID).
		Order(cols.SortIdx + " asc").
		Scan(&regionList)
	if err != nil {
		return nil, gerror.New("查询子行政区划失败")
	}
	out.RegionList = regionList
	if in.CasPlatID > 0 {
		var devListWithShare []*gb.PlatChannelWithSharedStatus
		sqlSelectFields := fmt.Sprintf(`%s.*,
  %s.id as link_id,
  %s.cas_plat_id,
  CASE 
    WHEN %s.plat_chan_id IS NOT NULL THEN TRUE 
    ELSE FALSE 
  END AS is_shared`,
			dao.PlatChannel.Table(),
			dao.CascadedPlatformCh.Table(),
			dao.CascadedPlatformCh.Table(),
			dao.CascadedPlatformCh.Table(),
		)
		err = dao.PlatChannel.Ctx(ctx).LeftJoinOnFields(dao.CascadedPlatformCh.Table(),
			chCols.Id, "=", casChCols.PlatChanId).Fields(sqlSelectFields).
			Where(chCols.RegionId, in.ParentID).
			Order(chCols.SortIdx + " asc").Scan(&devListWithShare)
		if err != nil {
			return nil, gerror.New("查询行政区划挂载设备失败")
		}
		out.DevListWithShare = devListWithShare
	} else {
		var devList []*entity.PlatChannel
		err = dao.PlatChannel.Ctx(ctx).
			Where(chCols.RegionId, in.ParentID).
			Order(chCols.SortIdx + " asc").
			Scan(&devList)
		if err != nil {
			return nil, gerror.New("查询行政区划挂载设备失败")
		}

		out.DevList = devList
	}

	return out, nil
}

// AddPlatRegion 新增行政区划
func (s *sPlatRegion) AddPlatRegion(ctx context.Context, in *gb.PlatRegionAddInput) (model *gb.PlatRegionModel, err error) {
	var lastId int64
	cols := dao.PlatRegion.Columns()

	exist, err := dao.PlatRegion.Ctx(ctx).Where(cols.Code, in.Code).Exist()
	if exist {
		return nil, gerror.New("区划编码已存在")
	}

	data := g.Map{
		cols.Name:     in.Name,
		cols.ParentId: in.ParentId,
		cols.Code:     in.Code,
		cols.SortIdx:  in.SortIdx,
	}
	lastId, err = dao.PlatRegion.Ctx(ctx).InsertAndGetId(data)
	if err != nil {
		return nil, gerror.New("新增行政区划失败")
	}

	// 查询新增后的完整信息
	var region entity.PlatRegion
	err = dao.PlatRegion.Ctx(ctx).
		Where(cols.Id, lastId).
		Scan(&region)
	if err != nil {
		return nil, gerror.New("获取行政区划详情失败")
	}

	model = &gb.PlatRegionModel{
		PlatRegion: &region,
	}
	return model, nil
}

// DeletePlatRegion 删除行政区划
func (s *sPlatRegion) DeletePlatRegion(ctx context.Context, in *gb.PlatRegionDeleteInput) (err error) {
	// 检查是否有子区划
	var exist bool = true
	cols := dao.PlatRegion.Columns()
	chCols := dao.PlatChannel.Columns()
	count, err := dao.PlatRegion.Ctx(ctx).
		Where(cols.ParentId, in.Id).
		Count()
	if err != nil {
		return gerror.New("查询子区划数量失败")
	}
	if count > 0 {
		return gerror.New("请先删除子行政区划")
	}

	exist, _ = dao.PlatChannel.Ctx(ctx).Where(chCols.RegionId, in.Id).Exist()
	if exist {
		return gerror.New("请先删除关联的子通道")
	}

	// 执行删除
	_, err = dao.PlatRegion.Ctx(ctx).
		Where(cols.Id, in.Id).
		Delete()
	if err != nil {
		return gerror.New("删除行政区划失败")
	}

	return nil
}

func (c *sPlatRegion) ConfList(ctx context.Context, in *gb.ConfSubRegionReqInput) (list []*gb.ConfRegionModel, err error) {
	util := gbregion.GetCivilCodeUtil()
	childArray := util.GetAllChild(in.ParentID)
	list = make([]*gb.ConfRegionModel, 0)
	for _, item := range childArray {
		list = append(list, &gb.ConfRegionModel{
			Code:       item.Code,
			Name:       item.Name,
			ParentCode: item.ParentCode,
		})
	}
	sort.Slice(list, func(i, j int) bool {
		return list[i].Code < list[j].Code
	})
	return
}
