package crawler

import (
	"context"

	"github.com/gin-gonic/gin"
	"github.com/koomx/feking/server/plugin/crawler/initialize"
	"github.com/koomx/feking/server/plugin/crawler/service"
	interfaces "github.com/koomx/feking/server/utils/plugin/v2"
)

var _ interfaces.Plugin = (*plugin)(nil)

var Plugin = new(plugin)

type plugin struct{}

func init() {
	interfaces.Register(Plugin)
}

func (p *plugin) Register(engine *gin.Engine) {
	ctx := context.Background()
	initialize.Api(ctx)
	initialize.Menu(ctx)
	initialize.Gorm(ctx)
	initialize.Router(engine)
	service.EnsureApps()
	service.ApplyRuntime()
}
