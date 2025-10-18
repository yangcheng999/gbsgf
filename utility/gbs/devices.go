// @Copyright  Copyright (c) 2025 YC
// @Author  YC <411249048@qq.com>
// @License MIT
package gbs

import (
	"context"
	"fmt"
	"gbsgf/internal/model/gb"
	"gbsgf/utility/gbs/common"
	"gbsgf/utility/gbs/sip"
	"net"
	"time"

	"github.com/gogf/gf/v2/frame/g"
)

// 设备会话信息接口
type Targeter interface {
	To() *sip.Address
	Conn() sip.Connection
	Source() net.Addr
}

type DeviceStatusCheck struct {
	ticker     *time.Ticker       // 周期定时器
	ctx        context.Context    // 控制停止定时器
	cancelFunc context.CancelFunc // 停止定时器
}

// 继承Targeter设备会话信息接口
// 该设备和通道缓存都是为了记录一些会话状态信息
type Device struct {
	ctx context.Context

	DeviceID string
	IsOnline bool
	Password string

	//设备会话信息
	conn    sip.Connection // sip 连接
	source  net.Addr       // 设备注册时的网络地址(udp发送使用)
	to      *sip.Address   // 设备sip地址，设置到Sip信令头部
	Address string         // 填充sip头部使用，可以是IP或者域名:端口号

	LastKeepaliveAt time.Time
	LastRegisterAt  time.Time
	Expires         int

	HeartBeatInterval int //心跳间隔
	HeartBeatCount    int //心跳超时数量
	StatusCheck       *DeviceStatusCheck
}

func IntToBool(i int) bool {
	return i != 0
}

func NewDevice(ctx context.Context, conn sip.Connection, dev *gb.GbDeviceModel) *Device {
	var (
		devNetAddr net.Addr
	)

	devHostAddress := fmt.Sprintf("%s:%d", dev.Ip, dev.Port)
	uri, err := sip.ParseURI(fmt.Sprintf("sip:%s@%s", dev.DeviceId, devHostAddress))
	if err != nil {
		g.Log().Error(ctx, "parse uri", "err", err, "did", dev.Id)
		return nil
	}

	devNetAddr, err = net.ResolveUDPAddr("udp", devHostAddress)
	if err != nil {
		g.Log().Error(ctx, "resolve udp addr", "err", err, "did", dev.Id)
		return nil
	}

	keepaliveTime, _ := time.ParseInLocation(common.TimeLayout, dev.KeepaliveTime, time.Local)
	registerTime, _ := time.ParseInLocation(common.TimeLayout, dev.RegisterTime, time.Local)

	ctxCheck, cancelCheck := context.WithCancel(context.Background()) //定时器控制用
	newDev := &Device{
		ctx:      ctx,
		DeviceID: dev.DeviceId,
		conn:     conn,       //这里先定一个连接，注册的时候还会更新连接
		source:   devNetAddr, //udp需要知道设备网络地址，为了使平台重启后，仍然可以和设备发起通信
		to: &sip.Address{
			URI:    uri,
			Params: sip.NewParams(),
		},
		Address:           devHostAddress,
		LastKeepaliveAt:   keepaliveTime,
		LastRegisterAt:    registerTime,
		IsOnline:          IntToBool(dev.OnLine),
		Password:          dev.Password,
		Expires:           dev.Expires,
		HeartBeatInterval: dev.HeartBeatInterval,
		HeartBeatCount:    dev.HeartBeatCount,
		StatusCheck: &DeviceStatusCheck{
			ticker:     time.NewTicker(1 * time.Second), //1秒钟一次检查
			ctx:        ctxCheck,
			cancelFunc: cancelCheck,
		},
	}
	//启动状态检查
	go newDev.CheckDeviceStatus()
	return newDev
}

