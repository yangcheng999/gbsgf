package consts

import (
	"gbsgf/internal/model"
)

func init() {

}

const (
	HTTPContentTypeXml    = "text/xml"
	HTTPContentTypeHtml   = "text/html"
	HTTPContentTypeStream = "text/event-stream"
	HTTPContentTypeJson   = "application/json"
)

// HTTP请求方式选项
var HTTPMethodOptions = []*model.Option{}

const (
	HTTPHandlerTime50          = "< 50"
	HTTPHandlerTime200         = "< 200"
	HTTPHandlerTime200To500    = "BETWEEN 200 AND 500"
	HTTPHandlerTime500To1000   = "BETWEEN 500 AND 1000"
	HTTPHandlerTime1000To10000 = "BETWEEN 1000 AND 10000"
	HTTPHandlerTime10000UP     = "> 10000"
)

// HTTP处理耗时选项
var HTTPHandlerTimeOptions = []*model.Option{}

// HTTP接口状态码选项
var HTTPApiCodeOptions = []*model.Option{}
