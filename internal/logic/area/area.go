// @Copyright  Copyright (c) 2025 YC
// @Author  YC <411249048@qq.com>
// @License MIT
package area

import (
	"context"
	"gbsgf/internal/dao"
	"gbsgf/internal/model/entity"
	"gbsgf/internal/model/gb"
	"gbsgf/internal/service"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
)

type (
	sArea struct{}
)

func init() {
	service.RegisterArea(NewArea())
}

func NewArea() service.IArea {
	return &sArea{}
}

// Area 查询区域信息（包含自区域和子设备）
func (s *sArea) QueryArea(ctx context.Context, in *gb.AreaReqInput) (out *gb.AreaOutput, err error) {
	out = &gb.AreaOutput{
		AreaList: make([]*entity.Area, 0),
		DevList:  make([]*entity.Device, 0),
	}

	// 查询区域
	var areaList []*entity.Area
	err = dao.Area.Ctx(ctx).Where("parent_id", in.ParentID).Order("sort_idx asc").Scan(&areaList)
	if err != nil {
		return
	}
	out.AreaList = areaList

	// 查询设备
	var devList []*entity.Device
	err = dao.Device.Ctx(ctx).Where("area_id", in.ParentID).Order("id asc").Scan(&devList)
	if err != nil {
		return
	}
	out.DevList = devList

	return
}

// Edit 修改/新增区域
func (s *sArea) Edit(ctx context.Context, in *gb.AreaEditInput) (model *gb.AreaModel, err error) {
	var (
		lastId int64
	)
	data := g.Map{
		"name":      in.Name,
		"parent_id": in.ParentId,
		"sort_idx":  in.SortIdx,
	}

	if in.ID > 0 {
		// 修改
		_, err = dao.Area.Ctx(ctx).Where("id", in.ID).Update(data)
		if err != nil {
			return
		}
		lastId = int64(in.ID)
	} else {
		// 新增
		lastId, err = dao.Area.Ctx(ctx).InsertAndGetId(data)
		if err != nil {
			return
		}
	}

	// 返回结果
	model = &gb.AreaModel{
		Area: &entity.Area{
			Id:       lastId,
			Name:     in.Name,
			ParentId: in.ParentId,
			SortIdx:  in.SortIdx,
		},
	}
	return
}

// 删除区域
func (s *sArea) Delete(ctx context.Context, in *gb.AreaDeleteInput) (err error) {
	// 先判断是否有子区域
	count, err := dao.Area.Ctx(ctx).Where("parent_id", in.Id).Count()
	if err != nil {
		return
	}
	if count > 0 {
		err = gerror.New("请先删除子区域")
		return
	}

	// 判断是否有设备
	count, err = dao.Device.Ctx(ctx).Where("area_id", in.Id).Count()
	if err != nil {
		return
	}
	if count > 0 {
		err = gerror.New("请先删除区域下的设备")
		return
	}

	// 删除区域
	_, err = dao.Area.Ctx(ctx).Where("id", in.Id).Delete()
	if err != nil {
		return
	}

	return
}
