// @Copyright  Copyright (c) 2025 YC
// @Author  YC <411249048@qq.com>
// @License MIT
package device

import (
	"context"
	"gbsgf/internal/consts"
	"gbsgf/internal/dao"
	"gbsgf/internal/global"
	"gbsgf/internal/model/do"
	"gbsgf/internal/model/entity"
	"gbsgf/internal/model/gb"
	"gbsgf/internal/service"
	"gbsgf/utility/gbs"
	"strings"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
	"github.com/jinzhu/copier"
)

type (
	sDevice struct{}
)

func init() {
	service.RegisterDevice(NewDevice())
}

func NewDevice() service.IDevice {
	return &sDevice{}
}

// 修改/新增
func (s *sDevice) Edit(ctx context.Context, in *gb.GbDeviceEditInput) (err error) {
	cols := dao.Device.Columns()
	if in.DeviceID == "" {
		err = gerror.New("国标ID不能为空")
		return
	}

	var dstdevice do.Device
	err = copier.Copy(&dstdevice, in)
	if err != nil {
		return err
	}
	dstdevice.UpdateTime = gtime.Now().Format("Y-m-d H:i:s")

	// 修改
	if in.ID > 0 {
		_, err = dao.Device.Ctx(ctx).Where(cols.Id, in.ID).Data(dstdevice).Update()
		return
	}

	exist, _ := dao.Device.Ctx(ctx).Where(cols.DeviceId, in.DeviceID).Exist()
	if exist {
		err = gerror.New("国标ID已存在")
		return
	}

	// 新增
	dstdevice.CreateTime = gtime.Now().Format("Y-m-d H:i:s")
	_, err = dao.Device.Ctx(ctx).Data(dstdevice).Insert()

	if err == nil {
		gbs.Instance().AddDevice(in.DeviceID)
	}
	return
}

// 通过国标ID查询设备
func (c *sDevice) GetOneByGbID(ctx context.Context, gbID string) (out *gb.GbDeviceModel, err error) {
	var device entity.Device
	cols := dao.Device.Columns()
	err = dao.Device.Ctx(ctx).Where(cols.DeviceId, gbID).Scan(&device)
	if err != nil {
		return out, err
	}

	out = &gb.GbDeviceModel{}
	out.Device = &device
	return out, nil
}

// 国标设备注册时候信息的更新
func (c *sDevice) UpdateGBRegisterInfo(ctx context.Context, in *gb.GbDeviceRegisterInput) (err error) {
	//先查出设备信息
	dev, err := c.GetOneByGbID(ctx, in.DeviceID)
	if err != nil {
		return err
	}

	var updmap = make(g.Map)

	//注册阶段仅更新IP和端口，如果IP和端口已经存在，则不做更新
	if strings.TrimSpace(dev.Ip) != "" {
		updmap[dao.Device.Columns().Ip] = in.Ip
	}
	if dev.Port != 0 {
		updmap[dao.Device.Columns().Port] = in.Port
	}

	_, err = dao.Device.Ctx(ctx).Where(dao.Device.Columns().DeviceId, in.DeviceID).
		Data(updmap).Update()

	return err
}

// 国标设备信息查询时候信息的更新
func (c *sDevice) UpdateGBDeviceInfo(ctx context.Context, in *gb.GbDeviceDeviceInfoInput) (err error) {
	//先查出设备信息
	dev, err := c.GetOneByGbID(ctx, in.DeviceID)
	if err != nil {
		return err
	}

	var updmap = make(g.Map)

	//注册阶段仅更新IP和端口，如果IP和端口已经存在，则不做更新
	if strings.TrimSpace(dev.Name) != "" {
		updmap[dao.Device.Columns().Name] = in.DeviceName
	}
	if strings.TrimSpace(dev.Manufacturer) != "" {
		updmap[dao.Device.Columns().Manufacturer] = in.Manufacturer
	}
	if strings.TrimSpace(dev.Firmware) != "" {
		updmap[dao.Device.Columns().Firmware] = in.Firmware
	}
	if strings.TrimSpace(dev.Model) != "" {
		updmap[dao.Device.Columns().Model] = in.Model
	}

	_, err = dao.Device.Ctx(ctx).Where(dao.Device.Columns().DeviceId, in.DeviceID).
		Data(updmap).Update()

	return err
}

// 更新设备在线状态
func (c *sDevice) UpdateGBDeviceOnlineStatus(ctx context.Context, deviceId string, onlineStatus bool) (err error) {
	onLine := global.BoolToInt(onlineStatus)
	_, err = dao.Device.Ctx(ctx).Where(dao.Device.Columns().DeviceId, deviceId).Data(do.Device{
		OnLine: onLine,
	}).Update()

	return err
}

func (c *sDevice) UpdateGBDeviceRegisterTime(ctx context.Context, deviceId string, registerTimeStr string) (err error) {
	_, err = dao.Device.Ctx(ctx).Where(dao.Device.Columns().DeviceId, deviceId).Data(do.Device{
		OnLine:        1,
		RegisterTime:  registerTimeStr,
		KeepaliveTime: registerTimeStr,
	}).Update()

	return err
}

func (c *sDevice) UpdateGBDeviceKeepaliveTime(ctx context.Context, deviceId string, aliveTimeStr string) (err error) {
	_, err = dao.Device.Ctx(ctx).Where(dao.Device.Columns().DeviceId, deviceId).Data(do.Device{
		KeepaliveTime: aliveTimeStr,
	}).Update()

	return err
}

func (c *sDevice) UpdateGBDeviceConfigDownloadBasicParam(ctx context.Context, deviceId string, param *gb.GbDeviceConfigDownloadBasicParam) (err error) {
	_, err = dao.Device.Ctx(ctx).Where(dao.Device.Columns().DeviceId, deviceId).Data(do.Device{
		HeartBeatCount:     param.HeartBeatCount,
		HeartBeatInterval:  param.HeartBeatInterval,
		PositionCapability: param.PositionCapability,
	}).Update()

	return err
}

