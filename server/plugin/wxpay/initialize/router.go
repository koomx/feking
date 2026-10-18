package initialize

import (
	"github.com/gin-gonic/gin"
	"github.com/koomx/feking/server/global"
	"github.com/koomx/feking/server/middleware"
	"github.com/koomx/feking/server/plugin/wxpay/router"
)

func Router(engine *gin.Engine) {
	public := engine.Group(global.GVA_CONFIG.System.RouterPrefix)
	private := engine.Group(global.GVA_CONFIG.System.RouterPrefix)
	private.Use(middleware.JWTAuth()).Use(middleware.CasbinHandler())
	router.RouterGroupApp.InitWxpayRouter(private.Group("wxpay"))
	router.RouterGroupApp.InitWxpayPublicRouter(public.Group("wxpay"))
}
