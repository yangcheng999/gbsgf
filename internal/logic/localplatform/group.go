// @Copyright  Copyright (c) 2025 YC
// @Author  YC <411249048@qq.com>
// @License MIT
package localplatform

import (
	"context"
	"fmt"
	"gbsgf/internal/consts"
	"gbsgf/internal/dao"
	"gbsgf/internal/global"
	"gbsgf/internal/model/entity"
	"gbsgf/internal/model/gb"
	"gbsgf/internal/service"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
)

type (
	sPlatGroup struct{}
)

func init() {
	service.RegisterPlatGroup(NewPlatGroup())
}

func NewPlatGroup() service.IPlatGroup {
	return &sPlatGroup{}
}

// QueryPlatGroup 查询业务分组信息（包含子分组）
func (s *sPlatGroup) QueryPlatGroup(ctx context.Context, in *gb.PlatGroupReqInput) (out *gb.PlatGroupOutput, err error) {
	cols := dao.PlatRegion.Columns()
	chCols := dao.PlatChannel.Columns()
	casChCols := dao.CascadedPlatformCh.Columns()
	out = &gb.PlatGroupOutput{
		GroupList: make([]*entity.PlatGroup, 0),
	}

	// 查询当前父级下的所有子分组
	var groupList []*entity.PlatGroup
	var devList []*entity.PlatChannel
	err = dao.PlatGroup.Ctx(ctx).
		Where(cols.ParentId, in.ParentID).
		Order(cols.SortIdx + " asc").
		Scan(&groupList)
	if err != nil {
		return nil, gerror.New("查询业务分组失败")
	}
	out.GroupList = groupList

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
		dao.PlatChannel.Ctx(ctx).LeftJoinOnFields(dao.CascadedPlatformCh.Table(),
			chCols.Id, "=", casChCols.PlatChanId).Fields(sqlSelectFields).
			Where(chCols.GroupId, in.ParentID).
			Order(chCols.SortIdx + " asc").Scan(&devListWithShare)
		if err != nil {
			return nil, gerror.New("查询分组挂载设备失败")
		}
		out.DevListWithShare = devListWithShare
	} else {
		err = dao.PlatChannel.Ctx(ctx).
			Where(chCols.GroupId, in.ParentID).
			Order(chCols.SortIdx + " asc").
			Scan(&devList)
		if err != nil {
			return nil, gerror.New("查询分组挂载设备失败")
		}

		out.DevList = devList
	}

	return out, nil
}

// EditPlatGroup 新增业务分组
func (s *sPlatGroup) AddPlatGroup(ctx context.Context, in *gb.PlatGroupAddInput) (model *gb.PlatGroupModel, err error) {
	var lastId int64
	var businessGroupId int
	cols := dao.PlatGroup.Columns()

	exist, err := dao.PlatGroup.Ctx(ctx).Where(cols.Code, in.Code).Exist()
	if exist {
		err = gerror.New("编码已存在")
		return
	}

	if len(in.Code) != 20 {
		err = gerror.New("长度必须为20")
		return
	}

	chType := global.GetChannelType(in.Code)
	grpType := consts.BSNSGroupType //节点默认类型
	businessGroupId = -1

	if in.ParentId == -1 {
		//检查ParentId是否为-1，是-1为顶层分组，必须是215业务分组
		if chType != consts.GChannelTypeBSNS {
			err = gerror.New("顶层必须是业务分组类型")
			return
		}
		grpType = consts.BSNSGroupType
	} else {
		//非顶层必须是216虚拟组织
		if chType != consts.GChannelTypeVGroup {
			err = gerror.New("业务分组下面必须是虚拟组织类型")
			return
		}
		grpType = consts.BSNSVOrgType //虚拟组织
		//查处父节点的详细信息
		pGroup := entity.PlatGroup{}
		dao.PlatGroup.Ctx(ctx).Where(cols.Id, in.ParentId).Scan(&pGroup)
		if pGroup.GroupType == consts.BSNSGroupType {
			//父节点就是业务分组
			businessGroupId = in.ParentId
		} else {
			//虚拟分组的话，子节点业务分组信息相同
			businessGroupId = pGroup.BusinessGroupId
		}
	}

	data := g.Map{
		cols.Name:            in.Name,
		cols.ParentId:        in.ParentId,
		cols.Code:            in.Code,
		cols.SortIdx:         in.SortIdx,
		cols.GroupType:       grpType,
		cols.BusinessGroupId: businessGroupId,
	}

	lastId, err = dao.PlatGroup.Ctx(ctx).InsertAndGetId(data)
	if err != nil {
		return
	}

	// 查询新增/修改后的完整信息
	var group entity.PlatGroup
	err = dao.PlatGroup.Ctx(ctx).
		Where(cols.Id, lastId).
		Scan(&group)
	if err != nil {
		return
	}

	model = &gb.PlatGroupModel{
		PlatGroup: &group,
	}
	return model, nil
}

// DeletePlatGroup 删除业务分组
func (s *sPlatGroup) DeletePlatGroup(ctx context.Context, in *gb.PlatGroupDeleteInput) (err error) {
	// 检查是否有子分组
	var exist bool = true
	cols := dao.PlatGroup.Columns()
	chCols := dao.PlatChannel.Columns()
	count, err := dao.PlatGroup.Ctx(ctx).
		Where(cols.ParentId, in.Id).
		Count()
	if err != nil {
		return gerror.New("查询子分组数量失败")
	}
	if count > 0 {
		return gerror.New("请先删除子业务分组")
	}

	// 检查是否有设备关联当前分组
	exist, _ = dao.PlatChannel.Ctx(ctx).Where(chCols.GroupId, in.Id).Exist()
	if exist {
		return gerror.New("请先删除关联的子通道")
	}

	// 执行删除
	_, err = dao.PlatGroup.Ctx(ctx).
		Where(cols.Id, in.Id).
		Delete()
	if err != nil {
		return gerror.New("删除业务分组失败")
	}

	return nil
}
