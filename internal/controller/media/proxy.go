package media

import (
	"context"
	apipxy "gbsgf/api/proxy"
	"gbsgf/internal/service"
)

var (
	GbStreamProxy = gbStreamProxy{}
)

type gbStreamProxy struct{}

// 删除
func (c *gbStreamProxy) Delete(ctx context.Context, req *apipxy.DeleteReq) (res *apipxy.DeleteRes, err error) {
	err = service.StreamProxy().Delete(ctx, &req.GbStreamProxyDeleteInput)
	return
}

// 更新
func (c *gbStreamProxy) Edit(ctx context.Context, req *apipxy.EditReq) (res *apipxy.EditRes, err error) {
	err = service.StreamProxy().Edit(ctx, &req.GbStreamProxyEditInput)
	return
}

// 查询
func (c *gbStreamProxy) List(ctx context.Context, req *apipxy.ListReq) (res *apipxy.ListRes, err error) {
	list, err := service.StreamProxy().List(ctx)
	if err != nil {
		return
	}

	res = new(apipxy.ListRes)
	res.List = list
	return
}

// 播放
func (c *gbStreamProxy) Play(ctx context.Context, req *apipxy.PlayReq) (res *apipxy.PlayRes, err error) {
	palyModel, err := service.StreamProxy().ChannelPlay(ctx, &req.GbStreamProxyPlayInput)
	res = new(apipxy.PlayRes)
	res.GbStreamProxyPlayOutput = palyModel
	return
}
