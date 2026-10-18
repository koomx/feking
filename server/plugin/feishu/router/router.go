package router

import (
	"github.com/gin-gonic/gin"
	"github.com/koomx/feking/server/plugin/feishu/api"
)

type FeishuRouter struct {
}

func (s *FeishuRouter) InitRouter(Router *gin.RouterGroup) {
	router := Router
	var SendTextMessage = api.ApiGroupApp.Api.SendTextMessage
	var SendPostMessage = api.ApiGroupApp.Api.SendPostMessage
	{
		router.POST("sendTextMessage", SendTextMessage)
		router.POST("sendPostMessage", SendPostMessage)
	}
}
