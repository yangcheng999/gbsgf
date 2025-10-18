// @Copyright  Copyright (c) 2025 YC
// @Author  YC <411249048@qq.com>
// @License MIT
package gbs

import (
	"gbsgf/utility/gbs/common"
	"gbsgf/utility/gbs/sip"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
)

func (gbstk *GBStack) QuerySnapshot(deviceID, channelID string) error {
	g.Log().Info(gbstk.ctx, "QuerySnapshot deviceID", deviceID)
	//缓存中的设备保存着会话连接
	_, dev, err := gbstk.svr.memoryCache.CheckRequestDeviceStatus(deviceID)
	if err != nil {
		err = gerror.New("device session not exist: " + deviceID)
		return err
	}

	body := common.NewDeviceConfig(channelID).SetSnapShotConfig(&common.SnapShot{
		SnapNum:   1,
		Interval:  1,
		UploadURL: " ", //TODO：设置上传路径
		SessionID: "1234567890",
	}).Marshal()

	tx, err := gbstk.svr.wrapRequest(dev, sip.MethodMessage, &sip.ContentTypeXML, body)
	if err != nil {
		g.Log().Error(gbstk.ctx, "err", err)
		return err
	}
	_, err = sipResponse(tx)
	return err
}
