package router

import (
	"github.com/gin-gonic/gin"
	"github.com/koomx/feking/server/plugin/wxpay/api"
)

type WxpayRouter struct {
}

func (s *WxpayRouter) InitWxpayRouter(Router *gin.RouterGroup) {
	plugApi := api.ApiGroupApp.WxpayApi
	Router.POST("getPayCode", plugApi.GetPayCode)
	Router.GET("getOrderById", plugApi.GetOrderById)
}

func (s *WxpayRouter) InitWxpayPublicRouter(Router *gin.RouterGroup) {
	Router.POST("payAction", api.ApiGroupApp.WxpayApi.PayAction)
}
