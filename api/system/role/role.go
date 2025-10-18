package role

import (
	"gbsgf/internal/model/form"
	"gbsgf/internal/model/system"

	"github.com/gogf/gf/v2/frame/g"
)

// ListReq 查询列表
type ListReq struct {
	g.Meta `path:"/role/list" method:"get" tags:"角色" summary:"获取角色列表"`
	system.RoleListInput
}

type ListRes struct {
	*system.RoleListModel
	form.PageRes
}

// DynamicReq 动态路由
type DynamicReq struct {
	g.Meta `path:"/role/dynamic" method:"get" tags:"角色" summary:"获取动态路由" description:"获取登录用户动态路由"`
}

type DynamicRes struct {
	List []*system.MenuRoute `json:"list"   description:"数据列表"`
}

type UpdatePermissionsReq struct {
	g.Meta `path:"/role/updatePermissions" method:"post" tags:"角色" summary:"编辑角色菜单权限"`
	system.UpdatePermissionsInput
}

type UpdatePermissionsRes struct{}

type GetPermissionsReq struct {
	g.Meta `path:"/role/getPermissions" method:"get" tags:"角色" summary:"获取指定角色权限"`
	system.GetPermissionsInput
}

type GetPermissionsRes struct {
	*system.GetPermissionsModel
}

// EditReq 修改/新增角色
type EditReq struct {
	g.Meta `path:"/role/edit" method:"post" tags:"角色" summary:"修改/新增角色"`
	system.RoleEditInput
}

type EditRes struct{}

// DeleteReq 删除角色
type DeleteReq struct {
	g.Meta `path:"/role/delete" method:"post" tags:"角色" summary:"删除角色"`
	system.RoleDeleteInput
}

type DeleteRes struct{}
