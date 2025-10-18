package device

import (
	"context"
	apidev "gbsgf/api/device"
	"gbsgf/internal/model/gb"
	"gbsgf/internal/service"

	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/errors/gerror"
)

var (
	GbDevice = gbDevice{}
)

type gbDevice struct{}

// 删除
func (c *gbDevice) Delete(ctx context.Context, req *apidev.DeleteReq) (res *apidev.DeleteRes, err error) {
	err = service.Device().Delete(ctx, &req.GbDeviceDeleteInput)
	return
}

// 更新
func (c *gbDevice) Edit(ctx context.Context, req *apidev.EditReq) (res *apidev.EditRes, err error) {
	err = service.Device().Edit(ctx, &req.GbDeviceEditInput)
	return
}

func (c *gbDevice) GetOne(ctx context.Context, req *apidev.GetOneReq) (res *apidev.GetOneRes, err error) {
	return nil, gerror.NewCode(gcode.CodeNotImplemented)
}

func (c *gbDevice) GetOneByDeviceId(ctx context.Context, req *apidev.GetOneByDeviceIdReq) (res *apidev.GetOneRes, err error) {
	res = &apidev.GetOneRes{}
	res.Model, err = service.Device().GetOneByGbID(ctx, req.DeviceId)
	return
}

func (c *gbDevice) List(ctx context.Context, req *apidev.ListReq) (res *apidev.ListRes, err error) {
	list, totalCount, err := service.Device().List(ctx, &req.ListDeviceInput)
	if err != nil {
		return
	}

	res = new(apidev.ListRes)
	res.List = list
	res.PageRes.Pack(req, totalCount)
	return
}

// 通道查询
func (c *gbDevice) QueryChannel(ctx context.Context, req *apidev.QueryChannelReq) (res *apidev.QueryChannelRes, err error) {
	err = service.Device().QueryChannel(ctx, &req.GbDeviceQueryChannelInput)
	return
}

func (c *gbChannel) SubscribeCatalog(ctx context.Context, req *apidev.CatalogSubscribeReq) (res *apidev.CatalogSubscribeRes, err error) {
	//更新数据库状态
	service.Device().SubscribeCatalog(ctx, &req.GbSubsCatalogInput)

	res = new(apidev.CatalogSubscribeRes)
	res.GbSubsCatalogOutput = &gb.GbSubsCatalogOutput{
		Result: false,
	}
	if err == nil {
		res.GbSubsCatalogOutput.Result = true
	}
	return
}

func (c *gbDevice) UpdateDeviceArea(ctx context.Context, req *apidev.UpdateDeviceAreaReq) (res *apidev.UpdateDeviceAreaRes, err error) {
	err = service.Device().UpdateDeviceArea(ctx, &req.UpdateDeviceAreaInput)
	if err != nil {
		return
	}
	res = new(apidev.UpdateDeviceAreaRes)
	return
}
