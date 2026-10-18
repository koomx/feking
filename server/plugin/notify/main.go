package notify

import (
	"github.com/gin-gonic/gin"
	"github.com/koomx/feking/server/plugin/notify/global"
	"github.com/koomx/feking/server/plugin/notify/router"
)

type ddPlugin struct {
	Secret string
	Token  string
	Url    string
}

func CreateDDPlug(url, Token, Secret string) *ddPlugin {
	global.GlobalConfig_.Url = url
	global.GlobalConfig_.Token = Token
	global.GlobalConfig_.Secret = Secret
	return &ddPlugin{}
}

func (*ddPlugin) Register(group *gin.RouterGroup) {
	router.RouterGroupApp.InitRouter(group)
}

func (*ddPlugin) RouterPath() string {
	return "notify"
}
