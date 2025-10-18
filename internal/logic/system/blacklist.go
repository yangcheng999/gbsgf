package system

import (
	"context"
	"gbsgf/internal/consts"
	"gbsgf/internal/dao"
	"gbsgf/internal/library/location"
	"gbsgf/internal/model/system"
	"gbsgf/internal/service"
	"gbsgf/utility/convert"
	"sync"

	"github.com/gogf/gf/v2/database/gredis"
	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"
	"github.com/gogf/gf/v2/os/gtime"
)

type sGbsgfBlacklist struct {
	sync.RWMutex
	list map[string]struct{}
}

func NewGbsgfBlacklist() *sGbsgfBlacklist {
	return &sGbsgfBlacklist{
		list: make(map[string]struct{}),
	}
}

func init() {
	service.RegisterGbsgfBlacklist(NewGbsgfBlacklist())
}

// 删除
func (s *sGbsgfBlacklist) Delete(ctx context.Context, in *system.BlacklistDeleteInput) (err error) {
	defer s.VariableLoad(ctx, err)
	_, err = dao.GbsgfBlacklist.Ctx(ctx).Where("id", in.Id).Delete()
	return
}

// 修改/新增
func (s *sGbsgfBlacklist) Edit(ctx context.Context, in *system.BlacklistEditInput) (err error) {
	defer s.VariableLoad(ctx, err)
	if in.Ip == "" {
		err = gerror.New("ip不能为空")
		return
	}

	// 修改
	if in.Id > 0 {
		_, err = dao.GbsgfBlacklist.Ctx(ctx).Where("id", in.Id).Data(in).Update()
		return
	}

	// 新增
	_, err = dao.GbsgfBlacklist.Ctx(ctx).Data(in).OmitEmptyData().Insert()
	return
}

// 更新状态
func (s *sGbsgfBlacklist) Status(ctx context.Context, in *system.BlacklistStatusInput) (err error) {
	defer s.VariableLoad(ctx, err)
	// 修改
	_, err = dao.GbsgfBlacklist.Ctx(ctx).Where("id", in.Id).Data("status", in.Status).Update()
	return
}

// 获取指定信息
func (s *sGbsgfBlacklist) View(ctx context.Context, in *system.BlacklistViewInput) (res *system.BlacklistViewModel, err error) {
	err = dao.GbsgfBlacklist.Ctx(ctx).Where("id", in.Id).Scan(&res)
	return
}

// 获取列表
func (s *sGbsgfBlacklist) List(ctx context.Context, in *system.BlacklistListInput) (list []*system.BlacklistListModel, totalCount int, err error) {
	mod := dao.GbsgfBlacklist.Ctx(ctx)
	cols := dao.GbsgfBlacklist.Columns()

	if in.Ip != "" {
		mod = mod.WhereLike(cols.Ip, "%"+in.Ip+"%")
	}

	if in.Remark != "" {
		mod = mod.WhereLike(cols.Remark, "%"+in.Remark+"%")
	}

	if in.Status > 0 {
		mod = mod.Where(cols.Status, in.Status)
	}

	if len(in.CreatedAt) == 2 {
		mod = mod.WhereBetween(cols.CreatedAt, gtime.New(in.CreatedAt[0]), gtime.New(in.CreatedAt[1]))
	}

	totalCount, err = mod.Count()
	if err != nil {
		return
	}

	if totalCount == 0 {
		return
	}

	if err = mod.Page(in.Page, in.PerPage).Order("id desc").Scan(&list); err != nil {
		return
	}
	return
}

// 变化加载
func (s *sGbsgfBlacklist) VariableLoad(ctx context.Context, err error) {
	if err == nil {
		s.Load(ctx)
		//TODO:集群通知
	}
}

// 加载黑名单
func (s *sGbsgfBlacklist) Load(ctx context.Context) {
	s.RLock()
	defer s.RUnlock()

	s.list = make(map[string]struct{})

	array, err := dao.GbsgfBlacklist.Ctx(ctx).
		Fields(dao.GbsgfBlacklist.Columns().Ip).
		Where(dao.GbsgfBlacklist.Columns().Status, consts.StatusEnabled).
		Array()
	if err != nil {
		g.Log().Errorf(ctx, "load blacklist fail：%+v", err)
		return
	}

	for _, v := range array {
		list := convert.IpFilterStrategy(v.String())
		if len(list) > 0 {
			for k := range list {
				s.list[k] = struct{}{}
			}
		}
	}
}

// VerifyRequest 验证请求的访问IP是否在黑名单，如果存在则返回错误
func (s *sGbsgfBlacklist) VerifyRequest(r *ghttp.Request) (err error) {
	if len(s.list) == 0 {
		return
	}

	if _, ok := s.list[location.GetClientIp(r)]; ok {
		err = gerror.NewCode(gcode.New(gcode.CodeServerBusy.Code(), "请求异常，已被封禁，如有疑问请联系管理员！", nil))
		return
	}
	return
}

// ClusterSync 集群同步
func (s *sGbsgfBlacklist) ClusterSync(ctx context.Context, message *gredis.Message) {
	s.Load(ctx)
}
