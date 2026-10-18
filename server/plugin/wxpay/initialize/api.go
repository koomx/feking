package initialize

import (
	"context"

	model "github.com/koomx/feking/server/model/system"
	"github.com/koomx/feking/server/plugin/plugin-tool/utils"
)

func Api(ctx context.Context) {
	utils.RegisterApis(
		model.SysApi{Path: "/wxpay/getPayCode", Description: "获取支付Code", ApiGroup: "微信支付", Method: "POST"},
		model.SysApi{Path: "/wxpay/getOrderById", Description: "获取订单支付状态", ApiGroup: "微信支付", Method: "GET"},
		model.SysApi{Path: "/wxpay/payAction", Description: "支付回调", ApiGroup: "微信支付", Method: "POST"},
	)
}
