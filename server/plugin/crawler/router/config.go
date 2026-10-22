package router

import (
	"github.com/gin-gonic/gin"
	"github.com/koomx/feking/server/plugin/crawler/api"
)

type CrawlerRouter struct{}

func (s *CrawlerRouter) InitRouter(Router *gin.RouterGroup) {
	configApi := api.ApiGroupApp.Api
	Router.GET("redis", configApi.Redis)
	Router.GET("config", configApi.Get)
	Router.GET("config/default", configApi.Default)
	Router.PUT("config", configApi.Save)
	Router.GET("site/source", configApi.SiteSources)
	Router.GET("site", configApi.Sites)
	Router.POST("site/import", configApi.ImportSites)
	Router.PUT("site", configApi.SaveSite)
	Router.GET("category", configApi.Categories)
	Router.POST("category", configApi.CreateCategory)
	Router.PUT("category", configApi.UpdateCategory)
	Router.DELETE("category", configApi.DeleteCategory)
	Router.GET("tag", configApi.Tags)
	Router.POST("tag", configApi.CreateTag)
	Router.PUT("tag", configApi.UpdateTag)
	Router.DELETE("tag", configApi.DeleteTag)
	Router.GET("page/stat", configApi.PageStat)
	Router.GET("page", configApi.PageList)
	Router.GET("page/detail", configApi.PageGet)
	Router.PUT("page/process", configApi.PageProcess)
	Router.DELETE("page", configApi.PageDelete)
	Router.GET("page/site", configApi.PageSites)
	Router.POST("page", configApi.PageSave)
	Router.GET("label", configApi.Labels)
	Router.POST("label", configApi.CreateLabel)
	Router.PUT("label", configApi.UpdateLabel)
	Router.DELETE("label", configApi.DeleteLabel)
	Router.GET("atlas", configApi.AtlasList)
	Router.POST("atlas", configApi.AtlasSave)
	Router.PUT("atlas", configApi.AtlasSave)
	Router.DELETE("atlas", configApi.AtlasDelete)
	Router.GET("map", configApi.MapList)
	Router.POST("map", configApi.MapSave)
	Router.PUT("map", configApi.MapSave)
	Router.DELETE("map", configApi.MapDelete)
	Router.GET("node-config", configApi.NodeConfigGet)
	Router.PUT("node-config", configApi.NodeConfigSave)
	Router.DELETE("node-config", configApi.NodeConfigDelete)
	Router.POST("schedule/start", configApi.StartSchedule)
	Router.GET("runtime", configApi.RuntimeComponents)
	Router.GET("runtime/node", configApi.RuntimeNodes)
	Router.GET("runtime/node/detail", configApi.RuntimeNode)
}
