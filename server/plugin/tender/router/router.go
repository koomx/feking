package router

import (
	"github.com/gin-gonic/gin"
	"github.com/koomx/feking/server/plugin/tender/api"
)

type TenderRouter struct{}

func (r TenderRouter) InitRouter(group *gin.RouterGroup) {
	tenderApi := api.TenderApi{}
	group.GET("list", tenderApi.List)
	group.GET("stats", tenderApi.Stats)
	group.GET("get", tenderApi.Get)
	group.GET("byRegion", tenderApi.ByRegion)
	group.GET("export", tenderApi.Export)
	group.GET("template", tenderApi.Template)
	group.POST("import", tenderApi.Import)
	group.POST("", tenderApi.Create)
	group.PUT("", tenderApi.Update)
	group.DELETE("", tenderApi.Delete)
}
