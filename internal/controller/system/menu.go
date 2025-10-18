package system

import (
	"context"
	"gbsgf/api/system/menu"
	"gbsgf/internal/service"
)

// Menu 菜单
var (
	Menu = cMenu{}
)

type cMenu struct{}

// 删除
func (c *cMenu) Delete(ctx context.Context, req *menu.DeleteReq) (res *menu.DeleteRes, err error) {
	err = service.Menu().Delete(ctx, &req.MenuDeleteInput)
	return
}

// 更新
func (c *cMenu) Edit(ctx context.Context, req *menu.EditReq) (res *menu.EditRes, err error) {
	err = service.Menu().Edit(ctx, &req.MenuEditInput)
	return
}

// 获取列表
func (c *cMenu) List(ctx context.Context, req *menu.ListReq) (res menu.ListRes, err error) {
	res.MenuListModel, err = service.Menu().List(ctx, &req.MenuListInput)
	return
}
