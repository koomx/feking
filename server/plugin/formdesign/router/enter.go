package router

import "github.com/koomx/feking/server/plugin/formdesign/api"

var (
	Router         = new(router)
	apiDynamicForm = api.Api.DynamicForm
)

type router struct{ DynamicForm df }