// 注册时，发现的新设备（主要是tcp方式连接上来后，注册的设备处理，因为tcp方式在系统加载时，不处理设备缓存）
func RegNewDevice(ctx context.Context, sipctx *sip.Context, expires int, dev *gb.GbDeviceModel) *Device {
	ctxCheck, cancelCheck := context.WithCancel(context.Background()) //定时器控制用
	newDev := &Device{
		ctx:               ctx,
		DeviceID:          sipctx.DeviceID,
		conn:              sipctx.Request.GetConnection(),
		source:            sipctx.Source,
		to:                sipctx.To,
		IsOnline:          true,
		LastKeepaliveAt:   time.Now(),
		LastRegisterAt:    time.Now(),
		Expires:           expires,
		Password:          dev.Password,
		HeartBeatInterval: dev.HeartBeatInterval,
		HeartBeatCount:    dev.HeartBeatCount,
		StatusCheck: &DeviceStatusCheck{
			ticker:     time.NewTicker(1 * time.Second), //1秒钟一次检查
			ctx:        ctxCheck,
			cancelFunc: cancelCheck,
		},
	}
	//启动状态检查
	go newDev.CheckDeviceStatus()
	return newDev
}

func (d *Device) CheckDeviceStatus() {
	for {
		select {
		case <-d.StatusCheck.ctx.Done():
			d.StatusCheck.ticker.Stop() //停止定时器
			return
		case <-d.StatusCheck.ticker.C: //这里只有一个事件，如果processStatus阻塞，旧事件会被丢弃
			d.processStatus()
		}
	}
}

func (d *Device) processStatus() {
	if !d.IsOnline {
		g.Log().Debug(d.ctx, "processStatus device", d.DeviceID, "is offline return")
		return
	}

	keepTimeoutTime := time.Duration(d.HeartBeatInterval*d.HeartBeatCount+10) * time.Second //保活超时时间，增加10秒钟容错
	elapseKeepAliveTime := time.Since(d.LastKeepaliveAt)                                    //具体最近的保活经过的时间
	g.Log().Debug(d.ctx, "HeartBeatInterval", d.HeartBeatInterval,
		"d.HeartBeatCount", d.HeartBeatCount, "keepTimeoutSecs", keepTimeoutTime.Seconds(),
		"elapseKeepAliveSecs", elapseKeepAliveTime.Seconds())
	if elapseKeepAliveTime > keepTimeoutTime {
		d.IsOnline = false
		//TODO：更新DB
		g.Log().Error(d.ctx, "Keepalive timeout. online transfrom to offline")
	}
}

// CheckConnection 检查 udp 设备能否通信
func (d *Device) CheckConnection() error {
	const timeout = 2 * time.Second

	if d.source.Network() == "tcp" {
		return nil
	}
	// 创建临时UDP连接进行检查
	tempConn, err := net.DialTimeout("udp", d.source.String(), timeout)
	if err != nil {
		return fmt.Errorf("UDP连接失败: %w", err)
	}
	defer tempConn.Close()
	return nil
}

// Conn implements Targeter.
func (d *Device) Conn() sip.Connection {
	return d.conn
}

// Source implements Targeter.
func (d *Device) Source() net.Addr {
	return d.source
}

// To implements Targeter.
func (d *Device) To() *sip.Address {
	return d.to
}

func (d *Device) Close() {
	d.StatusCheck.cancelFunc()
}

var _ Targeter = &Device{}

var deviceStatusMap = map[string]string{
	"ON":     common.DeviceStatusON,
	"OK":     common.DeviceStatusON,
	"ONLINE": common.DeviceStatusON,
	"OFFILE": common.DeviceStatusOFF,
	"OFF":    common.DeviceStatusOFF,
}

func transDeviceStatus(status string) string {
	if v, ok := deviceStatusMap[status]; ok {
		return v
	}
	return status
}

// 用于播放时指定播放目标
type TargetChannel struct {
	conn   sip.Connection // sip 连接
	source net.Addr       // 设备网络地址
	to     *sip.Address   // 设备sip地址
}

func (t *TargetChannel) Conn() sip.Connection {
	return t.conn
}

func (t *TargetChannel) Source() net.Addr {
	return t.source
}

func (t *TargetChannel) To() *sip.Address {
	return t.to
}

// 得到设备的连接，在拼装通道的SIP地址
func NewTargetChannelFromDev(channelID string, dev *Device) *TargetChannel {
	chUri, _ := sip.ParseURI(fmt.Sprintf("sip:%s@%s", channelID, dev.Address))
	chAddr := &sip.Address{
		DisplayName: sip.String{Str: channelID},
		URI:         chUri,
		Params:      sip.NewParams(),
	}

	target := &TargetChannel{}
	target.conn = dev.conn
	target.source = dev.source
	target.to = chAddr
	return target
}

var _ Targeter = &TargetChannel{}
