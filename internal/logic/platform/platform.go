package platform

import (
	"context"
	"gbsgf/internal/dao"
	"gbsgf/internal/model/do"
	"gbsgf/internal/model/entity"
	"gbsgf/internal/model/gb"
	"gbsgf/internal/service"
	"gbsgf/utility/gbs"
	"gbsgf/utility/gbs/cascade"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
	"github.com/jinzhu/copier"
)

type (
	sPlatform struct{}
)

func init() {
	service.RegisterPlatform(NewPlatform())
}

func NewPlatform() service.IPlatform {
	return &sPlatform{}
}

// 检查端口有没有被占用
func (s *sPlatform) checkClientPortInUse(ctx context.Context, in *gb.GbCascadedPlatformEditInput) (inUse bool, err error) {
	var (
		list []*gb.GbPlatformModel
		conf gbs.SipConfig
	)
	inUse = false
	g.Cfg().MustGet(ctx, "sip").Scan(&conf)
	if in.ClientPort == 0 {
		//随机端口
		inUse = false
		return
	}

	//是否和本级监听端口冲突
	if in.ClientPort == conf.Port {
		inUse = true
		err = gerror.New("ClientPort in used")
		return
	}

	//是否和当前的其他上级冲突
	cols := dao.CascadedPlatform.Columns()
	mod := dao.CascadedPlatform.Ctx(ctx)

	err = mod.WhereNot(cols.Id, in.ID).Scan(&list)
	if err != nil {
		return
	}

	for _, item := range list {
		if item.ClientPort != 0 && item.ClientPort == in.ClientPort {
			inUse = true
			err = gerror.New("ClientPort in used")
			return
		}
	}
	return
}

// 修改/新增
func (s *sPlatform) Edit(ctx context.Context, in *gb.GbCascadedPlatformEditInput) (err error) {
	cols := dao.CascadedPlatform.Columns()
	if in.ServerGbId == "" {
		err = gerror.New("平台ID不能为空")
		return
	}

	_, err = s.checkClientPortInUse(ctx, in)
	if err != nil {
		return err
	}

	var dstPlatform do.CascadedPlatform
	err = copier.Copy(&dstPlatform, in)
	if err != nil {
		return err
	}
	dstPlatform.UpdateTime = gtime.Now().Format("Y-m-d H:i:s")

	// 修改
	if in.ID > 0 {
		_, err = dao.CascadedPlatform.Ctx(ctx).Where(cols.Id, in.ID).Data(dstPlatform).Update()
		//更新国标服务模块
		cascade.MgrInstance().EditPlatform(in)
		return
	}

	// 新增
	dstPlatform.CreateTime = gtime.Now().Format("Y-m-d H:i:s")
	_, err = dao.CascadedPlatform.Ctx(ctx).Data(dstPlatform).OmitEmptyData().Insert()
	return
}

func (c *sPlatform) List(ctx context.Context, in *gb.ListPlatformInput) (list []*gb.GbPlatformModel, totalCount int, err error) {
	mod := dao.CascadedPlatform.Ctx(ctx)
	cols := dao.CascadedPlatform.Columns()

	if in.ServerGbId != "" {
		mod = mod.Where(cols.ServerGbId, in.ServerGbId)
	}

	if in.Name != "" {
		mod = mod.WhereLike(cols.Name, "%"+in.Name+"%")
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

// 删除
func (s *sPlatform) Delete(ctx context.Context, in *gb.GbPlatformDeleteInput) (err error) {
	cols := dao.CascadedPlatform.Columns()
	_, err = dao.CascadedPlatform.Ctx(ctx).Where(cols.Id, in.Id).Delete()
	return
}

func (c *sPlatform) GetAll(ctx context.Context) (list []*gb.GbPlatformModel, err error) {
	mod := dao.CascadedPlatform.Ctx(ctx)
	if err = mod.Scan(&list); err != nil {
		return
	}
	return
}

func (c *sPlatform) GetOneByGbID(ctx context.Context, gbID string) (model *gb.GbPlatformModel, err error) {
	var plat entity.CascadedPlatform
	err = dao.CascadedPlatform.Ctx(ctx).Where(dao.CascadedPlatform.Columns().ServerGbId, gbID).
		Scan(&plat)
	if err != nil {
		return nil, err
	}

	model = &gb.GbPlatformModel{}
	model.CascadedPlatform = &plat
	return model, nil
}

func (c *sPlatform) GetOneByID(ctx context.Context, id uint64) (model *gb.GbPlatformModel, err error) {
	var plat entity.CascadedPlatform
	err = dao.CascadedPlatform.Ctx(ctx).Where(dao.CascadedPlatform.Columns().Id, id).
		Scan(&plat)
	if err != nil {
		return nil, err
	}

	model = &gb.GbPlatformModel{}
	model.CascadedPlatform = &plat
	return model, nil
}
