package router

import (
	"github.com/gin-gonic/gin"
	"github.com/koomx/feking/server/plugin/tendernews/api"
)

type NewsRouter struct{}

func (r NewsRouter) InitRouter(group *gin.RouterGroup) {
	newsApi := api.NewsApi{}
	group.GET("list", newsApi.List)
	group.GET("stats", newsApi.Stats)
	group.GET("get", newsApi.Get)
	group.POST("", newsApi.Create)
	group.PUT("", newsApi.Update)
	group.PUT("handle", newsApi.Handle)
	group.DELETE("", newsApi.Delete)
	group.GET("notify", newsApi.Notify)
	group.PUT("notify", newsApi.SaveNotify)
}
