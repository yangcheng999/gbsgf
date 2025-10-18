package media

import (
	"context"
	apims "gbsgf/api/mediaserver"
	"gbsgf/internal/service"
)

var (
	GbMediaServer = gbMediaServer{}
)

type gbMediaServer struct{}

// 删除
func (c *gbMediaServer) Delete(ctx context.Context, req *apims.DeleteReq) (res *apims.DeleteRes, err error) {
	err = service.MediaServer().Delete(ctx, &req.GbMediaServerDeleteInput)
	return
}

// 更新
func (c *gbMediaServer) Edit(ctx context.Context, req *apims.EditReq) (res *apims.EditRes, err error) {
	err = service.MediaServer().Edit(ctx, &req.GbMediaServerEditInput)
	return
}

// 查询
func (c *gbMediaServer) List(ctx context.Context, req *apims.ListReq) (res *apims.ListRes, err error) {
	list, err := service.MediaServer().List(ctx)
	if err != nil {
		return
	}

	res = new(apims.ListRes)
	res.List = list
	return
}