func (c *sDevice) List(ctx context.Context, in *gb.ListDeviceInput) (list []*gb.GbDeviceModel, totalCount int, err error) {
	mod := dao.Device.Ctx(ctx)
	cols := dao.Device.Columns()

	if in.DeviceID != "" {
		mod = mod.Where(cols.DeviceId, in.DeviceID)
	}

	if in.Name != "" {
		mod = mod.WhereLike(cols.Name, "%"+in.Name+"%")
	}

	totalCount, err = mod.Count()
	if err != nil {
		return
	}

	if totalCount == 0 {
		return
	}

	if err = mod.Page(in.Page, in.PerPage).Order("id desc").Scan(&list); err != nil {
		return
	}
	return
}

// 删除
func (s *sDevice) Delete(ctx context.Context, in *gb.GbDeviceDeleteInput) (err error) {
	var device entity.Device

	err = g.DB().Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		//删除设备，同时删除设备关联的数据，要保持数据一致性，所以用事务
		var terr error
		cols := dao.Device.Columns()
		chCols := dao.Channel.Columns()
		pChCols := dao.PlatChannel.Columns()
		casChCols := dao.CascadedPlatformCh.Columns()

		mod := tx.Model(dao.Device.Table()).Ctx(ctx).Where(cols.Id, in.Id)
		mod.Scan(&device)
		_, terr = dao.Device.Ctx(ctx).Where(cols.Id, in.Id).Delete()
		if terr != nil {
			return terr
		}

		var chanList []*entity.Channel
		tx.Model(dao.Channel.Table()).Ctx(ctx).Where(chCols.RootId, device.DeviceId).Scan(&chanList)
		if len(chanList) == 0 {
			g.Log().Warning(ctx, "no channel data. device. DeviceId = ", device.DeviceId)
			return terr
		}
		//删除关联通道
		_, terr = tx.Model(dao.Channel.Table()).Ctx(ctx).Where(chCols.RootId, device.DeviceId).Delete()
		if terr != nil {
			g.Log().Error(ctx, "Delete channel fail. DeviceId = ", device.DeviceId)
			return terr
		}

		var delIds []int64
		for _, v := range chanList {
			delIds = append(delIds, int64(v.Id))
		}

		var platChanList []*entity.PlatChannel
		tx.Model(dao.PlatChannel.Table()).Ctx(ctx).WhereIn(pChCols.ChannelId, delIds).Scan(&platChanList)

		if len(platChanList) == 0 {
			g.Log().Warning(ctx, "no plat channel data. device. DeviceId = ", device.DeviceId)
			return terr
		}

		//删除本级关联规划通道
		_, terr = tx.Model(dao.PlatChannel.Table()).Ctx(ctx).WhereIn(pChCols.ChannelId, delIds).Delete()
		if terr != nil {
			g.Log().Error(ctx, "Delete PlatChannel fail. DeviceId = ", device.DeviceId)
			return terr
		}

		var delCasIds []int64
		for _, v := range platChanList {
			delCasIds = append(delCasIds, int64(v.Id))
		}

		_, terr = tx.Model(dao.CascadedPlatformCh.Table()).Ctx(ctx).WhereIn(casChCols.PlatChanId, delCasIds).Delete()
		if terr != nil {
			g.Log().Error(ctx, "Delete CascadedPlatformCh fail. DeviceId = ", device.DeviceId)
			return terr
		}

		//TODO：向订阅的上级报告通道删除信息

		//删除sip协议栈内缓存设备数据
		if terr != nil {
			gbs.Instance().DeleteDevice(device.DeviceId)
		}
		return terr
	})
	return
}

// 通道查询
func (s *sDevice) QueryChannel(ctx context.Context, in *gb.GbDeviceQueryChannelInput) (err error) {
	//查询通道在国标概念里就是目录查询
	//TODO: 当前仅做整个下级的目录查询，实际上还可以查区划和虚拟组织
	err = gbs.Instance().STK.QueryCatalog(in.DeviceID, in.DeviceID)
	return
}

func (c *sDevice) ListAllCatalogSubsDevice(ctx context.Context) (list []*gb.GbDeviceModel, err error) {
	mod := dao.Device.Ctx(ctx)
	cols := dao.Device.Columns()

	err = mod.WhereGTE(cols.SubscribeCycleForCatalog, 0).Scan(&list)
	return
}

func (s *sDevice) SubscribeCatalog(ctx context.Context, in *gb.GbSubsCatalogInput) (err error) {
	cols := dao.Device.Columns()

	//执行订阅或者解除
	if in.SubsCycleSecs > 0 {
		gbs.Instance().STK.SubscribeCatalog(in)
	} else {
		gbs.Instance().STK.UnsubscribeCatalog(in)
	}

	//更新数据库订阅状态
	updateTime := gtime.Now().Format(consts.GTimeFormat)
	_, err = dao.Device.Ctx(ctx).Where(cols.Id, in.ID).Data(do.Device{
		SubscribeCycleForCatalog: in.SubsCycleSecs,
		UpdateTime:               updateTime,
	}).Update()
	return
}

func (s *sDevice) UpdateDeviceArea(ctx context.Context, in *gb.UpdateDeviceAreaInput) (err error) {
	cols := dao.Device.Columns()
	_, err = dao.Device.Ctx(ctx).WhereIn(cols.Id, in.IDList).Data(do.Device{
		AreaId:     in.AreaID,
		UpdateTime: gtime.Now().Format(consts.GTimeFormat),
	}).Update()
	return
}
