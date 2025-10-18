// @Copyright  Copyright (c) 2025 YC
// @Author  YC <411249048@qq.com>
// @License MIT
package cascade

import (
	"fmt"
	"gbsgf/utility/gbs/sip"

	"github.com/gofrs/uuid"
	"github.com/gogf/gf/v2/frame/g"
)

type RegisterInfo struct {
	UserName   string
	Password   string
	Expires    string
	ServerIp   string
	ServerPort int
}

// 发起注册
func (c *Client) register() (bool, error) {
	info := &RegisterInfo{
		UserName:   c.platformInfo.Username, //谁注册
		Password:   c.platformInfo.Password,
		Expires:    c.platformInfo.Expires,  //注册有效期
		ServerIp:   c.platformInfo.ServerIp, //向谁注册
		ServerPort: c.platformInfo.ServerPort,
	}

	tx, err := c.wrapRequest(sip.MethodRegister, nil, []byte{},
		//暂时不做认证扩展内容
		// func(r *sip.Request) {
		// 	r.AppendHeader(&sip.GenericHeader{
		// 		HeaderName: "Authorization",
		// 		Contents:   "Capability, algorithm=\"H:MD5\"",
		// 	})
		// },
		func(r *sip.Request) {
			r.AppendHeader(&sip.GenericHeader{
				HeaderName: "Expires",
				Contents:   info.Expires,
			})
		})
	if err != nil {
		g.Log().Error(c.ctx, "register fail 1", c.params.PlatformGbId, "err", err)
		return false, err
	}
	resp, err := sipResponse(tx)
	if err != nil {
		if resp != nil && resp.StatusCode() == sip.StatusUnauthorized {
			//需要校验,传送用户名密码等验证数据
			//TODO:标准的过程整个注册过程CallID是一样的，这里如何处理
			hdrs := resp.GetHeaders("WWW-Authenticate")
			if len(hdrs) == 0 {
				g.Log().Error(c.ctx, "WWW-Authenticate header not exist")
				return false, fmt.Errorf("WWW-Authenticate header not exist")
			}
			authenticateHeader := hdrs[0].(*sip.GenericHeader)
			auth := sip.AuthFromValue(authenticateHeader.Contents) //拿到回复的验证内容
			auth.SetUsername(info.UserName)
			auth.SetPassword(info.Password)
			auth.SetMethod(sip.MethodRegister)
			auth.SetCnonce(uuid.Must(uuid.NewV4()).String())
			auth.SetNc("00000001")
			uri := fmt.Sprintf("sip:%s:%d", info.ServerIp, info.ServerPort)
			auth.SetURI(uri)
			auth.CalcResponse() //计算response
			authorizationContent := auth.String()
			g.Log().Info(c.ctx, "UserName", info.UserName, "Password", info.Password, "authorizationContent", authorizationContent)

			req := c.NewRequestFromResponse(sip.MethodRegister, resp)
			req.AppendHeader(&sip.GenericHeader{
				HeaderName: "Authorization",
				Contents:   authorizationContent,
			})
			req.AppendHeader(&sip.GenericHeader{
				HeaderName: "Expires",
				Contents:   info.Expires,
			})
			tx, err := c.sipUac.Request(req)

			if err != nil {
				g.Log().Error(c.ctx, "register fail 2", c.params.PlatformGbId, "err", err)
				return false, err
			}
			_, err = sipResponse(tx)
			if err != nil {
				g.Log().Error(c.ctx, "register fail 3", c.params.PlatformGbId, "err", err)
				return false, err
			}
		} else {
			g.Log().Error(c.ctx, "register fail 4", c.params.PlatformGbId, "err", err)
			return false, err
		}
	}
	g.Log().Info(c.ctx, "register success", c.params.PlatformGbId)
	return true, nil
}
