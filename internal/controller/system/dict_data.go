package system

import (
	"context"
	"gbsgf/api/system/dict"
	"gbsgf/internal/model/system"
	"gbsgf/internal/service"
)

var (
	DictData = cDictData{}
)

type cDictData struct{}

// 删除
func (c *cDictData) Delete(ctx context.Context, req *dict.DataDeleteReq) (res *dict.DataDeleteRes, err error) {
	err = service.GbsgfDictData().Delete(ctx, &req.DictDataDeleteInput)
	return
}

// 更新
func (c *cDictData) Edit(ctx context.Context, req *dict.DataEditReq) (res *dict.DataEditRes, err error) {
	err = service.GbsgfDictData().Edit(ctx, &req.DictDataEditInput)
	return
}

// 查看列表
func (c *cDictData) List(ctx context.Context, req *dict.DataListReq) (res *dict.DataListRes, err error) {
	list, totalCount, err := service.GbsgfDictData().List(ctx, &req.DictDataListInput)
	if err != nil {
		return
	}

	res = new(dict.DataListRes)
	res.List = list
	res.PageRes.Pack(req, totalCount)
	return
}

// 指定选项
func (c *cDictData) Select(ctx context.Context, req *dict.DataSelectReq) (res dict.DataSelectRes, err error) {
	list, err := service.GbsgfDictData().Select(ctx, &req.DataSelectInput)
	if err != nil {
		return
	}

	res = dict.DataSelectRes(list)
	return
}

// 多个选项
func (c *cDictData) Selects(ctx context.Context, req *dict.DataSelectsReq) (res dict.DataSelectsRes, err error) {
	res = make(dict.DataSelectsRes)
	for _, v := range req.Types {
		option, err := service.GbsgfDictData().Select(ctx, &system.DataSelectInput{Type: v})
		if err != nil {
			return nil, err
		}
		res[v] = option
	}
	return
}
