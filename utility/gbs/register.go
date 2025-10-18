// @Copyright  Copyright (c) 2025 YC
// @Author  YC <411249048@qq.com>
// @License MIT
package gbs

import (
	"fmt"
	"time"

	"gbsgf/internal/service"
	"gbsgf/utility/gbs/sip"

	"github.com/gogf/gf/v2/frame/g"
)

const ignorePassword = "#"

// TODO: 对IETFRFC3261中定义的方法 Register进行如下头域扩展, 暂时不做
// type CapabilityAuthenticateHeader struct {
// 	Capability string
// 	Algorithm  string
// }

func (gbstk *GBStack) handlerRegister(sipctx *sip.Context) {
	if len(sipctx.DeviceID) < 18 {
		sipctx.String(sip.StatusBadRequest, "DeviceID illegal")
		return
	}

	g.Log().Info(gbstk.ctx, "Resister deviceID:", sipctx.DeviceID)
	dev, err := service.Device().GetOneByGbID(gbstk.ctx, sipctx.DeviceID)
	if err != nil {
		g.Log().Error(gbstk.ctx, "GetOneByGbID", "err", err)
		sipctx.String(sip.StatusServerInternalError, sip.StatusText(sip.StatusServerInternalError))
		return
	}

	//下级需要注册的设备/平台保存密码优先，未填密码且未设置密码忽略，则用平台密码
	password := dev.Password
	if password == "" {
		password = gbstk.cfg.Password
	}
	// 免鉴权
	if dev.Password == ignorePassword {
		password = ""
	}
	if password != "" {
		hdrs := sipctx.Request.GetHeaders("Authorization")
		if len(hdrs) == 0 {
			resp := sip.NewResponseFromRequest("", sipctx.Request, sip.StatusUnauthorized, sip.StatusText(sip.StatusUnauthorized), nil)
			resp.AppendHeader(&sip.GenericHeader{HeaderName: "WWW-Authenticate",
				Contents: fmt.Sprintf("Digest nonce=\"%s\", algorithm=MD5, realm=\"%s\",qop=\"auth\"",
					sip.RandString(32), gbstk.cfg.Domain)})
			_ = sipctx.Tx.Respond(resp)
			return
		}
		authenticateHeader := hdrs[0].(*sip.GenericHeader)
		g.Log().Info(gbstk.ctx, "Authorization:", authenticateHeader.Contents)
		auth := sip.AuthFromValue(authenticateHeader.Contents)
		//更新成要求的用户名/密码，计算之后和下级带的response结果比对
		auth.SetUsername(dev.DeviceId)          //下级用户名就是国标编码
		auth.SetPassword(password)              //密码是平台设备密码或者平台密码
		auth.SetMethod(sipctx.Request.Method()) //标准里计算要带Method，Contents里面没有，所以这里要设置
		calcResponseStr := auth.CalcResponse()
		g.Log().Info(gbstk.ctx, "Username", dev.DeviceId, "password", password, "Method",
			sipctx.Request.Method(), "calcResponseStr:", calcResponseStr)
		if calcResponseStr != auth.Get("response") {
			sipctx.Log.Info("设备注册鉴权失败")
			sipctx.String(sip.StatusUnauthorized, "Authorization fail.")
			return
		}
	}

	respFn := func() {
		resp := sip.NewResponseFromRequest("", sipctx.Request, sip.StatusOK, "OK", nil)
		resp.AppendHeader(&sip.GenericHeader{
			HeaderName: "Date",
			Contents:   time.Now().Format("2006-01-02T15:04:05.000"),
		})
		_ = sipctx.Tx.Respond(resp)
	}

	expire := sipctx.GetHeader("Expires")
	if expire == "0" {
		g.Log().Info(gbstk.ctx, "设备注销")
		gbstk.svr.memoryCache.Unregister(sipctx.DeviceID)
		respFn()
		return
	}
	//设备注册成功，更新设备状态信息
	gbstk.svr.memoryCache.RegisteDevice(sipctx, expire, dev)
	g.Log().Info(gbstk.ctx, "设备注册成功")

	//回复OK
	respFn()

	//查询设备信息，查询设备目录，告警订阅，移动订阅等
	//TODO: 配置启动是否查询
	gbstk.QueryDeviceInfo(sipctx)
	gbstk.QueryCatalog(dev.DeviceId, dev.DeviceId)
	gbstk.QueryConfigDownloadBasic(dev.DeviceId)
}
