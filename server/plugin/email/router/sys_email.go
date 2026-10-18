package router

import (
	"github.com/gin-gonic/gin"
	"github.com/koomx/feking/server/middleware"
	"github.com/koomx/feking/server/plugin/email/api"
)

type EmailRouter struct{}

func (s *EmailRouter) InitEmailRouter(Router *gin.RouterGroup) {
	emailRouter := Router.Use(middleware.OperationRecord())
	EmailApi := api.ApiGroupApp.EmailApi
	{
		emailRouter.POST("emailTest", EmailApi.EmailTest)
		emailRouter.POST("sendEmail", EmailApi.SendEmail)
		emailRouter.POST("sendByAuth", EmailApi.SendByAuth)
		emailRouter.GET("sender", EmailApi.ListSender)
		emailRouter.POST("sender", EmailApi.CreateSender)
		emailRouter.PUT("sender", EmailApi.UpdateSender)
		emailRouter.DELETE("sender", EmailApi.DeleteSender)
		emailRouter.GET("receiver", EmailApi.ListReceiver)
		emailRouter.POST("receiver", EmailApi.CreateReceiver)
		emailRouter.PUT("receiver", EmailApi.UpdateReceiver)
		emailRouter.DELETE("receiver", EmailApi.DeleteReceiver)
	}
}
