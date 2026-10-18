package feishu

import (
	"github.com/gin-gonic/gin"
	"github.com/koomx/feking/server/plugin/feishu/global"
	"github.com/koomx/feking/server/plugin/feishu/router"
)

type fsPlugin struct {
	Token    string
	UseToken bool
	Url      string // https://open.feishu.cn/open-apis/bot/v2/hook/84599758-0489-4e4f-a1f7-d2ee0c218586
}

func CreateFSPlug(url, Token string, UseToken bool) *fsPlugin {
	global.GlobalConfig_.Url = url
	global.GlobalConfig_.Token = Token
	return &fsPlugin{}
}

func (*fsPlugin) Register(group *gin.RouterGroup) {
	router.RouterGroupApp.InitRouter(group)
}

func (*fsPlugin) RouterPath() string {
	return "feishu"
}
