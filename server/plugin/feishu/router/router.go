package router

import (
	"github.com/gin-gonic/gin"
	"github.com/koomx/feking/server/plugin/feishu/api"
)

type FeishuRouter struct {
}

func (s *FeishuRouter) InitRouter(Router *gin.RouterGroup) {
	router := Router
	feishuApi := api.ApiGroupApp.Api
	{
		router.POST("sendTextMessage", feishuApi.SendTextMessage)
		router.POST("sendPostMessage", feishuApi.SendPostMessage)
		router.POST("auth", feishuApi.CreateAuth)
		router.PUT("auth", feishuApi.UpdateAuth)
		router.GET("auth", feishuApi.ListAuth)
		router.DELETE("auth", feishuApi.DeleteAuth)
	}
}
