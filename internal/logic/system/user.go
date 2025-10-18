package system

import (
	"context"
	"gbsgf/internal/consts"
	"gbsgf/internal/dao"
	"gbsgf/internal/library/contexts"
	"gbsgf/internal/library/gbsorm"
	"gbsgf/internal/library/gbsorm/hook"
	"gbsgf/internal/library/token"
	"gbsgf/internal/model"
	"gbsgf/internal/model/entity"
	"gbsgf/internal/model/system"
	"gbsgf/internal/service"
	"gbsgf/utility/simple"

	"github.com/gogf/gf/v2/crypto/gmd5"
	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
	"github.com/gogf/gf/v2/text/gstr"
	"github.com/gogf/gf/v2/util/grand"
)

type sUser struct{}

func NewUser() *sUser {
	return &sUser{}
}

func init() {
	service.RegisterUser(NewUser())
}

// 账号登录
func (s *sUser) AccountLogin(ctx context.Context, in *system.AccountLoginInput) (res *system.LoginModel, err error) {
	var guser *entity.GbsgfUser
	if err = dao.GbsgfUser.Ctx(ctx).Where("username", in.Username).Scan(&guser); err != nil {
		err = gerror.New(consts.ErrorORM)
		return
	}

	if guser == nil {
		err = gerror.New("账号不存在")
		return
	}

	res = new(system.LoginModel)
	res.Id = guser.Id
	res.Username = guser.Username
	if guser.Salt == "" {
		err = gerror.New("用户信息错误")
		return
	}

	if err = simple.CheckPassword(in.Password, guser.Salt, guser.PasswordHash); err != nil {
		return
	}

	if guser.Status != consts.StatusEnabled {
		err = gerror.New("账号已被禁用")
		return
	}

	res, err = s.handleLogin(ctx, guser)
	return
}

func (s *sUser) handleLogin(ctx context.Context, guser *entity.GbsgfUser) (res *system.LoginModel, err error) {
	role, err := s.getLoginRole(ctx, guser.RoleId)
	if err != nil {
		return nil, err
	}

	user := &model.Identity{
		Id:       guser.Id,
		RoleId:   role.Id,
		RoleKey:  role.Key,
		Username: guser.Username,
		RealName: guser.RealName,
		Avatar:   guser.Avatar,
		Email:    guser.Email,
		Mobile:   guser.Mobile,
		App:      consts.AppApi,
		LoginAt:  gtime.Now(),
	}

	lt, expires, err := token.Login(ctx, user)
	if err != nil {
		return nil, err
	}

	res = &system.LoginModel{
		Username: user.Username,
		Id:       user.Id,
		Token:    lt,
		Expires:  expires,
	}
	return
}

// 获取登录的角色
func (s *sUser) getLoginRole(ctx context.Context, roleId int64) (role *entity.GbsgfRole, err error) {
	if err = dao.GbsgfRole.Ctx(ctx).Fields("id, key, status").WherePri(roleId).Scan(&role); err != nil {
		err = gerror.New(consts.ErrorORM)
		return
	}

	if role == nil {
		err = gerror.New("角色不存在或已被删除")
		return
	}

	if role.Status != consts.StatusEnabled {
		err = gerror.New("角色已被禁用，如有疑问请联系管理员")
		return
	}

	return
}

// 绑定用户上下文
func (s *sUser) BindUserContext(ctx context.Context, claims *model.Identity) (err error) {
	//// 如果不想每次访问都重新加载用户信息，可以放开注释。但在本次登录未失效前，用户信息不会刷新
	// contexts.SetUser(ctx, claims)
	// return

	var guser *entity.GbsgfUser
	if err = dao.GbsgfUser.Ctx(ctx).WherePri(claims.Id).Scan(&guser); err != nil {
		err = gerror.New("获取用户信息失败，请稍后重试！")
		return
	}

	if guser == nil {
		err = gerror.New("账号不存在或已被删除！")
		return
	}

	if guser.Status != consts.StatusEnabled {
		err = gerror.New("账号已被禁用，如有疑问请联系管理员")
		return
	}

	role, err := s.getLoginRole(ctx, guser.RoleId)
	if err != nil {
		return err
	}

	user := &model.Identity{
		Id:       guser.Id,
		RoleId:   guser.RoleId,
		RoleKey:  role.Key,
		Username: guser.Username,
		RealName: guser.RealName,
		Avatar:   guser.Avatar,
		Email:    guser.Email,
		Mobile:   guser.Mobile,
		App:      claims.App,
		LoginAt:  claims.LoginAt,
	}

	contexts.SetUser(ctx, user)
	return
}

