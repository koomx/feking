package dashboard

import (
	"context"
	"fmt"

	"github.com/koomx/feking/server/plugin/dashboard/initialize"
	dashboardService "github.com/koomx/feking/server/plugin/dashboard/service"
	interfaces "github.com/koomx/feking/server/utils/plugin/v2"
	"github.com/gin-gonic/gin"
)

var _ interfaces.Plugin = (*plugin)(nil)

var Plugin = new(plugin)

type plugin struct{}

func init() {
	interfaces.Register(Plugin)
}

func (p *plugin) Register(engine *gin.Engine) {
	ctx := context.Background()
	initialize.Gorm(ctx)
	if err := dashboardService.Service.Config.Load(ctx); err != nil {
		panic(fmt.Sprintf("dashboard runtime config load failed: %v", err))
	}
	initialize.Api(ctx)
	initialize.Menu(ctx)
	initialize.Router(engine)
	dashboardService.Service.Config.StartReloader(ctx)
}
