package platform

import (
	"context"
	apiptfch "gbsgf/api/platformch"
	"gbsgf/internal/service"
)

var (
	GbPlatformCh = gbPlatformCh{}
)

type gbPlatformCh struct{}

// 删除
func (c *gbPlatformCh) Delete(ctx context.Context, req *apiptfch.DeleteReq) (res *apiptfch.DeleteRes, err error) {
	err = service.PlatformCh().Delete(ctx, &req.GbPlatformChDeleteInput)
	return
}

// 更新
func (c *gbPlatformCh) Add(ctx context.Context, req *apiptfch.AddReq) (res *apiptfch.AddRes, err error) {
	res = new(apiptfch.AddRes)
	res.ChOut, err = service.PlatformCh().Add(ctx, &req.GbCascadedPlatformChAddInput)
	return
}

func (c *gbPlatformCh) List(ctx context.Context, req *apiptfch.ListReq) (res *apiptfch.ListRes, err error) {
	list, totalCount, err := service.PlatformCh().List(ctx, &req.ListPlatformChInput)
	if err != nil {
		return
	}

	res = new(apiptfch.ListRes)
	res.List = list
	res.PageRes.Pack(req, totalCount)
	return
}
