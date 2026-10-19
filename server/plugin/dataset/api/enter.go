package api

import "github.com/koomx/feking/server/plugin/dataset/service"

var (
	Api            = new(api)
	datasetService = service.Service.Dataset
)

type api struct {
	Dataset datasetAPI
}
