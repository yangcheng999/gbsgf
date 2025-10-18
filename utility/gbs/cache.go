// @Copyright  Copyright (c) 2025 YC
// @Author  YC <411249048@qq.com>
// @License MIT
package gbs

import (
	"context"
	"gbsgf/internal/model/gb"
	"gbsgf/internal/service"
	"gbsgf/utility/gbs/common"
	"gbsgf/utility/gbs/sip"
	"strconv"
	"strings"
	"time"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/ixugo/goddd/pkg/conc"
)

type Cache struct {
	ctx     context.Context
	devices *conc.Map[string, *Device]
}

// LoadOrStore implements gbs.MemoryStorer.
func (c *Cache) LoadOrStore(deviceID string, value *Device) {
	c.devices.LoadOrStore(deviceID, value)
}

func NewCache(ctx context.Context) *Cache {
	return &Cache{
		ctx:     ctx,
		devices: &conc.Map[string, *Device]{},
	}
}

func (c *Cache) LoadDeviceToMemory(conn sip.Connection) {
	var input gb.ListDeviceInput
	input.Pagination = false
	list, totalCount, err := service.Device().List(c.ctx, &input)
	if err != nil {
		panic(err)
	}

	if totalCount == 0 {
		return
	}

	for _, devitem := range list {
		c.AddDeviceToMemory(devitem, conn)
	}
}

func (c *Cache) AddDeviceToMemory(dev *gb.GbDeviceModel, conn sip.Connection) {
	//udp无连接的话，就算服务停止一会儿，也不会立即显示离线。
	//所以只要设备地址填充的正确，重启之后依然能够设备在线。
	//tcp的话，网络一旦断开，就需要下级主动连接上来并注册才能知道对方的网络地址。
	if strings.ToLower(dev.Transport) == "tcp" {
		// tcp因为长连接，所以刚启动时，不存在缓存
		// 只有设备主动连接上来才能缓存
		g.Log().Info(c.ctx, "device is tcp transport")
		return
	}
	cacheDev := NewDevice(c.ctx, conn, dev)
	if cacheDev != nil {
		g.Log().Debug(c.ctx, "load device to memory", "device_id", dev.DeviceId, "to", cacheDev.To())
		c.devices.Store(dev.DeviceId, cacheDev)
	}
}

// 注册机制到来的设备
func (c *Cache) RegisteDevice(ctx *sip.Context, expire string, devModel *gb.GbDeviceModel) {
	g.Log().Info(c.ctx, "status change registe", "device_id", ctx.DeviceID)
	//这里应该是注册的时候先获取缓存，获取到后更新网络连接信息，获取不到添加
	memDev, res := c.devices.Load(ctx.DeviceID)
	expireInt, _ := strconv.Atoi(expire)
	if res {
		//缓存存在
		//tcp和udp两种，都会在这里处理
		//udp设备通信方式设置的不对，还可以在这里补救
		if memDev.conn != ctx.Request.GetConnection() ||
			memDev.source.Network() != ctx.Source.Network() ||
			memDev.source.String() != ctx.Source.String() {
			// 更新设备连接信息
			g.Log().Info(c.ctx, "device address changed or tcp disconnect", "transport", ctx.Source.Network(),
				"device_id", ctx.DeviceID, "old_source", memDev.source, "new_source", ctx.Source)
			memDev.conn = ctx.Request.GetConnection()
			memDev.source = ctx.Source
			memDev.to = ctx.To
		}
		memDev.IsOnline = true
		memDev.LastKeepaliveAt = time.Now()
		memDev.LastRegisterAt = time.Now()
		memDev.Expires = expireInt
		memDev.Password = devModel.Password
		memDev.HeartBeatInterval = devModel.HeartBeatInterval
		memDev.HeartBeatCount = devModel.HeartBeatCount
		ctx.Log.Info("设备注册更新", "device_id", ctx.DeviceID)
		//会同时更新在线状态和保活时间
		service.Device().UpdateGBDeviceRegisterTime(c.ctx, memDev.DeviceID,
			memDev.LastRegisterAt.Format(common.TimeLayout))

	} else {
		//注册时上来的新设备，是tcp通信方式的设备
		ctx.Log.Info("新设备注册", "device_id", ctx.DeviceID)
		memDev := RegNewDevice(c.ctx, ctx, expireInt, devModel)
		if memDev != nil {
			g.Log().Debug(c.ctx, "load device to memory", "device_id", devModel.DeviceId, "to", memDev.To())
			c.devices.Store(devModel.DeviceId, memDev)
			//会同时更新在线状态和保活时间
			service.Device().UpdateGBDeviceRegisterTime(c.ctx, memDev.DeviceID,
				memDev.LastRegisterAt.Format(common.TimeLayout))
		}
	}
}

func (c *Cache) DeleteDevice(deviceID string) {
	memDev, _ := c.devices.Load(deviceID)
	if memDev != nil {
		c.devices.Delete(deviceID)
		memDev.Close()
		//TODO: 清除其他关联资源，如订阅
	} else {
		g.Log().Warning(c.ctx, "memDev is not exists. devId", deviceID)
	}
}

func (c *Cache) Unregister(deviceID string) {
	g.Log().Info(c.ctx, "device is tcp transport")
	memDev, _ := c.devices.Load(deviceID)
	if memDev != nil {
		memDev.IsOnline = false
		//TODO：设置数据库设备离线
	}
	return
}

func (c *Cache) UpdateKeepaliveTime(deviceId string) {
	memDev, _ := c.devices.Load(deviceId)
	if memDev != nil {
		memDev.LastKeepaliveAt = time.Now()
		service.Device().UpdateGBDeviceKeepaliveTime(c.ctx, memDev.DeviceID,
			memDev.LastKeepaliveAt.Format(common.TimeLayout))
	}
}

// RangeDevices implements gbs.MemoryStorer.
func (c *Cache) RangeDevices(fn func(key string, value *Device) bool) {
	c.devices.Range(fn)
}

// Load implements gbs.MemoryStorer.
func (c *Cache) Load(deviceID string) (*Device, bool) {
	return c.devices.Load(deviceID)
}

// Store implements gbs.MemoryStorer.
func (c *Cache) Store(deviceID string, value *Device) {
	c.devices.Store(deviceID, value)
}

func (c *Cache) Close() {
	c.devices.Range(func(key string, value *Device) bool {
		value.Close() //主要停止里面的状态监听定时器
		return true
	})
}

func (c *Cache) CheckRequestDeviceStatus(deviceID string) (res *sip.DownRequestResult, dev *Device, err error) {
	res = &sip.DownRequestResult{
		SipCode: sip.StatusOK,
		Msg:     "OK",
	}

	dev, _ = c.devices.Load(deviceID)
	if dev == nil {
		res = &sip.DownRequestResult{
			SipCode: sip.StatusNotFound,
			Msg:     "device session not exist",
		}
		g.Log().Info(c.ctx, res.Msg, deviceID)
		err = gerror.New(res.Msg + deviceID)
	} else {
		if !dev.IsOnline {
			res = &sip.DownRequestResult{
				SipCode: sip.StatusServiceUnavailable,
				Msg:     "device is offline",
			}
			g.Log().Info(c.ctx, res.Msg, deviceID)
			err = gerror.New(res.Msg + ":" + deviceID)
		}
	}
	return
}
