package middleware

import (
	"github.com/gogf/gf/v2/net/ghttp"
)

// Blacklist IP黑名单限制中间件
func (s *sMiddleware) Blacklist(r *ghttp.Request) {
	//TODO:
	// if err := service.SysBlacklist().VerifyRequest(r); err != nil {
	// 	response.JsonExit(r, gerror.Code(err).Code(), err.Error())
	// }
	r.Middleware.Next()
}
