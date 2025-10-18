package localplatform

import (
	"context"
	"gbsgf/api/platregion"
	"gbsgf/internal/service"
)

var (
	GbPlatRegion = gbPlatRegion{}
)

type gbPlatRegion struct{}

func (c *gbPlatRegion) QueryPlatRegion(ctx context.Context, req *platregion.PlatRegionReq) (res *platregion.PlatRegionRes, err error) {
	out, err := service.PlatRegion().QueryPlatRegion(ctx, &req.PlatRegionReqInput)
	if err != nil {
		return
	}

	res = new(platregion.PlatRegionRes)
	res.PlatRegionOut = out
	return
}

func (c *gbPlatRegion) Edit(ctx context.Context, req *platregion.AddReq) (res *platregion.AddRes, err error) {
	res = new(platregion.AddRes)
	res.PlatRegionModel, err = service.PlatRegion().AddPlatRegion(ctx, &req.PlatRegionAddInput)
	if err != nil {
		return
	}
	return
}

func (c *gbPlatRegion) Delete(ctx context.Context, req *platregion.DeleteReq) (res *platregion.DeleteRes, err error) {
	err = service.PlatRegion().DeletePlatRegion(ctx, &req.PlatRegionDeleteInput)
	if err != nil {
		return
	}

	res = new(platregion.DeleteRes)
	return
}

func (c *gbPlatRegion) ConfList(ctx context.Context, req *platregion.ListConfSubRegionReq) (res *platregion.ListConfSubRegionRes, err error) {
	res = &platregion.ListConfSubRegionRes{}
	res.List, err = service.PlatRegion().ConfList(ctx, &req.ConfSubRegionReqInput)
	return
}
