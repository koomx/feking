package api

import "github.com/koomx/feking/server/plugin/report/service"

type apiGroup struct{ Report reportAPI }

var API = new(apiGroup)

var (
	reportService = service.Service.Report
	configService = service.Service.Config
)
