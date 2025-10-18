// @Copyright  Copyright (c) 2025 YC
// @Author  YC <411249048@qq.com>
// @License MIT
package gbs

import (
	"encoding/xml"
	"gbsgf/internal/model/gb"
	"gbsgf/internal/service"
	"gbsgf/utility/gbs/sip"
	"log/slog"
	"math"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
)

// 配置参数类型常量定义
const (
	// basicParam 基本参数配置
	basicParam = "BasicParam"
	// TODO: 按需求获取更多参数
)

type ConfigDownloadRequest struct {
	XMLName    xml.Name `xml:"Query"`
	CmdType    string   `xml:"CmdType"`    // 命令类型：设备配置查询(必选)
	SN         int64    `xml:"SN"`         // 命令序列号(必选)
	DeviceID   string   `xml:"DeviceID"`   // 目标设备编码(必选)
	ConfigType string   `xml:"ConfigType"` // 查询配置参数类型(必选)
}

type ConfigDownloadResponse struct {
	XMLName    xml.Name    `xml:"Response"`
	CmdType    string      `xml:"CmdType"`
	SN         int64       `xml:"SN"`
	DeviceID   string      `xml:"DeviceID"`
	Result     string      `xml:"Result"`
	BasicParam *BasicParam `xml:"BasicParam"`
}

// BasicParam 设备基本参数配置
type BasicParam struct {
	Name              string `xml:"Name"`              // 设备名称
	Expiration        int    `xml:"Expiration"`        // 注册过期时间
	HeartBeatInterval int    `xml:"HeartBeatInterval"` // 心跳间隔时间
	HeartBeatCount    int    `xml:"HeartBeatCount"`    // 心跳超时次数
	//定位功能支持情况。取值:0-不支持;1-支持 GPS定位;2-支持北斗定位(可选,默认取值为0)
	PositionCapability int `xml:"PositionCapability"`
}

// 查询基础参数
func (gbstk *GBStack) QueryConfigDownloadBasic(deviceID string) error {
	g.Log().Info(gbstk.ctx, "QueryConfigDownloadBasic deviceID", deviceID)

	//缓存中的设备保存着会话连接
	_, dev, err := gbstk.svr.memoryCache.CheckRequestDeviceStatus(deviceID)
	if err != nil {
		err = gerror.New("device session not exist: " + deviceID)
		return err
	}

	c := ConfigDownloadRequest{
		CmdType:    sip.CmdTypeConfigDownload,
		SN:         sip.GetNewSN(),
		DeviceID:   deviceID,
		ConfigType: basicParam,
	}
	configXml, _ := sip.XMLEncode(c)

	tx, err := gbstk.svr.wrapRequest(dev, sip.MethodMessage, &sip.ContentTypeXML, configXml)
	if err != nil {
		g.Log().Error(gbstk.ctx, "err", err)
		return err
	}

	if _, err := sipResponse(tx); err != nil { //OK
		g.Log().Error(gbstk.ctx, "sipResponse error", err)
	}
	return err
}

// ConfigDownload指令用于查询下级配置，这里处理查询后的响应，查询看QueryConfigDownloadBasic
func (gbstk *GBStack) sipMessageConfigDownload(ctx *sip.Context) {
	slog.Debug("sipMessageConfigDownload", "deviceID", ctx.DeviceID)

	var msg ConfigDownloadResponse
	if err := sip.XMLDecode(ctx.Request.Body(), &msg); err != nil {
		g.Log().Error(gbstk.ctx, "sipMessageConfigDownload", "err", err, "body", ctx.Request.Body())
		ctx.String(sip.StatusBadRequest, "xml error")
		return
	}

	ctx.String(sip.StatusOK, "OK")

	if msg.BasicParam != nil {
		// 确保 HeartBeatCount 在合法范围内
		if msg.BasicParam.HeartBeatCount > math.MaxUint16 {
			msg.BasicParam.HeartBeatCount = math.MaxUint16
		}
		if msg.BasicParam.HeartBeatInterval > math.MaxUint16 {
			msg.BasicParam.HeartBeatInterval = math.MaxUint16
		}
		if msg.BasicParam.HeartBeatCount <= 0 {
			msg.BasicParam.HeartBeatCount = 1
		}
		// 计算设备离线超时时间
		if msg.BasicParam.HeartBeatInterval*msg.BasicParam.HeartBeatCount > 0 {
			dev, _ := gbstk.svr.memoryCache.Load(msg.DeviceID)
			if dev != nil {
				dev.HeartBeatCount = msg.BasicParam.HeartBeatCount
				dev.HeartBeatInterval = msg.BasicParam.HeartBeatInterval
				g.Log().Info(gbstk.ctx, "device config update", "deviceID", msg.DeviceID,
					"HeartBeatCount", dev.HeartBeatCount, "HeartBeatInterval", dev.HeartBeatInterval)
			} else {
				g.Log().Error(gbstk.ctx, "device cache not exit")
			}
			//更新数据库
			service.Device().UpdateGBDeviceConfigDownloadBasicParam(gbstk.ctx, msg.DeviceID,
				&gb.GbDeviceConfigDownloadBasicParam{
					HeartBeatInterval:  msg.BasicParam.HeartBeatInterval,
					HeartBeatCount:     msg.BasicParam.HeartBeatCount,
					PositionCapability: msg.BasicParam.PositionCapability,
				})
		}
	}
}

// DeviceConfig用于主动配置下级设备，这里接收配置相应结果
func (gbstk *GBStack) sipDeviceConfig(ctx *sip.Context) {
	g.Log().Info(gbstk.ctx, "handleDeviceConfig deviceID", ctx.DeviceID, "body", ctx.Request.Body())
	ctx.String(sip.StatusOK, "OK")
}
