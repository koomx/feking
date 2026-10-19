package initialize

import (
	"context"

	model "github.com/koomx/feking/server/model/system"
	"github.com/koomx/feking/server/plugin/plugin-tool/utils"
	casbinutil "github.com/koomx/feking/server/utils"
)

func Api(ctx context.Context) {
	apis := []model.SysApi{
		{Path: "/wxpay/getPayCode", Description: "获取支付Code", ApiGroup: "微信支付", Method: "POST"},
		{Path: "/wxpay/getOrderById", Description: "获取订单支付状态", ApiGroup: "微信支付", Method: "GET"},
		{Path: "/wxpay/payAction", Description: "支付回调", ApiGroup: "微信支付", Method: "POST"},
	}
	utils.RegisterApis(apis...)
	grant(apis)
}

func grant(apis []model.SysApi) {
	e := casbinutil.GetCasbin()
	if e == nil {
		return
	}
	for _, item := range apis {
		_, _ = e.AddPolicy("888", item.Path, item.Method)
	}
}
