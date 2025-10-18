package system

import (
	"context"
	"gbsgf/internal/model"
	"gbsgf/internal/model/entity"
	"gbsgf/internal/model/form"

	"github.com/gogf/gf/v2/errors/gerror"
)

// 获取指定角色的菜单权限
type GetPermissionsInput struct {
	RoleId int64 `json:"id"`
}

type GetPermissionsModel struct {
	MenuIds []int64 `json:"menuIds"`
}

// 更新指定角色的菜单权限
type UpdatePermissionsInput struct {
	RoleId  int64   `json:"id"`
	MenuIds []int64 `json:"menuIds"`
}

// RoleDeleteInp 删除角色
type RoleDeleteInput struct {
	Id int64 `json:"id" v:"required"`
}

func (in *RoleDeleteInput) Filter(ctx context.Context) (err error) {
	if in.Id <= 0 {
		err = gerror.New("ID不能为空")
		return
	}

	return
}

// 获取列表
type RoleEditInput struct {
	entity.GbsgfRole
}

func (in *RoleEditInput) Filter(ctx context.Context) (err error) {
	if in.Name == "" {
		err = gerror.New("名称不能为空")
		return
	}

	if in.Key == "" {
		err = gerror.New("编码不能为空")
		return
	}

	return
}

// 修改数据字段过滤
type RoleUpdateFields struct {
	Id     int64  `json:"id"         description:"角色ID"`
	Name   string `json:"name"       description:"角色名称"`
	Key    string `json:"key"        description:"角色权限字符串"`
	Sort   int    `json:"sort"       description:"排序"`
	Status int    `json:"status"     description:"角色状态"`
}

// 新增数据字段过滤
type RoleInsertFields struct {
	Name   string `json:"name"       description:"角色名称"`
	Key    string `json:"key"        description:"角色权限字符串"`
	Sort   int    `json:"sort"       description:"排序"`
	Status int    `json:"status"     description:"角色状态"`
}

// RoleListInp 获取列表
type RoleListInput struct {
	form.PageReq
}

type RoleListModel struct {
	List []*entity.GbsgfRole `json:"list"`
}

// 查询列表
type RoleUserListInp struct {
	form.PageReq

	form.StatusReq
	Role      int    `json:"role"        dc:"角色ID"`
	Mobile    int    `json:"mobile"      dc:"手机号"`
	Username  string `json:"username"    dc:"用户名"`
	RealName  string `json:"realName"    dc:"真实姓名"`
	StartTime string `json:"start_time"  dc:"开始时间"`
	EndTime   string `json:"end_time"    dc:"结束时间"`
}

type RoleUserListModel []*UserListModel

// 查询角色菜单列表
type MenuRoleListInput struct {
	RoleId int64
}
type MenuRoleListModel struct {
	Menus       []*model.LabelTreeMenu `json:"menus"         dc:"菜单列表"`
	CheckedKeys []int64                `json:"checkedKeys"   dc:"选择的菜单ID"`
}
