package system

import (
	"context"
	"gbsgf/api/system/role"
	"gbsgf/internal/consts"
	"gbsgf/internal/dao"
	"gbsgf/internal/library/casbin"
	"gbsgf/internal/library/contexts"
	"gbsgf/internal/library/gbsorm"
	"gbsgf/internal/library/gbsorm/handler"
	"gbsgf/internal/model/entity"
	"gbsgf/internal/model/system"
	"gbsgf/internal/service"
	"gbsgf/utility/convert"
	"gbsgf/utility/validate"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/text/gstr"
	"github.com/gogf/gf/v2/util/gconv"
	"github.com/gogf/gf/v2/util/gmode"
)

type sMenu struct{}

func NewMenu() *sMenu {
	return &sMenu{}
}

func init() {
	service.RegisterMenu(NewMenu())
}

// Model Orm模型
func (s *sMenu) Model(ctx context.Context, option ...*handler.Option) *gdb.Model {
	return handler.Model(dao.GbsgfMenu.Ctx(ctx), option...)
}

// Delete 删除
func (s *sMenu) Delete(ctx context.Context, in *system.MenuDeleteInput) (err error) {
	exist, err := dao.GbsgfMenu.Ctx(ctx).Where("pid", in.Id).One()
	if err != nil {
		err = gerror.New(consts.ErrorORM)
		return err
	}
	if !exist.IsEmpty() {
		return gerror.New("请先删除该菜单下的所有菜单！")
	}
	_, err = dao.GbsgfMenu.Ctx(ctx).Where("id", in.Id).Delete()
	return
}

// 验证菜单唯一属性
func (s *sMenu) VerifyUnique(ctx context.Context, in *system.VerifyUniqueInput) (err error) {
	if in.Where == nil {
		return
	}

	cols := dao.GbsgfMenu.Columns()
	msgMap := g.MapStrStr{
		cols.Name:  "菜单编码已存在，请换一个",
		cols.Title: "菜单名称已存在，请换一个",
	}

	for k, v := range in.Where {
		if v == "" {
			continue
		}
		message, ok := msgMap[k]
		if !ok {
			err = gerror.Newf("字段 [ %v ] 未配置唯一属性验证", k)
			return
		}
		if err = gbsorm.IsUnique(ctx, &dao.GbsgfMenu, g.Map{k: v}, message, in.Id); err != nil {
			return
		}
	}
	return
}

// 修改/新增
func (s *sMenu) Edit(ctx context.Context, in *system.MenuEditInput) (err error) {
	// 验证唯一性
	err = s.VerifyUnique(ctx, &system.VerifyUniqueInput{
		Id: in.Id,
		Where: g.Map{
			dao.GbsgfMenu.Columns().Title: in.Title,
			dao.GbsgfMenu.Columns().Name:  in.Name,
		},
	})
	if err != nil {
		return
	}

	return g.DB().Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		in.Pid, in.Level, in.Tree, err = gbsorm.AutoUpdateTree(ctx, &dao.GbsgfMenu, in.Id, in.Pid)
		if err != nil {
			return err
		}

		if in.Id > 0 {
			if _, err = dao.GbsgfMenu.Ctx(ctx).Where("id", in.Id).Data(in).Update(); err != nil {
				err = gerror.New("修改菜单失败！")
				return err
			}
		} else {
			if _, err = dao.GbsgfMenu.Ctx(ctx).Data(in).OmitEmptyData().Insert(); err != nil {
				err = gerror.New("新增菜单失败！")
				return err
			}
		}

		return casbin.Refresh(ctx)
	})
}

// 获取菜单列表
func (s *sMenu) List(ctx context.Context, in *system.MenuListInput) (res *system.MenuListModel, err error) {
	var models []*entity.GbsgfMenu
	if err = dao.GbsgfMenu.Ctx(ctx).Order("sort asc,id desc").Scan(&models); err != nil {
		return
	}

	res = new(system.MenuListModel)
	res.List = s.treeList(0, models)
	return
}

// 生成NaiveUI菜单格式
func (s *sMenu) genNaiveMenus(menus []*system.MenuRouteSummary) (sources []*system.MenuRoute) {
	for _, men := range menus {
		var source = new(system.MenuRoute)
		source.Name = men.Name
		source.Path = men.Path
		source.Redirect = men.Redirect
		source.Component = men.Component
		source.Meta = &system.MenuRouteMeta{
			Title:      men.Title,
			Icon:       men.Icon,
			KeepAlive:  men.KeepAlive == 1,
			Hidden:     men.Hidden == 1,
			Sort:       men.Sort,
			AlwaysShow: men.AlwaysShow == 1,
			ActiveMenu: men.ActiveMenu,
			IsRoot:     men.IsRoot == 1,
			FrameSrc:   men.FrameSrc,
			//Permissions: men.Permissions,
			Affix: men.Affix == 1,
			Type:  men.Type,
		}
		if len(men.Children) > 0 {
			source.Children = append(source.Children, s.genNaiveMenus(men.Children)...)
		}
		sources = append(sources, source)
	}
	return
}