// 获取登录用户信息
func (s *sUser) LoginUserInfo(ctx context.Context) (res *system.LoginUserInfoModel, err error) {
	var userId = contexts.GetUserId(ctx)
	if userId <= 0 {
		err = gerror.New("用户身份异常，请重新登录！")
		return
	}

	if err = dao.GbsgfUser.Ctx(ctx).Hook(hook.UserInfo).WherePri(userId).Scan(&res); err != nil {
		err = gerror.New("获取用户信息失败，请稍后重试！")
		return
	}

	if res == nil {
		err = gerror.New("用户不存在！")
		return
	}

	// 细粒度权限
	permissions, err := service.Menu().LoginPermissions(ctx)
	if err != nil {
		return
	}
	res.Permissions = permissions

	// 登录统计
	stat, err := s.UserLoginStat(ctx, &system.LoginUserStatInput{UserId: userId})
	if err != nil {
		return
	}

	res.LoginUserStatModel = stat
	res.Mobile = gstr.HideStr(res.Mobile, 40, `*`)
	res.Email = gstr.HideStr(res.Email, 40, `*`)
	return
}

// 用户登录统计
func (s *sUser) UserLoginStat(ctx context.Context, in *system.LoginUserStatInput) (res *system.LoginUserStatModel, err error) {
	//TODO：
	return
}

// UpdateProfile 更新用户资料
func (s *sUser) UpdateProfile(ctx context.Context, in *system.UserUpdateProfileInput) (err error) {
	userId := contexts.Get(ctx).User.Id
	if userId <= 0 {
		err = gerror.New("获取用户信息失败！")
		return
	}

	var guser *entity.GbsgfUser
	if err = dao.GbsgfUser.Ctx(ctx).WherePri(userId).Scan(&guser); err != nil {
		err = gerror.New("获取用户信息失败，请稍后重试！")
		return
	}

	if guser == nil {
		err = gerror.New("用户信息不存在")
		return
	}

	cols := dao.GbsgfUser.Columns()
	update := g.Map{
		cols.Avatar:   in.Avatar,
		cols.RealName: in.RealName,
		cols.Birthday: in.Birthday,
		cols.Sex:      in.Sex,
		cols.Address:  in.Address,
	}

	if _, err = dao.GbsgfUser.Ctx(ctx).WherePri(userId).Data(update).Update(); err != nil {
		err = gerror.New("更新资料失败，请稍后重试！")
		return
	}
	return
}

// 修改登录密码
func (s *sUser) UpdatePwd(ctx context.Context, in *system.UserUpdatePwdInput) (err error) {
	var guser entity.GbsgfUser
	if err = dao.GbsgfUser.Ctx(ctx).WherePri(in.Id).Scan(&guser); err != nil {
		err = gerror.New("获取用户信息失败，请稍后重试！")
		return
	}

	if gmd5.MustEncryptString(in.OldPassword+guser.Salt) != guser.PasswordHash {
		err = gerror.New("原密码不正确")
		return
	}

	update := g.Map{
		dao.GbsgfUser.Columns().PasswordHash: gmd5.MustEncryptString(in.NewPassword + guser.Salt),
	}

	if _, err = dao.GbsgfUser.Ctx(ctx).WherePri(in.Id).Data(update).Update(); err != nil {
		err = gerror.New("更新登录密码失败，请稍后重试！")
		return
	}
	return
}

// ResetPwd 重置密码
func (s *sUser) ResetPwd(ctx context.Context, in *system.UserResetPwdInput) (err error) {
	var (
		guser *entity.GbsgfUser
	)

	if err = dao.GbsgfUser.Ctx(ctx).WherePri(in.Id).Scan(&guser); err != nil {
		err = gerror.New("获取用户信息失败，请稍后重试！")
		return
	}

	if guser == nil {
		err = gerror.New("用户信息不存在")
		return
	}

	update := g.Map{
		dao.GbsgfUser.Columns().PasswordHash: gmd5.MustEncryptString(in.Password + guser.Salt),
	}

	if _, err = dao.GbsgfUser.Ctx(ctx).WherePri(in.Id).Data(update).Update(); err != nil {
		err = gerror.New("用户密码重置失败，请稍后重试！")
		return
	}
	return
}

// 验证管理员唯一属性
func (s *sUser) VerifyUnique(ctx context.Context, in *system.VerifyUniqueInput) (err error) {
	if in.Where == nil {
		return
	}

	cols := dao.GbsgfUser.Columns()
	msgMap := g.MapStrStr{
		cols.Username: "用户名已存在，请换一个",
		cols.Email:    "邮箱已存在，请换一个",
		cols.Mobile:   "手机号已存在，请换一个",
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
		if err = gbsorm.IsUnique(ctx, &dao.GbsgfUser, g.Map{k: v}, message, in.Id); err != nil {
			return
		}
	}
	return
}

// 删除用户
func (s *sUser) Delete(ctx context.Context, in *system.UserDeleteInput) (err error) {
	if contexts.VerifySuperAdmin(ctx) {
		err = gerror.New("超管账号禁止删除！")
		return
	}

	var user *entity.GbsgfUser
	if err = dao.GbsgfUser.Ctx(ctx).WherePri(in.Id).Scan(&user); err != nil {
		err = gerror.New("获取用户信息失败，请稍后重试！")
		return
	}

	return g.DB().Transaction(ctx, func(ctx context.Context, tx gdb.TX) (err error) {
		if _, err = dao.GbsgfUser.Ctx(ctx).WherePri(in.Id).Delete(); err != nil {
			err = gerror.New("删除用户失败，请稍后重试！")
			return
		}

		// 这里如果需要，可以加入更多删除用户的相关处理
		// ...
		return
	})
}

