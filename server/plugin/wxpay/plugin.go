package wxpay

import (
	"context"

	"github.com/gin-gonic/gin"
	"github.com/koomx/feking/server/global"
	wxpayGlobal "github.com/koomx/feking/server/plugin/wxpay/global"
	"github.com/koomx/feking/server/plugin/wxpay/initialize"
	interfaces "github.com/koomx/feking/server/utils/plugin/v2"
)

var _ interfaces.Plugin = (*plugin)(nil)

var Plugin = new(plugin)

type plugin struct{}

func init() {
	interfaces.Register(Plugin)
}

func (p *plugin) Register(engine *gin.Engine) {
	cfg := global.GVA_CONFIG.Wxpay
	wxpayGlobal.GlobalConfig.MchID = cfg.MchID
	wxpayGlobal.GlobalConfig.AppID = cfg.AppID
	wxpayGlobal.GlobalConfig.MchCertificateSerialNumber = cfg.MchCertificateSerialNumber
	wxpayGlobal.GlobalConfig.MchAPIv3Key = cfg.MchAPIv3Key
	wxpayGlobal.GlobalConfig.MchAPIv2Key = cfg.MchAPIv2Key
	wxpayGlobal.GlobalConfig.CertPath = cfg.CertPath
	wxpayGlobal.GlobalConfig.KeyPath = cfg.KeyPath
	wxpayGlobal.GlobalConfig.NotifyUrl = cfg.NotifyUrl
	ctx := context.Background()
	initialize.Api(ctx)
	initialize.Menu(ctx)
	initialize.Router(engine)
}
