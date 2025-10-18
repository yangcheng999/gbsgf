package area

import (
	"context"
	apiarea "gbsgf/api/area"
	"gbsgf/internal/service"
)

var (
	GbArea = gbArea{}
)

type gbArea struct{}

func (c *gbArea) QueryArea(ctx context.Context, req *apiarea.AreaReq) (res *apiarea.AreaRes, err error) {
	out, err := service.Area().QueryArea(ctx, &req.AreaReqInput)
	if err != nil {
		return
	}

	res = new(apiarea.AreaRes)
	res.AreaOut = out
	return
}

func (c *gbArea) Edit(ctx context.Context, req *apiarea.EditReq) (res *apiarea.EditRes, err error) {
	res = new(apiarea.EditRes)
	res.AreaModel, err = service.Area().Edit(ctx, &req.AreaEditInput)
	if err != nil {
		return
	}
	return
}

func (c *gbArea) Delete(ctx context.Context, req *apiarea.DeleteReq) (res *apiarea.DeleteRes, err error) {
	err = service.Area().Delete(ctx, &req.AreaDeleteInput)
	if err != nil {
		return
	}

	res = new(apiarea.DeleteRes)
	return
}
