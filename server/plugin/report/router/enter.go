package router

import "github.com/koomx/feking/server/plugin/report/api"

type routerGroup struct{ Report reportRouter }

var Router = new(routerGroup)

var reportAPI = api.API.Report
