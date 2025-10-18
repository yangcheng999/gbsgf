// @Copyright  Copyright (c) 2025 YC
// @Author  YC <411249048@qq.com>
// @License MIT
package cascade

import (
	"gbsgf/internal/consts"
	"gbsgf/internal/model/entity"
	"gbsgf/internal/model/gb"
	"gbsgf/internal/service"
	"gbsgf/utility/gbs/common"
	"gbsgf/utility/gbs/sip"

	"github.com/gogf/gf/v2/frame/g"
)

type MessageCatalogRequestBody struct {
	CmdType  string `xml:"CmdType"`
	SN       int64  `xml:"SN"`
	DeviceID string `xml:"DeviceID"`
}

func (c *Client) reportCatalog(sipctx *sip.Context) {
	var (
		chList     []*entity.PlatChannel
		regionList []*entity.PlatRegion
		grpList    []*gb.PlatGroupReportModel
		err        error
	)
	var (
		channelNum int = 0
	)

	//先回复200 OK
	sipctx.String(sip.StatusOK, "OK")

	g.Log().Info(c.ctx, "recieved catalog request:", sipctx.Request.StartLine())
	var msg MessageCatalogRequestBody
	if err := sip.XMLDecode(sipctx.Request.Body(), &msg); err != nil {
		g.Log().Info(c.ctx, "reportCatalog XMLDecode err", err)
		sipctx.String(sip.StatusBadRequest, common.ErrXMLDecode.Error())
		return
	}

	chList, grpList, regionList, err =
		service.PlatformCh().GetReportInfoByPlatID(c.ctx, c.platformInfo.ID)
	if err != nil {
		g.Log().Error(c.ctx, "查询设备列表失败", err)
		sipctx.String(sip.StatusServerInternalError, "查询设备列表失败")
		return
	}

	platModel, err := service.Platform().GetOneByID(c.ctx, c.platformInfo.ID)
	if err != nil {
		g.Log().Error(c.ctx, "查询平台信息失败", err)
		sipctx.String(sip.StatusServerInternalError, "查询平台信息失败")
		return
	}

	//先传区划
	items := make([]*common.GBChannel, 0)
	for _, v := range regionList {
		items = append(items, &common.GBChannel{
			DeviceID: v.Code,
			Name:     v.Name,
		})
	}
	//再报分组
	for _, v := range grpList {
		if v.GroupType == consts.BSNSGroupType {
			//业务分组
			items = append(items, &common.GBChannel{
				DeviceID: v.Code,
				Name:     v.Name,
				ParentID: platModel.ServerGbId, //业务分组设置父ID为平台ID
			})
		} else {
			//虚拟组织
			if v.ParentType == consts.BSNSGroupType {
				//父节点是业务分组
				items = append(items, &common.GBChannel{
					DeviceID:        v.Code,
					Name:            v.Name,
					BusinessGroupID: v.BusinessGroupCode,
				})
			} else {
				//父节点也是虚拟组织
				items = append(items, &common.GBChannel{
					DeviceID:        v.Code,
					Name:            v.Name,
					BusinessGroupID: v.BusinessGroupCode,
					ParentID:        v.ParentCode,
				})
			}

		}
	}

	//TODO: 通道分批上报
	for _, ch := range chList {
		items = append(items, &common.GBChannel{
			DeviceID:     ch.CustomDeviceId,
			Name:         ch.CustomName,
			Manufacturer: ch.CustomManufacturer,
			Model:        ch.CustomModel,
			Owner:        ch.CustomOwner,
			CivilCode:    ch.CustomCivilCode,
			Address:      ch.CustomAddress,
			Parental:     ch.CustomParental,
			ParentID:     ch.CustomParentId,
			RegisterWay:  ch.CustomRegisterWay,
			Secrecy:      ch.CustomSecrecy,
			Status:       ch.CustomStatus, //TODO：在线状态和下级映射同步
		})
	}

	channelNum = len(items)

	// 构建需要编码的数据
	data := common.MessageDeviceListResponse{
		CmdType:  sip.CmdTypeCatalog,
		SN:       msg.SN,
		DeviceID: msg.DeviceID,
		SumNum:   channelNum,
		Item:     items,
	}

	// 编码为XML
	result, err := sip.XMLEncode(data)
	if err != nil {
		g.Log().Error(c.ctx, "XML编码失败", err)
		return
	}

	g.Log().Info(c.ctx, "send catalog info:", result)
	tx, err := c.wrapRequest(sip.MethodMessage, &sip.ContentTypeXML, result)
	_, err = sipResponse(tx)
	if err != nil {
		g.Log().Error(c.ctx, "发送目录信息回复失败", err)
		return
	}
}
