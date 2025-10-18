package localplatform

import (
	"context"
	"gbsgf/api/platgroup"
	"gbsgf/internal/service"
)

var (
	GbPlatGroup = gbPlatGroup{}
)

type gbPlatGroup struct{}

func (c *gbPlatGroup) QueryPlatGroup(ctx context.Context, req *platgroup.PlatGroupReq) (res *platgroup.PlatGroupRes, err error) {
	out, err := service.PlatGroup().QueryPlatGroup(ctx, &req.PlatGroupReqInput)
	if err != nil {
		return
	}

	res = new(platgroup.PlatGroupRes)
	res.PlatGroupOut = out
	return
}

func (c *gbPlatGroup) Add(ctx context.Context, req *platgroup.AddReq) (res *platgroup.AddRes, err error) {
	res = new(platgroup.AddRes)
	res.PlatGroupModel, err = service.PlatGroup().AddPlatGroup(ctx, &req.PlatGroupAddInput)
	if err != nil {
		return
	}
	return
}

func (c *gbPlatGroup) Delete(ctx context.Context, req *platgroup.DeleteReq) (res *platgroup.DeleteRes, err error) {
	err = service.PlatGroup().DeletePlatGroup(ctx, &req.PlatGroupDeleteInput)
	if err != nil {
		return
	}

	res = new(platgroup.DeleteRes)
	return
}
