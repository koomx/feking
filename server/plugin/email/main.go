package email

import (
	"github.com/gin-gonic/gin"
	"github.com/koomx/feking/server/model/system"
	"github.com/koomx/feking/server/plugin/email/global"
	"github.com/koomx/feking/server/plugin/email/router"
	plugintool "github.com/koomx/feking/server/plugin/plugin-tool/utils"
	casbinutil "github.com/koomx/feking/server/utils"
)

type emailPlugin struct{}

func CreateEmailPlug(To, From, Host, Secret, Nickname string, Port int, IsSSL bool, IsLoginAuth bool) *emailPlugin {
	global.GlobalConfig.To = To
	global.GlobalConfig.From = From
	global.GlobalConfig.Host = Host
	global.GlobalConfig.Secret = Secret
	global.GlobalConfig.Nickname = Nickname
	global.GlobalConfig.Port = Port
	global.GlobalConfig.IsSSL = IsSSL
	global.GlobalConfig.IsLoginAuth = IsLoginAuth
	return &emailPlugin{}
}

func (*emailPlugin) Register(group *gin.RouterGroup) {
	apis := []system.SysApi{
		{Path: "/email/sender", Description: "查询发件邮箱", ApiGroup: "邮件", Method: "GET"},
		{Path: "/email/sender", Description: "新增发件邮箱", ApiGroup: "邮件", Method: "POST"},
		{Path: "/email/sender", Description: "修改发件邮箱", ApiGroup: "邮件", Method: "PUT"},
		{Path: "/email/sender", Description: "删除发件邮箱", ApiGroup: "邮件", Method: "DELETE"},
		{Path: "/email/receiver", Description: "查询收件邮箱", ApiGroup: "邮件", Method: "GET"},
		{Path: "/email/receiver", Description: "新增收件邮箱", ApiGroup: "邮件", Method: "POST"},
		{Path: "/email/receiver", Description: "修改收件邮箱", ApiGroup: "邮件", Method: "PUT"},
		{Path: "/email/receiver", Description: "删除收件邮箱", ApiGroup: "邮件", Method: "DELETE"},
		{Path: "/email/sendByAuth", Description: "按账号发送邮件", ApiGroup: "邮件", Method: "POST"},
	}
	plugintool.RegisterApis(apis...)
	if e := casbinutil.GetCasbin(); e != nil {
		for _, item := range apis {
			_, _ = e.AddPolicy("888", item.Path, item.Method)
		}
	}
	router.RouterGroupApp.InitEmailRouter(group)
}

func (*emailPlugin) RouterPath() string {
	return "email"
}