// 生成菜单树
func (s *sMenu) getChildrenList(menu *system.MenuRouteSummary, treeMap map[string][]*system.MenuRouteSummary) (err error) {
	menu.Children = treeMap[gconv.String(menu.Id)]
	for i := 0; i < len(menu.Children); i++ {
		if err = s.getChildrenList(menu.Children[i], treeMap); err != nil {
			return
		}
	}
	return
}

// 获取菜单列表
func (s *sMenu) GetMenuList(ctx context.Context) (res *role.DynamicRes, err error) {
	var (
		allMenus []*system.MenuRouteSummary
		menus    []*system.MenuRouteSummary
		treeMap  = make(map[string][]*system.MenuRouteSummary)
		mod      = dao.GbsgfMenu.Ctx(ctx).Where("status", consts.StatusEnabled).WhereIn("type", []int{1, 2})
	)

	// 非超管验证允许的菜单列表
	if !contexts.VerifySuperAdmin(ctx) {
		menuIds, err := dao.GbsgfRoleMenu.Ctx(ctx).Fields("menu_id").Where("role_id", contexts.GetRoleId(ctx)).Array()
		if err != nil {
			return nil, err
		}
		if len(menuIds) > 0 {
			pidList, err := dao.GbsgfMenu.Ctx(ctx).Fields("pid").WhereIn("id", menuIds).Group("pid").Array()
			if err != nil {
				return nil, err
			}
			if len(pidList) > 0 {
				menuIds = append(pidList, menuIds...)
			}
		}
		mod = mod.Where("id", menuIds)
	}

	if err = mod.Order("sort asc,id desc").Scan(&allMenus); err != nil || len(allMenus) == 0 {
		return
	}

	// 生产环境下隐藏一些菜单
	if gmode.IsProduct() {
		newMenus := make([]*system.MenuRouteSummary, 0)
		devMenus := []string{"Develops", "doc"} // 如果你还有其他需要在生产环境隐藏的菜单，将菜单别名加入即可
		for _, menu := range allMenus {
			if !validate.InSlice(devMenus, menu.Name) {
				newMenus = append(newMenus, menu)
			}
		}
		allMenus = newMenus
	}

	for _, v := range allMenus {
		treeMap[gconv.String(v.Pid)] = append(treeMap[gconv.String(v.Pid)], v)
	}

	menus = treeMap["0"]
	for i := 0; i < len(menus); i++ {
		err = s.getChildrenList(menus[i], treeMap)
	}

	res = new(role.DynamicRes)
	res.List = append(res.List, s.genNaiveMenus(menus)...)
	return
}

// 获取登录成功后的细粒度权限
func (s *sMenu) LoginPermissions(ctx context.Context) (lists system.UserLoginPermissions, err error) {
	type Permissions struct {
		Permissions string `json:"permissions"`
	}

	var (
		allPermissions []*Permissions
		mod            = dao.GbsgfMenu.Ctx(ctx).Fields("permissions").Where("status", consts.StatusEnabled).Where("permissions != ?", "")
	)

	// 非超管验证允许的菜单列表
	if !contexts.VerifySuperAdmin(ctx) {
		menuIds, err := dao.GbsgfRoleMenu.Ctx(ctx).Fields("menu_id").Where("role_id", contexts.GetRoleId(ctx)).Array()
		if err != nil {
			return nil, err
		}
		mod = mod.Where("id", menuIds)
	}

	if err = mod.Scan(&allPermissions); err != nil {
		return
	}

	// 无权限
	if len(allPermissions) == 0 {
		lists = append(lists, "value")
		return
	}

	for _, v := range allPermissions {
		for _, p := range gstr.Explode(`,`, v.Permissions) {
			lists = append(lists, p)
		}
	}

	lists = convert.UniqueSlice(lists)
	return
}

// 树状列表
func (s *sMenu) treeList(pid int64, nodes []*entity.GbsgfMenu) (list []*system.MenuTree) {
	list = make([]*system.MenuTree, 0)
	for _, v := range nodes {
		if v.Pid == pid {
			item := new(system.MenuTree)
			item.GbsgfMenu = *v
			item.Label = v.Title
			item.Key = v.Id

			child := s.treeList(v.Id, nodes)
			if len(child) > 0 {
				item.Children = child
			}
			list = append(list, item)
		}
	}
	return
}

// 获取菜单列表
func (s *sMenu) GetFastList(ctx context.Context) (res map[int64]*entity.GbsgfMenu, err error) {
	var models []*entity.GbsgfMenu
	if err = dao.GbsgfMenu.Ctx(ctx).Scan(&models); err != nil {
		return
	}

	res = make(map[int64]*entity.GbsgfMenu, len(models))
	for _, v := range models {
		res[v.Id] = v
	}
	return
}
