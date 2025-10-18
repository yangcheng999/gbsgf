package system

import (
	"context"
	"errors"
	"gbsgf/internal/consts"
	"gbsgf/internal/dao"
	"gbsgf/internal/library/dict"
	"gbsgf/internal/model/system"
	"gbsgf/internal/service"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
)

type sGbsgfDictData struct{}

func NewGbsgfDictData() *sGbsgfDictData {
	return &sGbsgfDictData{}
}

func init() {
	service.RegisterGbsgfDictData(NewGbsgfDictData())
}

// 删除
func (s *sGbsgfDictData) Delete(ctx context.Context, in *system.DictDataDeleteInput) error {
	_, err := dao.GbsgfDictData.Ctx(ctx).Where("id", in.Id).Delete()
	if err != nil {
		err = gerror.New(consts.ErrorORM)
		return err
	}
	return nil
}

// 修改/新增
func (s *sGbsgfDictData) Edit(ctx context.Context, in *system.DictDataEditInput) (err error) {
	// 修改
	if in.Id > 0 {
		_, err = dao.GbsgfDictData.Ctx(ctx).Fields(system.DictDataUpdateFields{}).WherePri(in.Id).Data(in).Update()
		if err != nil {
			err = gerror.New(consts.ErrorORM)
			return err
		}
		return nil
	}

	// 新增
	in.Type, err = s.GetType(ctx, in.TypeID)
	if err != nil {
		err = gerror.New(consts.ErrorORM)
		return err
	}

	if in.Type == "" {
		return gerror.New("类型选择无效，请检查")
	}

	_, err = dao.GbsgfDictData.Ctx(ctx).Fields(system.DictDataInsertFields{}).Data(in).OmitEmptyData().Insert()
	if err != nil {
		err = gerror.New(consts.ErrorORM)
		return err
	}
	return nil
}

// 获取列表
func (s *sGbsgfDictData) List(ctx context.Context, in *system.DictDataListInput) (list []*system.DictDataListModel, totalCount int, err error) {
	mod := dao.GbsgfDictData.Ctx(ctx)
	// 类型ID
	if in.TypeID > 0 {
		types, err := s.GetTypes(ctx, in.TypeID)
		if err != nil {
			return list, totalCount, err
		}
		mod = mod.WhereIn("type", types)
	}

	if in.Type != "" {
		mod = mod.Where("type", in.Type)
	}

	if in.Value != "" {
		mod = mod.Where("value", in.Value)
	}

	if in.Label != "" {
		mod = mod.WhereLike("label", "%"+in.Label+"%")
	}

	if in.Status > 0 {
		mod = mod.Where("status", in.Status)
	}

	totalCount, err = mod.Count()
	if err != nil {
		err = gerror.New(consts.ErrorORM)
		return list, totalCount, err
	}

	if totalCount == 0 {
		return list, totalCount, nil
	}

	if err = mod.Page(in.Page, in.PerPage).Order("sort asc,id desc").Scan(&list); err != nil {
		err = gerror.New(consts.ErrorORM)
		return list, totalCount, err
	}

	for _, v := range list {
		v.TypeID, _ = s.GetId(ctx, v.Type)
	}
	return list, totalCount, err
}

// 获取指定类型的ID
func (s *sGbsgfDictData) GetId(ctx context.Context, t string) (id int64, err error) {
	m := dao.GbsgfDictType.Ctx(ctx).Fields("id").Where("type", t).Where("status", consts.StatusEnabled)
	val, err := m.Value()
	if err != nil {
		err = gerror.New(consts.ErrorORM)
		return 0, err
	}
	return val.Int64(), nil
}

// 获取指定ID的类型标识
func (s *sGbsgfDictData) GetType(ctx context.Context, id int64) (types string, err error) {
	m := dao.GbsgfDictType.Ctx(ctx).Fields("type").Where("id", id).Where("status", consts.StatusEnabled)
	val, err := m.Value()
	if err != nil {
		err = gerror.New(consts.ErrorORM)
		return types, err
	}
	return val.String(), nil
}

// GetTypes 获取指定ID的所有类型标识，包含下级
func (s *sGbsgfDictData) GetTypes(ctx context.Context, id int64) (types []string, err error) {
	columns, err := dao.GbsgfDictType.Ctx(ctx).Fields("type").
		Where("id", id).WhereOr("pid", id).Where("status", consts.StatusEnabled).
		Array()
	types = g.NewVar(columns).Strings()
	return
}

// 获取列表
func (s *sGbsgfDictData) Select(ctx context.Context, in *system.DataSelectInput) (list system.DataSelectModel, err error) {
	// 优先从内置字典中获取
	options, err := dict.GetOptions(ctx, in.Type)
	if err == nil {
		return options, nil
	}
	if !errors.Is(err, dict.NotExistKeyError) {
		return nil, err
	}

	mod := dao.GbsgfDictData.Ctx(ctx).Where("type", in.Type)
	if err = mod.Order("sort asc,id desc").Scan(&list); err != nil {
		err = gerror.New(consts.ErrorORM)
		return
	}

	for k, v := range list {
		list[k].Value = consts.ConvType(v.Value, v.ValueType)
		list[k].Key = list[k].Value
	}

	if len(list) == 0 {
		list = make(system.DataSelectModel, 0)
	}
	return
}
