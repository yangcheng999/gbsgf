package system

import (
	"context"
	"gbsgf/internal/consts"
	"gbsgf/internal/model/entity"
	"gbsgf/internal/model/form"
	"gbsgf/utility/validate"

	"github.com/gogf/gf/v2/errors/gerror"
)

// 修改/新增黑名单数据
type BlacklistEditInput struct {
	entity.GbsgfBlacklist
}

type BlacklistEditModel struct{}

// 删除黑名单类型
type BlacklistDeleteInput struct {
	Id interface{} `json:"id" v:"required#黑名单ID不能为空" dc:"黑名单ID"`
}

type BlacklistDeleteModel struct{}

// 获取信息
type BlacklistViewInput struct {
	Id int64 `json:"id" v:"required#黑名单ID不能为空" dc:"黑名单ID"`
}

type BlacklistViewModel struct {
	entity.GbsgfBlacklist
}

// 获取列表
type BlacklistListInput struct {
	form.PageReq

	form.StatusReq
	Ip        string  `json:"ip"  dc:"IP"`
	Remark    string  `json:"remark"  dc:"备注"`
	CreatedAt []int64 `json:"createdAt"  dc:"创建时间"`
}

func (in *BlacklistListInput) Filter(ctx context.Context) (err error) {
	return
}

type BlacklistListModel struct {
	entity.GbsgfBlacklist
}

// 更新状态
type BlacklistStatusInput struct {
	entity.GbsgfBlacklist
}

func (in *BlacklistStatusInput) Filter(ctx context.Context) (err error) {
	if in.Id <= 0 {
		err = gerror.New("ID不能为空")
		return
	}

	if in.Status <= 0 {
		err = gerror.New("状态不能为空")
		return
	}

	if !validate.InSlice(consts.StatusSlice, in.Status) {
		err = gerror.New("状态不正确")
		return
	}
	return
}

type BlacklistStatusModel struct{}
