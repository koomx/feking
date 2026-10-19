package router

import (
	"github.com/gin-gonic/gin"
	"github.com/koomx/feking/server/plugin/region/api"
)

type RegionRouter struct{}

func (r RegionRouter) InitRouter(group *gin.RouterGroup) {
	regionApi := api.RegionApi{}
	group.GET("list", regionApi.List)
	group.GET("children", regionApi.Children)
	group.GET("get", regionApi.Get)
}
