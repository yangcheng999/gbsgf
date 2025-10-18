package device

import (
	"context"
	apichan "gbsgf/api/channel"
	"gbsgf/internal/model/gb"
	"gbsgf/internal/service"
)

var (
	GbChannel = gbChannel{}
)

type gbChannel struct{}

func (c *gbChannel) List(ctx context.Context, req *apichan.ListReq) (res *apichan.ListRes, err error) {

	list, totalCount, err := service.Channel().List(ctx, &req.ListChannelInput)
	if err != nil {
		return
	}

	res = new(apichan.ListRes)
	res.List = list
	res.PageRes.Pack(req, totalCount)
	return
}

func (c *gbChannel) GetOneChannel(ctx context.Context, req *apichan.GetOneReq) (res *apichan.GetOneRes, err error) {
	model, err := service.Channel().GetOneChannel(ctx, req.Id)
	res = new(apichan.GetOneRes)
	res.Model = model
	return
}

func (c *gbChannel) ChannelPlay(ctx context.Context, req *apichan.ChannnelPlayReq) (res *apichan.ChannnelPlayRes, err error) {
	palyModel, err := service.Channel().ChannelPlay(ctx, &req.GbChannelPlayInput)
	res = new(apichan.ChannnelPlayRes)
	res.GbChannelPlayModel = palyModel
	return
}

func (c *gbChannel) SubscribeMobilePosition(ctx context.Context, req *apichan.MobilePositionSubscribeReq) (res *apichan.MobilePositionSubscribeRes, err error) {
	//更新数据库状态
	service.Channel().SubscribeMobilePosition(ctx, &req.GbSubsMobilePositionInput)

	res = new(apichan.MobilePositionSubscribeRes)
	res.GbSubsMobilePositionOutput = &gb.GbSubsMobilePositionOutput{
		Result: false,
	}
	if err == nil {
		res.GbSubsMobilePositionOutput.Result = true
	}
	return
}

func (c *gbChannel) PtzCtrl(ctx context.Context, req *apichan.PTZReq) (res *apichan.PTZRes, err error) {
	//更新数据库状态
	err = service.Channel().PtzCtrl(ctx, &req.GbChannelPTZInput)
	return
}

func (c *gbChannel) PlaybackStop(ctx context.Context, req *apichan.PlaybackCtrStop) (res *apichan.PlaybackCtrRes, err error) {
	return
}

func (c *gbChannel) PlaybackPause(ctx context.Context, req *apichan.PlaybackCtrPause) (res *apichan.PlaybackCtrRes, err error) {
	return
}

func (c *gbChannel) PlaybackResume(ctx context.Context, req *apichan.PlaybackCtrResume) (res *apichan.PlaybackCtrRes, err error) {
	return
}

func (c *gbChannel) PlaybackSeek(ctx context.Context, req *apichan.PlaybackCtrSeek) (res *apichan.PlaybackCtrRes, err error) {
	return
}

func (c *gbChannel) PlaybackSpeed(ctx context.Context, req *apichan.PlaybackCtrSpeed) (res *apichan.PlaybackCtrRes, err error) {
	return
}
