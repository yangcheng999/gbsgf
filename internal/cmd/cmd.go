package cmd

import (
	"context"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"
	"github.com/gogf/gf/v2/os/gcmd"

	"gbsgf/internal/consts"
	"gbsgf/internal/controller/area"
	"gbsgf/internal/controller/catalog"
	"gbsgf/internal/controller/common"
	"gbsgf/internal/controller/device"
	"gbsgf/internal/controller/hello"
	"gbsgf/internal/controller/localplatform"
	"gbsgf/internal/controller/media"
	"gbsgf/internal/controller/platform"
	"gbsgf/internal/controller/system"
	"gbsgf/internal/controller/zlmwebhook"
	"gbsgf/internal/library/casbin"
	"gbsgf/internal/library/gbregion"
	"gbsgf/internal/service"
	"gbsgf/utility/gbs"
	"gbsgf/utility/gbs/cascade"
	"gbsgf/utility/simple"
)

var (
	Main = gcmd.Command{
		Name:  "main",
		Usage: "main",
		Brief: "start http server",
		Func: func(ctx context.Context, parser *gcmd.Parser) (err error) {
			//启动国标服务
			gbs, sClose := gbs.NewServer(ctx)
			defer sClose()
			//启动国标级联管理器
			mng, cClose := cascade.NewClientManager(ctx)
			mng.SetSubsProxy(gbs) //设置订阅代理
			defer cClose()
			//启动http服务
			s := g.Server()

			// 初始化请求前回调
			s.BindHookHandler("/*any", ghttp.HookBeforeServe, service.Hook().BeforeServe)

			// 请求响应结束后回调
			s.BindHookHandler("/*any", ghttp.HookAfterOutput, service.Hook().AfterOutput)

			// 注册全局中间件
			s.BindMiddleware("/*any", []ghttp.HandlerFunc{
				service.Middleware().Ctx,             // 初始化请求上下文，一般需要第一个进行加载，后续中间件存在依赖关系
				service.Middleware().CORS,            // 跨域中间件，自动处理跨域问题
				service.Middleware().Blacklist,       // IP黑名单中间件，如果请求IP被后台拉黑，所有请求将被拒绝
				service.Middleware().PreFilter,       // 请求输入预处理，api使用gf规范路由并且XxxReq结构体实现了validate.Filter接口即可隐式预处理
				service.Middleware().ResponseHandler, // HTTP响应预处理，在业务处理完成后，对响应结果进行格式化和错误过滤，将处理后的数据发送给请求方
			}...)

			//设置webHook前缀，先看配置有没有设置
			webHookPrefix := simple.RouterPrefix(ctx, consts.WebHookApi)
			s.Group(webHookPrefix, func(group *ghttp.RouterGroup) {
				group.Bind(
					zlmwebhook.ZLMWebHook,
				)
			})

			//设置API前缀，先看配置有没有设置
			urlPrefix := simple.RouterPrefix(ctx, consts.AppApi)
			s.Group(urlPrefix, func(group *ghttp.RouterGroup) {
				group.Bind(
					hello.Hello,
					common.Site,
					common.Login,
				)
				//在Middleware之前的路由不受影响
				group.Middleware(service.Middleware().ApiAuth)
				group.Bind(
					area.GbArea,
					device.GbDevice,
					device.GbChannel,
					catalog.GbCatalog,
					media.GbMediaServer,
					media.GbStreamProxy,
					localplatform.GbPlatChannel,
					localplatform.GbPlatGroup,
					localplatform.GbPlatRegion,
					platform.GbPlatform,
					platform.GbPlatformCh,
					system.Blacklist,
					system.Config,
					system.DictData,
					system.DictType,
					system.User,
					system.Menu,
					system.Role,
				)
			})

			// 初始化casbin权限
			casbin.InitEnforcer(ctx)
			loadErr := gbregion.LoadRegionConfig()
			if loadErr != nil {
				g.Log().Error(ctx, "LoadRegionConfig error:", loadErr)
			}

			s.Run()
			return nil
		},
	}
)
