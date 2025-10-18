package system

import (
	"context"
	"gbsgf/api/system/dict"
	"gbsgf/internal/service"
)

var (
	DictType = cDictType{}
)

type cDictType struct{}

// 树
func (c *cDictType) Tree(ctx context.Context, _ *dict.TypeTreeReq) (res *dict.TypeTreeRes, err error) {
	res = new(dict.TypeTreeRes)
	res.List, err = service.GbsgfDictType().Tree(ctx)
	return
}

// 删除
func (c *cDictType) Delete(ctx context.Context, req *dict.TypeDeleteReq) (res *dict.TypeDeleteRes, err error) {
	err = service.GbsgfDictType().Delete(ctx, &req.DictTypeDeleteInput)
	return
}

// 更新
func (c *cDictType) Edit(ctx context.Context, req *dict.TypeEditReq) (res *dict.TypeEditRes, err error) {
	err = service.GbsgfDictType().Edit(ctx, &req.DictTypeEditInput)
	return
}
