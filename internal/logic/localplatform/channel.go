// @Copyright  Copyright (c) 2025 YC
// @Author  YC <411249048@qq.com>
// @License MIT
package localplatform

import (
	"context"
	"gbsgf/internal/consts"
	"gbsgf/internal/dao"
	"gbsgf/internal/model/do"
	"gbsgf/internal/model/entity"
	"gbsgf/internal/model/gb"
	"gbsgf/internal/service"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
)

type (
	sPlatChannel struct{}
)

func init() {
	service.RegisterPlatChannel(NewPlatChannel())
}

func NewPlatChannel() service.IPlatChannel {
	return &sPlatChannel{}
}

func (s *sPlatChannel) BindGroup(ctx context.Context, in *gb.PlatChannelBindGroupInput) (model *gb.PlatChannelModel, err error) {
	platChCols := dao.PlatChannel.Columns()
	chCols := dao.Channel.Columns()
	groupCols := dao.PlatGroup.Columns()
	platCh := do.PlatChannel{}
	ch := entity.Channel{}
	//业务分组类型不能绑定通道
	var pGroup *entity.PlatGroup
	err = dao.PlatGroup.Ctx(ctx).Where(groupCols.Id, in.GroupID).Scan(&pGroup)
	if err != nil {
		return
	}
	if pGroup.GroupType == consts.BSNSGroupType {
		return nil, gerror.New("顶层业务分组不能绑定通道")
	}
	//查找ChannelID的记录是否存在
	chMod := dao.PlatChannel.Ctx(ctx).Where(platChCols.ChannelId, in.ChannelID)
	err = chMod.Scan(&platCh)
	if err != nil {
		//不存在的话，将channel的数据查出来，赋值分别赋值给结构体
		err = dao.Channel.Ctx(ctx).Where(chCols.Id, in.ChannelID).Scan(&ch)
		if err == nil {
			platCh = do.PlatChannel{
				// 关联通道ID（核心关联字段）
				ChannelId: in.ChannelID,
				// 自定义字段映射：Channel.XXX → PlatChannel.CustomXXX
				CustomDeviceId:     ch.DeviceId,
				CustomName:         ch.Name,
				CustomManufacturer: ch.Manufacturer,
				CustomModel:        ch.Model,
				CustomOwner:        ch.Owner,
				CustomCivilCode:    "", //这个要Region那边填充
				CustomBlock:        ch.Block,
				CustomAddress:      ch.Address,
				CustomParental:     ch.Parental,
				CustomParentId:     pGroup.Code, //这个要在本级规划填充
				CustomSafetyWay:    ch.SafetyWay,
				CustomRegisterWay:  ch.RegisterWay,
				CustomSecrecy:      ch.Secrecy,
				CustomStatus:       ch.Status,
				CustomLongitude:    ch.Longitude,
				CustomLatitude:     ch.Latitude,
				CustomPtzType:      ch.PtzType,
				GroupId:            in.GroupID, //设置分组信息
				SortIdx:            0,
			}

			//插入DB新纪录
			_, err = dao.PlatChannel.Ctx(ctx).Data(platCh).Insert()
		}
	} else {
		//已经存在的话，直接更新改记录的regionId字段
		updData := g.Map{
			platChCols.GroupId:        in.GroupID,
			platChCols.CustomParentId: pGroup.Code,
		}
		_, err = chMod.Data(updData).Update()
	}

	return
}

