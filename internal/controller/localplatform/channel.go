package localplatform

import (
	"context"
	"gbsgf/api/platchannel"
	"gbsgf/internal/service"
)

var (
	GbPlatChannel = gbPlatChannel{}
)

type gbPlatChannel struct{}

func (c *gbPlatChannel) BindGroup(ctx context.Context, req *platchannel.BindGroupReq) (res *platchannel.BindRes, err error) {
	res = new(platchannel.BindRes)
	res.PlatChannelModel, err = service.PlatChannel().BindGroup(ctx, &req.PlatChannelBindGroupInput)
	if err != nil {
		return
	}
	return
}

func (c *gbPlatChannel) BindRegion(ctx context.Context, req *platchannel.BindRegionReq) (res *platchannel.BindRes, err error) {
	res = new(platchannel.BindRes)
	res.PlatChannelModel, err = service.PlatChannel().BindRegion(ctx, &req.PlatChannelBindRegionInput)
	if err != nil {
		return
	}
	return
}

func (c *gbPlatChannel) Delete(ctx context.Context, req *platchannel.DeleteReq) (res *platchannel.DeleteRes, err error) {
	err = service.PlatChannel().DeletePlatChannel(ctx, &req.PlatChannelDeleteInput)
	if err != nil {
		return
	}

	res = new(platchannel.DeleteRes)
	return
}

func (c *gbPlatChannel) UnBindRegion(ctx context.Context, req *platchannel.UnbindRegionReq) (res *platchannel.UnbindRes, err error) {
	res = new(platchannel.UnbindRes)
	err = service.PlatChannel().UnBindRegion(ctx, &req.PlatChannelUnbindInput)
	if err != nil {
		return
	}
	return
}

func (c *gbPlatChannel) UnBindGroup(ctx context.Context, req *platchannel.UnbindGroupReq) (res *platchannel.UnbindRes, err error) {
	res = new(platchannel.UnbindRes)
	err = service.PlatChannel().UnBindGroup(ctx, &req.PlatChannelUnbindInput)
	if err != nil {
		return
	}
	return
}
