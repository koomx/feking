package initialize

import (
	"github.com/gin-gonic/gin"
	"github.com/koomx/feking/server/global"
	"github.com/koomx/feking/server/plugin/wechat/router"
)

func Router(engine *gin.Engine) {
	public := engine.Group(global.GVA_CONFIG.System.RouterPrefix)
	router.RouterGroupApp.InitWechatRouter(public.Group("wechat"))
}
