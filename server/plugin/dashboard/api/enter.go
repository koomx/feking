package api

import "github.com/koomx/feking/server/plugin/dashboard/service"

var (
	Api              = new(api)
	dashboardService = service.Service.Dashboard
	configService    = service.Service.Config
)

type api struct {
	Dashboard dashboardAPI
}
