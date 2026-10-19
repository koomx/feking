package initialize

import (
	"github.com/gin-gonic/gin"
	"github.com/koomx/feking/server/global"
	"github.com/koomx/feking/server/middleware"
	"github.com/koomx/feking/server/plugin/tendernews/router"
)

func Router(engine *gin.Engine) {
	private := engine.Group(global.GVA_CONFIG.System.RouterPrefix)
	private.Use(middleware.JWTAuth()).Use(middleware.CasbinHandler())
	router.NewsRouter{}.InitRouter(private.Group("tenderNews"))
}
