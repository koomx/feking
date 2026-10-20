package router

import (
	"github.com/gin-gonic/gin"
	"github.com/koomx/feking/server/plugin/crawl/api"
)

type CrawlRouter struct{}

func (s *CrawlRouter) InitRouter(Router *gin.RouterGroup) {
	crawlApi := api.ApiGroupApp.Api
	Router.GET("task", crawlApi.Get)
	Router.PUT("task", crawlApi.Save)
	Router.POST("run", crawlApi.Run)
	Router.GET("page", crawlApi.Pages)
}
