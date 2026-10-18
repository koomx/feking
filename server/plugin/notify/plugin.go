package notify

import (
	"context"

	"github.com/gin-gonic/gin"
	"github.com/koomx/feking/server/global"
	notifyGlobal "github.com/koomx/feking/server/plugin/notify/global"
	"github.com/koomx/feking/server/plugin/notify/initialize"
	interfaces "github.com/koomx/feking/server/utils/plugin/v2"
)

var _ interfaces.Plugin = (*plugin)(nil)

var Plugin = new(plugin)

type plugin struct{}

func init() {
	interfaces.Register(Plugin)
}

func (p *plugin) Register(engine *gin.Engine) {
	notifyGlobal.GlobalConfig_.Url = global.GVA_CONFIG.DingDing.Url
	notifyGlobal.GlobalConfig_.Token = global.GVA_CONFIG.DingDing.Token
	notifyGlobal.GlobalConfig_.Secret = global.GVA_CONFIG.DingDing.Secret
	ctx := context.Background()
	initialize.Api(ctx)
	initialize.Menu(ctx)
	initialize.Router(engine)
}
