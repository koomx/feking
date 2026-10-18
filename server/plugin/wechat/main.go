package wechat

import (
	"github.com/gin-gonic/gin"
	"github.com/koomx/feking/server/plugin/wechat/global"
	"github.com/koomx/feking/server/plugin/wechat/initialize"
	"github.com/koomx/feking/server/plugin/wechat/jobs"
	"github.com/koomx/feking/server/plugin/wechat/router"
	"github.com/redis/go-redis/v9"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

type wechatPlugin struct{}

func CreateWechatPlug(id string, rdb redis.Cmdable, db *gorm.DB, log *zap.Logger) *wechatPlugin {
	global.GlobalConfig.ID = id
	global.GlobalConfig.Rdb = rdb
	global.GlobalConfig.DB = db
	global.GlobalConfig.Log = log
	return &wechatPlugin{}
}

func (*wechatPlugin) Register(group *gin.RouterGroup) {
	initialize.InitWechatConfig()
	initialize.InitMenuAuthority()
	jobs.CronInit()
	router.RouterGroupApp.InitWechatRouter(group)
}

func (*wechatPlugin) RouterPath() string {
	return "wechat"
}