func (s *sPlatChannel) BindRegion(ctx context.Context, in *gb.PlatChannelBindRegionInput) (model *gb.PlatChannelModel, err error) {
	platChCols := dao.PlatChannel.Columns()
	chCols := dao.Channel.Columns()
	regionCols := dao.PlatRegion.Columns()
	platCh := do.PlatChannel{}
	ch := entity.Channel{}
	//查找ChannelID的记录是否存在
	var region *entity.PlatRegion
	err = dao.PlatRegion.Ctx(ctx).Where(regionCols.Id, in.RegionID).Scan(&region)
	if err != nil {
		return
	}
	chMod := dao.PlatChannel.Ctx(ctx).Where(platChCols.ChannelId, in.ChannelID)
	err = chMod.Scan(&platCh)
	if err != nil {
		//不存在的话，将channel的数据查出来，赋值分别赋值给结构体
		err = dao.Channel.Ctx(ctx).Where(chCols.Id, in.ChannelID).Scan(&ch)
		if err == nil {
			platCh = do.PlatChannel{
				// 关联通道ID（核心关联字段）
				ChannelId: in.ChannelID,
				// 自定义字段映射：Channel.XXX → PlatChannel.CustomXXX
				CustomDeviceId:     ch.DeviceId,
				CustomName:         ch.Name,
				CustomManufacturer: ch.Manufacturer,
				CustomModel:        ch.Model,
				CustomOwner:        ch.Owner,
				CustomCivilCode:    region.Code, //本级规划
				CustomBlock:        ch.Block,
				CustomAddress:      ch.Address,
				CustomParental:     ch.Parental,
				CustomParentId:     "", //这个要在Group那边填充
				CustomSafetyWay:    ch.SafetyWay,
				CustomRegisterWay:  ch.RegisterWay,
				CustomSecrecy:      ch.Secrecy,
				CustomStatus:       ch.Status,
				CustomLongitude:    ch.Longitude,
				CustomLatitude:     ch.Latitude,
				CustomPtzType:      ch.PtzType,
				RegionId:           in.RegionID, //将regionId赋值给结构体
				SortIdx:            0,
			}

			//插入DB新纪录
			_, err = dao.PlatChannel.Ctx(ctx).Data(platCh).Insert()
		}
	} else {
		//已经存在的话，直接更新改记录的regionId字段
		updData := g.Map{
			platChCols.RegionId:        in.RegionID,
			platChCols.CustomCivilCode: region.Code,
		}
		_, err = chMod.Data(updData).Update()
	}

	return
}

func (s *sPlatChannel) UnBindRegion(ctx context.Context, in *gb.PlatChannelUnbindInput) (err error) {
	platChCols := dao.PlatChannel.Columns()
	updData := g.Map{
		platChCols.RegionId:        nil,
		platChCols.CustomCivilCode: "",
	}
	_, err = dao.PlatChannel.Ctx(ctx).Where(platChCols.Id, in.Id).Data(updData).Update()
	return
}

func (s *sPlatChannel) UnBindGroup(ctx context.Context, in *gb.PlatChannelUnbindInput) (err error) {
	platChCols := dao.PlatChannel.Columns()
	updData := g.Map{
		platChCols.GroupId:        nil,
		platChCols.CustomParentId: "",
	}
	_, err = dao.PlatChannel.Ctx(ctx).Where(platChCols.Id, in.Id).Data(updData).Update()
	return
}

// DeletePlatChannel 删除自定义通道
func (s *sPlatChannel) DeletePlatChannel(ctx context.Context, in *gb.PlatChannelDeleteInput) (err error) {
	// 执行删除
	err = g.DB().Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		//要保持数据一致性，所以用事务
		var terr error
		pChCols := dao.PlatChannel.Columns()
		casChCols := dao.CascadedPlatformCh.Columns()

		//删除本级关联规划通道
		_, terr = tx.Model(dao.PlatChannel.Table()).Ctx(ctx).Where(pChCols.Id, in.Id).Delete()
		if terr != nil {
			g.Log().Error(ctx, "Delete PlatChannel fail. Id = ", in.Id)
			return terr
		}

		_, terr = tx.Model(dao.CascadedPlatformCh.Table()).Ctx(ctx).Where(casChCols.PlatChanId, in.Id).Delete()
		if terr != nil {
			g.Log().Error(ctx, "Delete CascadedPlatformCh fail. PlatChanId = ", in.Id)
			return terr
		}

		//TODO：向订阅的上级报告通道删除信息

		//删除sip协议栈内缓存设备数据
		return terr
	})
	return
}
