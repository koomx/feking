package router

import "github.com/koomx/feking/server/plugin/flow/api"

var (
	Router  = new(router)
	apiFlow = api.Api.Flow
)

type router struct{ Flow flow }
