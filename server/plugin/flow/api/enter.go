package api

import "github.com/koomx/feking/server/plugin/flow/service"

var (
	Api         = new(api)
	flowService = service.Service.Flow
)

type api struct{ Flow FlowApi }
