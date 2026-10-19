package initialize

import (
	"context"
	"fmt"

	"github.com/koomx/feking/server/global"
	"github.com/koomx/feking/server/plugin/region/model"
	"github.com/koomx/feking/server/plugin/region/service"
	"github.com/pkg/errors"
	"go.uber.org/zap"
)

func Gorm(ctx context.Context) {
	if global.GVA_DB == nil {
		return
	}
	err := global.GVA_DB.WithContext(ctx).AutoMigrate(new(model.Region))
	if err != nil {
		zap.L().Error(fmt.Sprintf("%+v", errors.Wrap(err, "注册行政区域表失败")))
		return
	}
	if err = new(service.RegionService).Seed(); err != nil {
		zap.L().Error(fmt.Sprintf("%+v", errors.Wrap(err, "写入行政区域数据失败")))
	}
}
