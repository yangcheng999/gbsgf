package system

import (
	"github.com/gogf/gf/v2/frame/g"
)

// 更新指定分组的配置
type UpdateConfigInput struct {
	Group string `json:"group"`
	List  g.Map  `json:"list"`
}

// 获取指定分组的配置
type GetConfigInput struct {
	Group string `json:"group"`
}

type GetConfigModel struct {
	List g.Map `json:"list"`
}
