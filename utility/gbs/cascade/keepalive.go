// @Copyright  Copyright (c) 2025 YC
// @Author  YC <411249048@qq.com>
// @License MIT
package cascade

import (
	"gbsgf/utility/gbs/sip"

	"github.com/gogf/gf/v2/frame/g"
)

func (c *Client) keepalive() (bool, error) {
	xml, _ := sip.GetKeepaliveNotifyXML(c.cfg.Id)

	tx, err := c.wrapRequest(sip.MethodMessage, &sip.ContentTypeXML, xml)
	if err != nil {
		g.Log().Error(c.ctx, "keepalive fail 1", err)
		return false, err
	}

	resp, err := sipResponse(tx)
	if err != nil {
		g.Log().Error(c.ctx, "keepalive fail 2", err)
		return false, err
	}

	if resp.StatusCode() != sip.StatusOK {
		g.Log().Error(c.ctx, "keepalive fail 3", err, "StatusCode = ", resp.StatusCode())
		if resp.StatusCode() == sip.StatusUnauthorized {
			g.Log().Info(c.ctx, "it will be re-register platformID =", c.platformInfo.ServerGbId)
			c.cliStM.onlineStatus = false
		}
		return false, err
	}

	return true, nil
}
