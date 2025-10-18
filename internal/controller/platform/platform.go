package platform

import (
	"context"
	apiptf "gbsgf/api/platform"
	"gbsgf/internal/service"
)

var (
	GbPlatform = gbPlatform{}
)

type gbPlatform struct{}

// 删除
func (c *gbPlatform) Delete(ctx context.Context, req *apiptf.DeleteReq) (res *apiptf.DeleteRes, err error) {
	err = service.Platform().Delete(ctx, &req.GbPlatformDeleteInput)
	return
}

// 更新
func (c *gbPlatform) Edit(ctx context.Context, req *apiptf.EditReq) (res *apiptf.EditRes, err error) {
	err = service.Platform().Edit(ctx, &req.GbCascadedPlatformEditInput)
	return
}

func (c *gbPlatform) List(ctx context.Context, req *apiptf.ListReq) (res *apiptf.ListRes, err error) {
	list, totalCount, err := service.Platform().List(ctx, &req.ListPlatformInput)
	if err != nil {
		return
	}

	res = new(apiptf.ListRes)
	res.List = list
	res.PageRes.Pack(req, totalCount)
	return
}
