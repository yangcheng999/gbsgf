package system

import (
	"context"
	"gbsgf/api/system/role"
	"gbsgf/internal/service"
)

var (
	Role = cRole{}
)

type cRole struct{}

// 获取列表
func (c *cRole) List(ctx context.Context, req *role.ListReq) (res *role.ListRes, err error) {
	list, totalCount, err := service.Role().List(ctx, &req.RoleListInput)
	if err != nil {
		return
	}

	res = new(role.ListRes)
	res.RoleListModel = list
	res.PageRes.Pack(req, totalCount)
	return
}

// 修改角色
func (c *cRole) Edit(ctx context.Context, req *role.EditReq) (res *role.EditRes, err error) {
	err = service.Role().Edit(ctx, &req.RoleEditInput)
	return
}

// 删除
func (c *cRole) Delete(ctx context.Context, req *role.DeleteReq) (res *role.DeleteRes, err error) {
	err = service.Role().Delete(ctx, &req.RoleDeleteInput)
	return
}

// 动态路由
func (c *cRole) Dynamic(ctx context.Context, _ *role.DynamicReq) (res *role.DynamicRes, err error) {
	return service.Menu().GetMenuList(ctx)
}

// 获取指定角色权限
func (c *cRole) GetPermissions(ctx context.Context, req *role.GetPermissionsReq) (res *role.GetPermissionsRes, err error) {
	data, err := service.Role().GetPermissions(ctx, &req.GetPermissionsInput)
	if err != nil {
		return
	}

	res = new(role.GetPermissionsRes)
	res.GetPermissionsModel = data
	return
}

// 修改角色菜单权限
func (c *cRole) UpdatePermissions(ctx context.Context, req *role.UpdatePermissionsReq) (res *role.UpdatePermissionsRes, err error) {
	err = service.Role().UpdatePermissions(ctx, &req.UpdatePermissionsInput)
	return
}
