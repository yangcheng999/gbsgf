// @Copyright  Copyright (c) 2025 YC
// @Author  YC <411249048@qq.com>
// @License MIT
package media

import (
	"context"
	"fmt"
	"gbsgf/internal/consts"
	"gbsgf/internal/dao"
	"gbsgf/internal/model/do"
	"gbsgf/internal/model/entity"
	"gbsgf/internal/model/gb"
	"gbsgf/internal/service"
	"gbsgf/utility/zlm"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
	"github.com/jinzhu/copier"
)

type (
	sStreamProxy struct{}
)

func init() {
	service.RegisterStreamProxy(NewStreamProxy())
}

func NewStreamProxy() service.IStreamProxy {
	return &sStreamProxy{}
}

func (s *sStreamProxy) List(ctx context.Context) (list []*gb.GbStreamProxyModel, err error) {
	err = dao.StreamProxys.Ctx(ctx).Scan(&list)
	return
}

// 修改/新增
func (s *sStreamProxy) Edit(ctx context.Context, in *gb.GbStreamProxyEditInput) (err error) {
	var streamProxy do.StreamProxys
	cols := dao.StreamProxys.Columns()

	err = copier.Copy(&streamProxy, in)
	if err != nil {
		return err
	}
	streamProxy.UpdateTime = gtime.Now().Format("Y-m-d H:i:s")

	// 修改
	if in.ID > 0 {
		_, err = dao.StreamProxys.Ctx(ctx).Where(cols.Id, in.ID).Data(streamProxy).Update()
		return
	}

	// 新增
	streamProxy.CreateTime = gtime.Now().Format("Y-m-d H:i:s")
	_, err = dao.StreamProxys.Ctx(ctx).Data(streamProxy).OmitEmptyData().Insert()
	return
}

// 通过国标ID查询设备
func (s *sStreamProxy) GetOneByGbID(ctx context.Context, gbID string) (out *gb.GbStreamProxyModel, err error) {
	var proxy entity.StreamProxys
	err = dao.StreamProxys.Ctx(ctx).Where(dao.StreamProxys.Columns().GbId, gbID).Scan(&proxy)
	if err != nil {
		return out, err
	}

	out = &gb.GbStreamProxyModel{}
	out.StreamProxys = &proxy
	return out, nil
}

// 删除
func (s *sStreamProxy) Delete(ctx context.Context, in *gb.GbStreamProxyDeleteInput) (err error) {
	cols := dao.StreamProxys.Columns()
	_, err = dao.StreamProxys.Ctx(ctx).Where(cols.Id, in.Id).Delete()
	return
}

func (s *sStreamProxy) ChannelPlay(ctx context.Context, in *gb.GbStreamProxyPlayInput) (playModel *gb.GbStreamProxyPlayOutput, err error) {
	//负载均衡获取的流媒体服务信息
	var (
		rtpType int
		zlmErr  error
	)
	cols := dao.StreamProxys.Columns()

	proxyModel, err := s.GetOneByGbID(ctx, in.GbId)
	if proxyModel == nil {
		g.Log().Error(ctx, "代理信息获取失败", err)
		return nil, gerror.New("代理信息获取失败" + err.Error())
	}

	//这里的MediaServerId一定是有值的且不是auto，所以总会获取到固定的流媒体
	lbMediaServer, err := service.NodeManager().GetLoadBalanceOneByServerId(ctx, proxyModel.MediaServerId)

	if lbMediaServer == nil {
		g.Log().Error(ctx, "流媒体服务获取失败", err)
		return nil, gerror.New("流媒体服务获取失败" + err.Error())
	}

	msModelInput := &gb.GbMediaServerPlayInput{
		Ports: lbMediaServer.Ports,
		Model: lbMediaServer.Model,
	}

	getResp, zlmErr := service.NodeManager().GetStreamProxy(ctx, msModelInput, &zlm.GetStreamProxyRequest{
		Key: proxyModel.StreamKey,
	})

	if zlmErr != nil {
		//没查找到代理流
		autoClose := proxyModel.AutoClose != 0
		if proxyModel.RtpType == "UDP" {
			rtpType = 1
		} else {
			rtpType = 0
		}

		addResp, err := service.NodeManager().AddStreamProxy(ctx, msModelInput, &zlm.AddStreamProxyRequest{
			Vhost:      consts.StreamVHost,
			App:        proxyModel.App,
			Stream:     proxyModel.Stream,
			URL:        proxyModel.Url,
			RTPType:    rtpType,
			TimeoutSec: float32(proxyModel.TimeoutSec),
			AutoClose:  autoClose,
			EnableRTMP: true,
		})

		if err != nil {
			//到这里失败，才算失败
			g.Log().Error(ctx, "创建代理服务失败", err)
			return nil, gerror.New("创建代理服务失败" + err.Error())
		}

		g.Log().Info(ctx, "代理服务返回结果: Key =", addResp.Data.Key, "Code:", addResp.Code, "Msg:", addResp.Msg)

		//更新代理流Key信息，用于查找和删除
		_, err = dao.StreamProxys.Ctx(ctx).Where(cols.Id, proxyModel.Id).Data(do.StreamProxys{
			StreamKey: addResp.Data.Key,
		}).Update()
	} else {
		g.Log().Info(ctx, "查找到流信息: key =", proxyModel.StreamKey, "Status:",
			getResp.Data.Status, "LiveSecs:", getResp.Data.LiveSecs, "RePullCount:", getResp.Data.RePullCount)
	}

	playModel = &gb.GbStreamProxyPlayOutput{
		// 暂且先填流媒体流地址
		Url: fmt.Sprintf("http://%s:%d/%s/%s.live.flv", lbMediaServer.Model.StreamIp, lbMediaServer.Ports.HTTP,
			proxyModel.App, proxyModel.Stream),
	}
	return
}
