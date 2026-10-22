package router

import (
	"github.com/gin-gonic/gin"
	"github.com/koomx/feking/server/plugin/discovery/api"
)

func Init(group *gin.RouterGroup, a *api.Api) {
	group.GET("ready", a.Ready)
	group.GET("app", a.Apps)
	group.GET("query", a.Query)
	group.POST("app", a.RegisterApp)
	group.PUT("app", a.SetApp)
	group.DELETE("app", a.DeleteApp)
	group.GET("env", a.Envs)
	group.POST("env", a.CreateEnv)
	group.DELETE("env", a.DeleteEnv)
	group.GET("region", a.Regions)
	group.POST("region", a.CreateRegion)
	group.DELETE("region", a.DeleteRegion)
	group.GET("instance", a.Nodes)
	group.POST("instance", a.RegisterInstance)
	group.PUT("instance", a.RenewInstance)
	group.DELETE("instance", a.CancelInstance)
	group.GET("simulator", a.Simulators)
	group.POST("simulator", a.StartSimulators)
	group.DELETE("simulator", a.StopSimulator)
}
