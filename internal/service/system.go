// ================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// You can delete these comments if you wish manually maintain this interface file.
// ================================================================================

package service

import (
	"context"
	"gbsgf/api/system/role"
	"gbsgf/internal/library/gbsorm/handler"
	"gbsgf/internal/model"
	"gbsgf/internal/model/entity"
	"gbsgf/internal/model/system"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/database/gredis"
	"github.com/gogf/gf/v2/net/ghttp"
)

type (
	IGbsgfBlacklist interface {
		// 删除
		Delete(ctx context.Context, in *system.BlacklistDeleteInput) (err error)
		// 修改/新增
		Edit(ctx context.Context, in *system.BlacklistEditInput) (err error)
		// 更新状态
		Status(ctx context.Context, in *system.BlacklistStatusInput) (err error)
		// 获取指定信息
		View(ctx context.Context, in *system.BlacklistViewInput) (res *system.BlacklistViewModel, err error)
		// 获取列表
		List(ctx context.Context, in *system.BlacklistListInput) (list []*system.BlacklistListModel, totalCount int, err error)
		// 变化加载
		VariableLoad(ctx context.Context, err error)
		// 加载黑名单
		Load(ctx context.Context)
		// VerifyRequest 验证请求的访问IP是否在黑名单，如果存在则返回错误
		VerifyRequest(r *ghttp.Request) (err error)
		// ClusterSync 集群同步
		ClusterSync(ctx context.Context, message *gredis.Message)
	}
	IGbsgfDictData interface {
		// 删除
		Delete(ctx context.Context, in *system.DictDataDeleteInput) error
		// 修改/新增
		Edit(ctx context.Context, in *system.DictDataEditInput) (err error)
		// 获取列表
		List(ctx context.Context, in *system.DictDataListInput) (list []*system.DictDataListModel, totalCount int, err error)
		// 获取指定类型的ID
		GetId(ctx context.Context, t string) (id int64, err error)
		// 获取指定ID的类型标识
		GetType(ctx context.Context, id int64) (types string, err error)
		// GetTypes 获取指定ID的所有类型标识，包含下级
		GetTypes(ctx context.Context, id int64) (types []string, err error)
		// 获取列表
		Select(ctx context.Context, in *system.DataSelectInput) (list system.DataSelectModel, err error)
	}
	IGbsgfDictType interface {
		// Tree 树
		Tree(ctx context.Context) (list []*system.DictTypeTree, err error)
		// Delete 删除
		Delete(ctx context.Context, in *system.DictTypeDeleteInput) (err error)
		// Edit 修改/新增
		Edit(ctx context.Context, in *system.DictTypeEditInput) (err error)
		// TreeSelect 获取类型关系树选项
		TreeSelect(ctx context.Context, in *system.DictTreeSelectInput) (list []*system.DictTypeTree, err error)
		// BuiltinSelect 内置字典选项
		BuiltinSelect() (list []*system.DictTypeTree)
	}
	IMenu interface {
		// Model Orm模型
		Model(ctx context.Context, option ...*handler.Option) *gdb.Model
		// Delete 删除
		Delete(ctx context.Context, in *system.MenuDeleteInput) (err error)
		// 验证菜单唯一属性
		VerifyUnique(ctx context.Context, in *system.VerifyUniqueInput) (err error)
		// 修改/新增
		Edit(ctx context.Context, in *system.MenuEditInput) (err error)
		// 获取菜单列表
		List(ctx context.Context, in *system.MenuListInput) (res *system.MenuListModel, err error)
		// 获取菜单列表
		GetMenuList(ctx context.Context) (res *role.DynamicRes, err error)
		// 获取登录成功后的细粒度权限
		LoginPermissions(ctx context.Context) (lists system.UserLoginPermissions, err error)
		// 获取菜单列表
		GetFastList(ctx context.Context) (res map[int64]*entity.GbsgfMenu, err error)
	}
	IRole interface {
		// 验证权限
		Verify(ctx context.Context, path string, method string) bool
		// 获取列表
		List(ctx context.Context, in *system.RoleListInput) (res *system.RoleListModel, totalCount int, err error)
		// 获取指定角色的名称
		GetName(ctx context.Context, id int64) (name string, err error)
		// 获取角色菜单权限
		GetPermissions(ctx context.Context, in *system.GetPermissionsInput) (res *system.GetPermissionsModel, err error)
		// 更改角色菜单权限
		UpdatePermissions(ctx context.Context, in *system.UpdatePermissionsInput) (err error)
		Edit(ctx context.Context, in *system.RoleEditInput) (err error)
		Delete(ctx context.Context, in *system.RoleDeleteInput) (err error)
		// 验证角色ID
		VerifyRoleId(ctx context.Context, id int64) (err error)
	}
	IUser interface {
		// 账号登录
		AccountLogin(ctx context.Context, in *system.AccountLoginInput) (res *system.LoginModel, err error)
		// 绑定用户上下文
		BindUserContext(ctx context.Context, claims *model.Identity) (err error)
		// 获取登录用户信息
		LoginUserInfo(ctx context.Context) (res *system.LoginUserInfoModel, err error)
		// 用户登录统计
		UserLoginStat(ctx context.Context, in *system.LoginUserStatInput) (res *system.LoginUserStatModel, err error)
		// UpdateProfile 更新用户资料
		UpdateProfile(ctx context.Context, in *system.UserUpdateProfileInput) (err error)
		// 修改登录密码
		UpdatePwd(ctx context.Context, in *system.UserUpdatePwdInput) (err error)
		// ResetPwd 重置密码
		ResetPwd(ctx context.Context, in *system.UserResetPwdInput) (err error)
		// 验证管理员唯一属性
		VerifyUnique(ctx context.Context, in *system.VerifyUniqueInput) (err error)
		// 删除用户
		Delete(ctx context.Context, in *system.UserDeleteInput) (err error)
		// VerifySuperId 验证是否为超管
		VerifySuperId(ctx context.Context, userId int64) bool
		// 修改/新增用户
		Edit(ctx context.Context, in *system.UserEditInput) (err error)
		// 获取用户信息
		View(ctx context.Context, in *system.UserViewInput) (res *system.UserViewModel, err error)
		// 获取用户列表
		List(ctx context.Context, in *system.UserListInput) (list []*system.UserListModel, totalCount int, err error)
	}
)

