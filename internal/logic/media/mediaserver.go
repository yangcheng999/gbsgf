// @Copyright  Copyright (c) 2025 YC
// @Author  YC <411249048@qq.com>
// @License MIT
package media

import (
	"context"
	"gbsgf/internal/dao"
	"gbsgf/internal/model/do"
	"gbsgf/internal/model/entity"
	"gbsgf/internal/model/gb"
	"gbsgf/internal/service"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/os/gtime"
	"github.com/jinzhu/copier"
)

// sMediaServer implements the service interface for media server operations.
type (
	sMediaServer struct{}
)

func init() {
	service.RegisterMediaServer(NewMediaServer())
}

func NewMediaServer() service.IMediaServer {
	return &sMediaServer{}
}

func checkMediaIdExists(ctx context.Context, mediaServerId string) (exists bool) {
	cols := dao.MediaServer.Columns()
	exists = false
	count, _ := dao.MediaServer.Ctx(ctx).Where(cols.ServerId, mediaServerId).Count()
	if count > 0 {
		exists = true
		return
	}
	return
}

// 修改/新增
func (s *sMediaServer) Edit(ctx context.Context, in *gb.GbMediaServerEditInput) (err error) {
	var dstMediaServer do.MediaServer
	cols := dao.MediaServer.Columns()
	devCols := dao.Device.Columns()

	if in.ServerID == "auto" {
		return gerror.New("流媒体ID不能为'auto'。")
	}

	err = copier.Copy(&dstMediaServer, in)
	if err != nil {
		return err
	}
	dstMediaServer.UpdateTime = gtime.Now().Format("Y-m-d H:i:s")

	// 修改
	if in.ID > 0 {
		//先查出当前信息
		var mediaServer *entity.MediaServer
		err = dao.MediaServer.Ctx(ctx).Where(cols.Id, in.ID).Scan(&mediaServer)
		if err != nil {
			return
		}
		_, err = dao.MediaServer.Ctx(ctx).Where(cols.Id, in.ID).Data(dstMediaServer).Update()
		if err == nil {
			if mediaServer.ServerId != dstMediaServer.ServerId {
				//服务ID发生了变更，相关联的设备服务ID也要修改
				dao.Device.Ctx(ctx).Where(devCols.MediaServerId, mediaServer.ServerId).
					Data(devCols.MediaServerId, dstMediaServer.ServerId).Update()
			}
		}
		return
	}

	if exists := checkMediaIdExists(ctx, in.ServerID); exists {
		return gerror.New("流媒体ID已存在。")
	}
	// 新增
	dstMediaServer.CreateTime = gtime.Now().Format("Y-m-d H:i:s")
	_, err = dao.MediaServer.Ctx(ctx).Data(dstMediaServer).Insert()
	return
}

func (s *sMediaServer) List(ctx context.Context) (list []*gb.GbMediaServerModel, err error) {
	err = dao.MediaServer.Ctx(ctx).Scan(&list)
	return
}

func (s *sMediaServer) GetOneByServerId(ctx context.Context, serverId string) (mediaServer *gb.GbMediaServerModel, err error) {
	cols := dao.MediaServer.Columns()
	err = dao.MediaServer.Ctx(ctx).Where(cols.ServerId, serverId).Scan(&mediaServer)
	return
}

// 删除
func (s *sMediaServer) Delete(ctx context.Context, in *gb.GbMediaServerDeleteInput) (err error) {
	cols := dao.MediaServer.Columns()
	_, err = dao.MediaServer.Ctx(ctx).Where(cols.Id, in.Id).Delete()
	return
}
