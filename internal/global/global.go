package global

import (
	"encoding/json"
	"gbsgf/internal/consts"
	"gbsgf/internal/model/gb"

	"github.com/gogf/gf/v2/errors/gerror"
)

// 在这里可以配置一些全局公用的变量
func BoolToInt(bVal bool) int {
	if bVal {
		return 1
	} else {
		return 0
	}
}

func ParseMediaPorts(jsonStr string) (*gb.MediaServerPorts, error) {
	//将mediaServer的ports属性Json反序列化
	mediaports := new(gb.MediaServerPorts)
	err := json.Unmarshal([]byte(jsonStr), mediaports)
	if err != nil {
		return nil, gerror.New("解析媒体服务端口失败：" + err.Error())
	}
	return mediaports, nil
}

// ====流ID的组装与解析====
func GetChannelType(deviceId string) int {
	len := len(deviceId)
	if len > 0 && len <= 8 {
		return consts.GChannelTypeRegion
	}
	if len == 20 {
		substr := deviceId[10:13] //11～13位
		if substr == "215" {
			return consts.GChannelTypeBSNS
		} else if substr == "216" {
			return consts.GChannelTypeVGroup
		}
	}
	return consts.GChannelTypeUndefined
}
