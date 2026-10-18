package wechat

import (
	"context"

	"github.com/gin-gonic/gin"
	"github.com/koomx/feking/server/global"
	wechatGlobal "github.com/koomx/feking/server/plugin/wechat/global"
	"github.com/koomx/feking/server/plugin/wechat/initialize"
	"github.com/koomx/feking/server/plugin/wechat/jobs"
	interfaces "github.com/koomx/feking/server/utils/plugin/v2"
	"go.uber.org/zap"
)

var _ interfaces.Plugin = (*plugin)(nil)

var Plugin = new(plugin)

type plugin struct{}

func init() {
	interfaces.Register(Plugin)
}

func (p *plugin) Register(engine *gin.Engine) {
	wechatGlobal.GlobalConfig.ID = global.GVA_CONFIG.Wechat.ProjectID
	wechatGlobal.GlobalConfig.DB = global.GVA_DB
	wechatGlobal.GlobalConfig.Log = global.GVA_LOG
	ctx := context.Background()
	initialize.Api(ctx)
	initialize.Menu(ctx)
	if global.GVA_REDIS != nil {
		wechatGlobal.GlobalConfig.Rdb = global.GVA_REDIS
		initialize.InitWechatConfig()
		jobs.CronInit()
	} else {
		zap.L().Warn("未启用 Redis，微信插件只注册菜单和路由")
	}
	initialize.Router(engine)
}
