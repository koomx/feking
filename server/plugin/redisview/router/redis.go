package router

import (
	"github.com/gin-gonic/gin"
	"github.com/koomx/feking/server/plugin/redisview/api"
)

type RedisRouter struct{}

func (s *RedisRouter) InitRouter(Router *gin.RouterGroup) {
	redisApi := api.ApiGroupApp.Api
	Router.GET("info", redisApi.Info)
	Router.GET("key", redisApi.Keys)
	Router.GET("value", redisApi.Value)
	Router.POST("command", redisApi.Command)
}
