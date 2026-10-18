package router

import (
	"github.com/gin-gonic/gin"
	"github.com/koomx/feking/server/middleware"
	"github.com/koomx/feking/server/plugin/notify/api"
)

type NotifyRouter struct {
}

func (s *NotifyRouter) InitRouter(Router *gin.RouterGroup) {
	router := Router.Use(middleware.OperationRecord())
	notifyApi := api.ApiGroupApp.Api
	{
		router.POST("sendTextMessage", notifyApi.SendTextMessage)
		router.POST("sendLinkMessage", notifyApi.SendLinkMessage)
		router.POST("sendMarkdownMessage", notifyApi.SendMarkdownMessage)
	}
}
