package wxpay

import (
	"github.com/gin-gonic/gin"
	"github.com/koomx/feking/server/model/system"
	"github.com/koomx/feking/server/plugin/plugin-tool/utils"
	"github.com/koomx/feking/server/plugin/wxpay/global"
	"github.com/koomx/feking/server/plugin/wxpay/router"
)

type WxpayPlugin struct{}

func CreateWxpayPlug(
	MchID string,
	AppId string,
	MchCertificateSerialNumber string,
	MchAPIv3Key string,
	MchAPIv2Key string,
	CertPath string,
	KeyPath string,
	NotifyUrl string,
) *WxpayPlugin {
	global.GlobalConfig.MchID = MchID
	global.GlobalConfig.MchCertificateSerialNumber = MchCertificateSerialNumber
	global.GlobalConfig.MchAPIv3Key = MchAPIv3Key
	global.GlobalConfig.MchAPIv2Key = MchAPIv2Key
	global.GlobalConfig.CertPath = CertPath
	global.GlobalConfig.KeyPath = KeyPath
	global.GlobalConfig.AppID = AppId
	global.GlobalConfig.NotifyUrl = NotifyUrl

	utils.RegisterApis(
		system.SysApi{
			Path:        "/wxpay/getPayCode",
			Description: "获取支付Code",
			ApiGroup:    "微信支付",
			Method:      "POST",
		},
		system.SysApi{
			Path:        "/wxpay/getOrderById",
			Description: "获取订单支付状态",
			ApiGroup:    "微信支付",
			Method:      "POST",
		},
	)

	return &WxpayPlugin{}
}

func (*WxpayPlugin) Register(group *gin.RouterGroup) {
	router.RouterGroupApp.InitWxpayRouter(group)
}

func (*WxpayPlugin) RouterPath() string {
	return "wxpay"
}