var (
	localGbsgfBlacklist IGbsgfBlacklist
	localGbsgfDictData  IGbsgfDictData
	localGbsgfDictType  IGbsgfDictType
	localMenu           IMenu
	localRole           IRole
	localUser           IUser
)

func GbsgfBlacklist() IGbsgfBlacklist {
	if localGbsgfBlacklist == nil {
		panic("implement not found for interface IGbsgfBlacklist, forgot register?")
	}
	return localGbsgfBlacklist
}

func RegisterGbsgfBlacklist(i IGbsgfBlacklist) {
	localGbsgfBlacklist = i
}

func GbsgfDictData() IGbsgfDictData {
	if localGbsgfDictData == nil {
		panic("implement not found for interface IGbsgfDictData, forgot register?")
	}
	return localGbsgfDictData
}

func RegisterGbsgfDictData(i IGbsgfDictData) {
	localGbsgfDictData = i
}

func GbsgfDictType() IGbsgfDictType {
	if localGbsgfDictType == nil {
		panic("implement not found for interface IGbsgfDictType, forgot register?")
	}
	return localGbsgfDictType
}

func RegisterGbsgfDictType(i IGbsgfDictType) {
	localGbsgfDictType = i
}

func Menu() IMenu {
	if localMenu == nil {
		panic("implement not found for interface IMenu, forgot register?")
	}
	return localMenu
}

func RegisterMenu(i IMenu) {
	localMenu = i
}

func Role() IRole {
	if localRole == nil {
		panic("implement not found for interface IRole, forgot register?")
	}
	return localRole
}

func RegisterRole(i IRole) {
	localRole = i
}

func User() IUser {
	if localUser == nil {
		panic("implement not found for interface IUser, forgot register?")
	}
	return localUser
}

func RegisterUser(i IUser) {
	localUser = i
}
