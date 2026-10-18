package router

import (
	"github.com/gin-gonic/gin"
	"github.com/koomx/feking/server/middleware"
	"github.com/koomx/feking/server/plugin/wechat/api"
)

type WechatRouter struct{}

func (s *WechatRouter) InitWechatRouter(Router *gin.RouterGroup) {
	wechatRouter := Router.Group("/public")
	wechatAuthRouter := Router.Group("/private").Use(middleware.JWTAuth()).Use(middleware.CasbinHandler())
	wechatApi := api.ApiGroupApp.WechatApi
	{
		wechatRouter.GET("jsapi", wechatApi.GetJsApiUsingPermissions) // 获取jssdk调用权限
		wechatRouter.GET("userInfo", wechatApi.GetSnsapiUserInfo)     // 获取(公众号)微信用户信息
	}

	{
		wechatAuthRouter.GET("config", wechatApi.GetConfig)    // 获取微信配置
		wechatAuthRouter.PUT("config", wechatApi.UpdateConfig) // 修改微信配置
		wechatAuthRouter.GET("token", wechatApi.GetToken)      // 获取微信令牌
	}

}
