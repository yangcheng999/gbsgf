// @Copyright  Copyright (c) 2025 YC
// @Author  YC <411249048@qq.com>
// @License MIT
package gbs

import (
	"gbsgf/internal/service"
	"gbsgf/utility/gbs/sip"
	"gbsgf/utility/zlm"
)

// 下级因异常情况主动发起的Bye请求消息处理
func (gbstk *GBStack) ByeHandler(sipctx *sip.Context) {
	//先回复200 OK
	sipctx.String(sip.StatusOK, sip.StatusText(sip.StatusOK))

	if playRes, ok := gbstk.streamList.InviteTransMap.Load(sipctx.Tx.Key()); ok {
		//关闭RTPServer
		service.NodeManager().CloseRTPServer(gbstk.ctx, playRes.ms, &zlm.CloseRTPServerRequest{
			StreamID: playRes.streamId,
		})
		gbstk.streamList.RemoveByTransID(sipctx.Tx.Key())
	}
}
