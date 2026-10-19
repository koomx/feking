package router

import "github.com/koomx/feking/server/plugin/dataset/api"

var (
	Router     = new(router)
	datasetAPI = api.Api.Dataset
)

type router struct {
	Dataset datasetRouter
}
