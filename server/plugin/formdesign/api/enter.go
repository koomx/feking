package api

import "github.com/koomx/feking/server/plugin/formdesign/service"

var (
	Api                = new(api)
	serviceDynamicForm = service.Service.DynamicForm
)

type api struct{ DynamicForm df }
