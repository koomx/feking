package feishu

import (
	"context"

	"github.com/gin-gonic/gin"
	"github.com/koomx/feking/server/global"
	feishuGlobal "github.com/koomx/feking/server/plugin/feishu/global"
	"github.com/koomx/feking/server/plugin/feishu/initialize"
	interfaces "github.com/koomx/feking/server/utils/plugin/v2"
)

var _ interfaces.Plugin = (*plugin)(nil)

var Plugin = new(plugin)

type plugin struct{}

func init() {
	interfaces.Register(Plugin)
}

func (p *plugin) Register(engine *gin.Engine) {
	feishuGlobal.GlobalConfig_.Url = global.GVA_CONFIG.Feishu.Url
	feishuGlobal.GlobalConfig_.Token = global.GVA_CONFIG.Feishu.Token
	ctx := context.Background()
	initialize.Api(ctx)
	initialize.Menu(ctx)
	initialize.Router(engine)
}
