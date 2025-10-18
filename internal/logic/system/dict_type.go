package system

import (
	"context"
	"gbsgf/internal/consts"
	"gbsgf/internal/dao"
	"gbsgf/internal/library/dict"
	"gbsgf/internal/library/gbsorm"
	"gbsgf/internal/model/entity"
	"gbsgf/internal/model/system"
	"gbsgf/internal/service"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
)

type sGbsgfDictType struct{}

func NewGbsgfDictType() *sGbsgfDictType {
	return &sGbsgfDictType{}
}

func init() {
	service.RegisterGbsgfDictType(NewGbsgfDictType())
}

// Tree 树
func (s *sGbsgfDictType) Tree(ctx context.Context) (list []*system.DictTypeTree, err error) {
	var (
		mod    = dao.GbsgfDictType.Ctx(ctx)
		models []*entity.GbsgfDictType
	)

	if err = mod.Order("sort asc,id asc").Scan(&models); err != nil {
		err = gerror.New(consts.ErrorORM)
		return
	}

	list = s.treeList(0, models)
	return
}

// Delete 删除
func (s *sGbsgfDictType) Delete(ctx context.Context, in *system.DictTypeDeleteInput) (err error) {
	var models *entity.GbsgfDictType
	if err = dao.GbsgfDictType.Ctx(ctx).Where("id", in.Id).Scan(&models); err != nil {
		return
	}

	if models == nil {
		err = gerror.New("数据不存在或已删除！")
		return
	}

	exist, err := dao.GbsgfDictData.Ctx(ctx).Where("type", models.Type).One()
	if err != nil {
		err = gerror.New(consts.ErrorORM)
		return err
	}
	if !exist.IsEmpty() {
		err = gerror.New("请先删除该字典类型下得所有字典数据！")
		return
	}

	pidExist, err := dao.GbsgfDictType.Ctx(ctx).Where("pid", models.Id).One()
	if err != nil {
		err = gerror.New(consts.ErrorORM)
		return err
	}

	if !pidExist.IsEmpty() {
		err = gerror.New("请先删除该字典类型下得所有子级类型！")
		return
	}

	_, err = dao.GbsgfDictType.Ctx(ctx).Where("id", in.Id).Delete()
	return
}

// Edit 修改/新增
func (s *sGbsgfDictType) Edit(ctx context.Context, in *system.DictTypeEditInput) (err error) {
	if err = gbsorm.IsUnique(ctx, &dao.GbsgfDictType, g.Map{dao.GbsgfDictType.Columns().Name: in.Name}, "名称已存在", in.Id); err != nil {
		return
	}

	// 修改
	if in.Id > 0 {
		if _, err = dao.GbsgfDictType.Ctx(ctx).Fields(system.DictTypeUpdateFields{}).WherePri(in.Id).Data(in).Update(); err != nil {
			err = gerror.New(consts.ErrorORM)
		}
		return
	}

	// 新增
	if _, err = dao.GbsgfDictType.Ctx(ctx).Fields(system.DictTypeInsertFields{}).Data(in).OmitEmptyData().Insert(); err != nil {
		err = gerror.New(consts.ErrorORM)
	}
	return
}

// TreeSelect 获取类型关系树选项
func (s *sGbsgfDictType) TreeSelect(ctx context.Context, in *system.DictTreeSelectInput) (list []*system.DictTypeTree, err error) {
	var (
		mod    = dao.GbsgfDictType.Ctx(ctx)
		models []*entity.GbsgfDictType
	)

	if err = mod.Order("pid asc,sort asc").Scan(&models); err != nil {
		err = gerror.New(consts.ErrorORM)
		return
	}

	list = s.treeList(0, models)
	list = append(list, s.BuiltinSelect()...)
	return
}

// BuiltinSelect 内置字典选项
func (s *sGbsgfDictType) BuiltinSelect() (list []*system.DictTypeTree) {
	top := &system.DictTypeTree{
		GbsgfDictType: entity.GbsgfDictType{
			Id:  dict.BuiltinId,
			Pid: 0,
		},
		Label: "内置字典",
		Value: dict.BuiltinId,
		Key:   dict.BuiltinId,
	}

	enums := &system.DictTypeTree{
		GbsgfDictType: entity.GbsgfDictType{
			Id:  dict.EnumsId,
			Pid: dict.BuiltinId,
		},
		Label: "枚举字典",
		Value: dict.EnumsId,
		Key:   dict.EnumsId,
	}

	for _, v := range dict.GetAllEnums() {
		children := &system.DictTypeTree{
			GbsgfDictType: entity.GbsgfDictType{
				Id:  v.Id,
				Pid: dict.EnumsId,
			},
			Label: v.Label,
			Value: v.Id,
			Key:   v.Id,
		}
		enums.Children = append(enums.Children, children)
	}

	fun := &system.DictTypeTree{
		GbsgfDictType: entity.GbsgfDictType{
			Id:  dict.FuncId,
			Pid: dict.BuiltinId,
		},
		Label: "方法字典",
		Value: dict.FuncId,
		Key:   dict.FuncId,
	}

	for _, v := range dict.GetAllFunc() {
		children := &system.DictTypeTree{
			GbsgfDictType: entity.GbsgfDictType{
				Id:  v.Id,
				Pid: dict.FuncId,
			},
			Label: v.Label,
			Value: v.Id,
			Key:   v.Id,
		}
		fun.Children = append(fun.Children, children)
	}

	top.Children = append(top.Children, enums, fun)
	list = append(list, top)
	return
}

// treeList 树状列表
func (s *sGbsgfDictType) treeList(pid int64, nodes []*entity.GbsgfDictType) (list []*system.DictTypeTree) {
	list = make([]*system.DictTypeTree, 0)
	for _, v := range nodes {
		if v.Pid == pid {
			item := new(system.DictTypeTree)
			item.GbsgfDictType = *v
			item.Label = v.Name
			item.Value = v.Id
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
