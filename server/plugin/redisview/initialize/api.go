package initialize

import (
	"context"

	model "github.com/koomx/feking/server/model/system"
	"github.com/koomx/feking/server/plugin/plugin-tool/utils"
	casbinutil "github.com/koomx/feking/server/utils"
)

func Api(ctx context.Context) {
	apis := []model.SysApi{
		{Path: "/redisview/info", Description: "查看 Redis 连接", ApiGroup: "Redis", Method: "GET"},
		{Path: "/redisview/key", Description: "扫描 Redis 键", ApiGroup: "Redis", Method: "GET"},
		{Path: "/redisview/value", Description: "查看 Redis 值", ApiGroup: "Redis", Method: "GET"},
		{Path: "/redisview/command", Description: "执行 Redis 命令", ApiGroup: "Redis", Method: "POST"},
	}
	utils.RegisterApis(apis...)
	e := casbinutil.GetCasbin()
	if e == nil {
		return
	}
	for _, item := range apis {
		_, _ = e.AddPolicy("888", item.Path, item.Method)
	}
}
