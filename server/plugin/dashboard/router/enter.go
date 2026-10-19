package router

import "github.com/koomx/feking/server/plugin/dashboard/api"

var (
	Router       = new(router)
	dashboardAPI = api.Api.Dashboard
)

type router struct {
	Dashboard dashboardRouter
}
