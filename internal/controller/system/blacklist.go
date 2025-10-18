package system

import (
	"context"
	"gbsgf/api/system/blacklist"
	"gbsgf/internal/service"
)

var (
	Blacklist = cBlacklist{}
)

type cBlacklist struct{}

// 删除
func (c *cBlacklist) Delete(ctx context.Context, req *blacklist.DeleteReq) (res *blacklist.DeleteRes, err error) {
	err = service.GbsgfBlacklist().Delete(ctx, &req.BlacklistDeleteInput)
	return
}

// 更新
func (c *cBlacklist) Edit(ctx context.Context, req *blacklist.EditReq) (res *blacklist.EditRes, err error) {
	err = service.GbsgfBlacklist().Edit(ctx, &req.BlacklistEditInput)
	return
}

// 获取指定信息
func (c *cBlacklist) View(ctx context.Context, req *blacklist.ViewReq) (res *blacklist.ViewRes, err error) {
	data, err := service.GbsgfBlacklist().View(ctx, &req.BlacklistViewInput)
	if err != nil {
		return
	}

	res = new(blacklist.ViewRes)
	res.BlacklistViewModel = data
	return
}

// 查看列表
func (c *cBlacklist) List(ctx context.Context, req *blacklist.ListReq) (res *blacklist.ListRes, err error) {
	list, totalCount, err := service.GbsgfBlacklist().List(ctx, &req.BlacklistListInput)
	if err != nil {
		return
	}

	res = new(blacklist.ListRes)
	res.List = list
	res.PageRes.Pack(req, totalCount)
	return
}

// 更新黑名单状态
func (c *cBlacklist) Status(ctx context.Context, req *blacklist.StatusReq) (res *blacklist.StatusRes, err error) {
	err = service.GbsgfBlacklist().Status(ctx, &req.BlacklistStatusInput)
	return
}
