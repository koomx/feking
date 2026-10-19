package initialize

import (
	"github.com/koomx/feking/server/global"
	"github.com/koomx/feking/server/middleware"
	"github.com/koomx/feking/server/plugin/formdesign/router"
	"github.com/gin-gonic/gin"
)

func Router(engine *gin.Engine) {
	public := engine.Group(global.GVA_CONFIG.System.RouterPrefix).Group("")
	public.Use()
	private := engine.Group(global.GVA_CONFIG.System.RouterPrefix).Group("")
	private.Use(middleware.JWTAuth()).Use(middleware.CasbinHandler())
	router.Router.DynamicForm.Init(public, private)
}