// VerifySuperId 验证是否为超管
func (s *sUser) VerifySuperId(ctx context.Context, userId int64) bool {
	role := entity.GbsgfRole{}
	err := g.Model(gstr.Join([]string{dao.GbsgfRole.Table(), "r"}, " ")).
		LeftJoin(gstr.Join([]string{dao.GbsgfUser.Table(), "u"}, " "), "r.id=u.role_id").
		Fields("*").
		Where("u.id =?", userId).
		Scan(&role)
	if err != nil {
		return false
	}

	if role.Key == consts.SuperRoleKey {
		return true
	}
	return false
}

// 修改/新增用户
func (s *sUser) Edit(ctx context.Context, in *system.UserEditInput) (err error) {
	if in.Id > 0 {
		if s.VerifySuperId(ctx, in.Id) {
			err = gerror.New("超管账号禁止编辑！")
			return
		}
	}

	opUserId := contexts.GetUserId(ctx)
	if opUserId <= 0 {
		err = gerror.New("获取用户信息失败！")
		return
	}

	if in.Username == "" {
		err = gerror.New("帐号不能为空")
		return
	}

	cols := dao.GbsgfUser.Columns()
	err = s.VerifyUnique(ctx, &system.VerifyUniqueInput{
		Id: in.Id,
		Where: g.Map{
			cols.Username: in.Username,
			cols.Mobile:   in.Mobile,
			cols.Email:    in.Email,
		},
	})

	if err != nil {
		return
	}

	// 验证角色ID
	if err = service.Role().VerifyRoleId(ctx, in.RoleId); err != nil {
		return
	}

	//TODO: 头像
	// config, err := service.SysConfig().GetLogin(ctx)
	// if err != nil {
	// 	return
	// }

	// 修改
	if in.Id > 0 {
		if in.Password != "" {
			// 修改密码，需要获取到密码盐
			salt, err := dao.GbsgfUser.Ctx(ctx).Fields(cols.Salt).WherePri(in.Id).Value()
			if err != nil {
				err = gerror.New("获取用户信息失败，请稍后重试！")
				return err
			}
			if salt.IsEmpty() {
				err = gerror.New("该用户没有设置密码盐，请联系管理员！")
				return err
			}
			in.PasswordHash = gmd5.MustEncryptString(in.Password + salt.String())
		}

		return g.DB().Transaction(ctx, func(ctx context.Context, tx gdb.TX) (err error) {
			if _, err = dao.GbsgfUser.Ctx(ctx).WherePri(in.Id).Data(in).Update(); err != nil {
				err = gerror.New("修改用户信息失败，请稍后重试！")
				return
			}
			//TODO: 其他信息更新
			return
		})
	}

	// 新增用户时的额外属性
	var data system.UserAddInput
	data.UserEditInput = in
	data.Salt = grand.S(6)
	data.PasswordHash = gmd5.MustEncryptString(data.Password + data.Salt)

	// 默认头像
	// if data.Avatar == "" {
	// 	data.Avatar = config.Avatar
	// }

	return g.DB().Transaction(ctx, func(ctx context.Context, tx gdb.TX) (err error) {
		_, err = dao.GbsgfUser.Ctx(ctx).Data(data).OmitEmptyData().Insert()
		if err != nil {
			err = gerror.New("新增用户失败，请稍后重试！")
			return
		}

		return
	})
}

// 获取用户信息
func (s *sUser) View(ctx context.Context, in *system.UserViewInput) (res *system.UserViewModel, err error) {
	if err = dao.GbsgfUser.Ctx(ctx).Hook(hook.UserInfo).WherePri(in.Id).Scan(&res); err != nil {
		err = gerror.New("获取用户信息失败，请稍后重试！")
	}
	return
}

// 获取用户列表
func (s *sUser) List(ctx context.Context, in *system.UserListInput) (list []*system.UserListModel, totalCount int, err error) {
	mod := dao.GbsgfUser.Ctx(ctx)
	cols := dao.GbsgfUser.Columns()

	if in.Username != "" {
		mod = mod.WhereLike(cols.Username, "%"+in.Username+"%")
	}

	if in.RoleId > 0 {
		mod = mod.Where(cols.RoleId, in.RoleId)
	}

	if len(in.CreatedAt) == 2 {
		mod = mod.WhereBetween(cols.CreatedAt, gtime.New(in.CreatedAt[0]), gtime.New(in.CreatedAt[1]))
	}

	if err = mod.Hook(hook.UserInfo).Page(in.Page, in.PerPage).OrderDesc(cols.Id).ScanAndCount(&list, &totalCount, true); err != nil {
		err = gerror.New("获取用户列表失败！")
		return
	}

	return
}
