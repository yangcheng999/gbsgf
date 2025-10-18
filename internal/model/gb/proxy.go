package gb

import "gbsgf/internal/model/entity"

// 新增/修改流代理配置
type GbStreamProxyEditInput struct {
	ID            int    `json:"id" dc:"主键"`
	GbId          string `json:"gbId" v:"required|length:1,50" dc:"代理国标ID"`
	App           string `json:"app" v:"required|length:1,50" dc:"应用名称"`
	Stream        string `json:"stream" v:"required|length:1,50" dc:"流名称"`
	MediaServerID string `json:"mediaServerId" v:"required|length:1,255" dc:"媒体服务器ID"`
	Url           string `json:"url" v:"required|length:1,255" dc:"流地址"`
	TimeoutSec    int    `json:"timeoutSec" v:"min:0" dc:"超时时间(秒)"`
	RtpType       string `json:"rtpType" v:"in:UDP,TCP|length:1,10" dc:"RTP传输类型，默认UDP"`
	EnabledAudio  int    `json:"enabledAudio" v:"in:0,1" dc:"是否代理音频，0-否，1-是，默认0"`
	AutoClose     int    `json:"autoClose" v:"in:0,1" dc:"是否自动关闭, 不触发无人观看事件，0-否，1-是，默认1"`
	CreateTime    string `json:"createTime" v:"length:1,50" dc:"创建时间"`
	UpdateTime    string `json:"updateTime" v:"length:1,50" dc:"更新时间"`
	StreamKey     string `json:"streamKey" v:"length:1,255" dc:"流唯一键值，用于关闭"`
	Enabled       int    `json:"enabled" v:"in:0,1" dc:"是否启用，0-禁用，1-启用，默认1"`
}

// 查询结果记录
type GbStreamProxyModel struct {
	*entity.StreamProxys
}

// 删除设备输入参数
type GbStreamProxyDeleteInput struct {
	Id interface{} `json:"id" v:"required#ID不能为空" dc:"主键"`
}

type GbStreamProxyPlayInput struct {
	GbId string `json:"gbId" v:"required#ID不能为空" dc:"代理国标ID"`
}

type GbStreamProxyPlayOutput struct {
	Url string `json:"url" dc:"播放地址"`
}
