package system

import (
	"context"
	"gbsgf/internal/consts"
	"gbsgf/internal/dao"
	"gbsgf/internal/library/casbin"
	"gbsgf/internal/library/contexts"
	"gbsgf/internal/library/gbsorm"
	"gbsgf/internal/model/entity"
	"gbsgf/internal/model/system"
	"gbsgf/internal/service"
	"gbsgf/utility/convert"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
)

type sRole struct{}

func NewRole() *sRole {
	return &sRole{}
}

func init() {
	service.RegisterRole(NewRole())
}

// 验证权限
func (s *sRole) Verify(ctx context.Context, path, method string) bool {
	var (
		user = contexts.Get(ctx).User
		err  error
	)

	if user == nil {
		g.Log().Info(ctx, "admin Verify user = nil")
		return false
	}

	if contexts.VerifySuperAdmin(ctx) {
		return true
	}

	ok, err := casbin.Enforcer.Enforce(user.RoleKey, path, method)
	if err != nil {
		g.Log().Infof(ctx, "admin Verify Enforce err:%+v", err)
		return false
	}
	return ok
}

// 获取列表
func (s *sRole) List(ctx context.Context, in *system.RoleListInput) (res *system.RoleListModel, totalCount int, err error) {
	var (
		mod    = dao.GbsgfRole.Ctx(ctx)
		models []*entity.GbsgfRole
		roleId int64 = 0
	)

	// 非超管只能获取自己的角色信息
	if !contexts.VerifySuperAdmin(ctx) {
		roleId = contexts.GetRoleId(ctx)
		mod = mod.Where(dao.GbsgfRole.Columns().Id, roleId)
	}

	totalCount, err = mod.Count()
	if err != nil {
		err = gerror.New(consts.ErrorORM)
		return
	}

	if err = mod.Page(in.Page, in.PerPage).Order("sort asc, id asc").Scan(&models); err != nil {
		err = gerror.New(consts.ErrorORM)
		return
	}

	res = new(system.RoleListModel)
	res.List = models
	return
}

// 获取指定角色的名称
func (s *sRole) GetName(ctx context.Context, id int64) (name string, err error) {
	r, err := dao.GbsgfRole.Ctx(ctx).Fields("name").WherePri(id).Order("id desc").Value()
	if err != nil {
		err = gerror.New(consts.ErrorORM)
		return
	}
	return r.String(), nil
}

// 获取角色菜单权限
func (s *sRole) GetPermissions(ctx context.Context, in *system.GetPermissionsInput) (res *system.GetPermissionsModel, err error) {
	values, err := dao.GbsgfRoleMenu.Ctx(ctx).Fields("menu_id").Where("role_id", in.RoleId).Array()
	if err != nil {
		return
	}

	if len(values) == 0 {
		return
	}

	res = new(system.GetPermissionsModel)
	for i := 0; i < len(values); i++ {
		res.MenuIds = append(res.MenuIds, values[i].Int64())
	}
	return
}

// 更改角色菜单权限
func (s *sRole) UpdatePermissions(ctx context.Context, in *system.UpdatePermissionsInput) (err error) {
	err = dao.GbsgfRoleMenu.Transaction(ctx, func(ctx context.Context, tx gdb.TX) (err error) {
		if _, err = dao.GbsgfRoleMenu.Ctx(ctx).Where("role_id", in.RoleId).Delete(); err != nil {
			err = gerror.New(consts.ErrorORM)
			return
		}

		if in.MenuIds = convert.UniqueSlice(in.MenuIds); len(in.MenuIds) == 0 {
			return
		}

		list := make(g.List, 0, len(in.MenuIds))
		for _, v := range in.MenuIds {
			list = append(list, g.Map{
				"role_id": in.RoleId,
				"menu_id": v,
			})
		}

		if _, err = dao.GbsgfRoleMenu.Ctx(ctx).Data(list).OmitEmptyData().Insert(); err != nil {
			err = gerror.New(consts.ErrorORM)
			return
		}
		return
	})

	if err != nil {
		return
	}
	return casbin.Refresh(ctx)
}

func (s *sRole) Edit(ctx context.Context, in *system.RoleEditInput) (err error) {
	//in.Id用于排除自己
	if err = gbsorm.IsUnique(ctx, &dao.GbsgfRole, g.Map{dao.GbsgfRole.Columns().Name: in.Name}, "名称已存在", in.Id); err != nil {
		return
	}

	if err = gbsorm.IsUnique(ctx, &dao.GbsgfRole, g.Map{dao.GbsgfRole.Columns().Key: in.Key}, "编码已存在", in.Id); err != nil {
		return
	}

	// 修改
	if in.Id > 0 {
		// 更新数据
		_, err = dao.GbsgfRole.Ctx(ctx).Fields(system.RoleUpdateFields{}).WherePri(in.Id).Data(in).Update()
		if err != nil {
			err = gerror.New(consts.ErrorORM)
			return err
		}
		return
	}

	// 新增
	if _, err = dao.GbsgfRole.Ctx(ctx).Fields(system.RoleInsertFields{}).Data(in).OmitEmptyData().Insert(); err != nil {
		err = gerror.New(consts.ErrorORM)
		return
	}
	return
}

func (s *sRole) Delete(ctx context.Context, in *system.RoleDeleteInput) (err error) {
	var models *entity.GbsgfRole
	if err = dao.GbsgfRole.Ctx(ctx).Where("id", in.Id).Scan(&models); err != nil {
		return
	}

	if models == nil {
		return gerror.New("数据不存在或已删除！")
	}

	if models.Key == consts.SuperRoleKey {
		return gerror.New("超管角色禁止删除！")
	}

	has, err := dao.GbsgfRole.Ctx(ctx).Where("pid", models.Id).One()
	if err != nil {
		err = gerror.New(consts.ErrorORM)
		return
	}

	if !has.IsEmpty() {
		return gerror.New("请先删除该角色下得所有子级！")
	}

	if _, err = dao.GbsgfRole.Ctx(ctx).Where("id", in.Id).Delete(); err != nil {
		err = gerror.New(consts.ErrorORM)
	}
	return
}

// 验证角色ID
func (s *sRole) VerifyRoleId(ctx context.Context, id int64) (err error) {
	mb := contexts.GetUser(ctx)
	if mb == nil {
		err = gerror.New("用户信息获取失败！")
		return
	}

	exist, err := s.checkRoleIdExist(ctx, mb.RoleId)
	if !exist {
		err = gerror.New("验证角色信息失败！")
		return
	}

	return
}

// 获取所有下级角色ID
func (s *sRole) checkRoleIdExist(ctx context.Context, roleId int64) (exist bool, err error) {
	count, err := dao.GbsgfRole.Ctx(ctx).Count(dao.GbsgfRole.Columns().Id, roleId)
	if count == 0 || err != nil {
		return false, err
	}
	return true, nil
}
