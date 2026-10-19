package initialize

import (
	"context"
	"fmt"

	"github.com/koomx/feking/server/global"
	"github.com/koomx/feking/server/plugin/tender/model"
	"github.com/koomx/feking/server/plugin/tender/service"
	"github.com/pkg/errors"
	"go.uber.org/zap"
)

func Gorm(ctx context.Context) {
	if global.GVA_DB == nil {
		return
	}
	err := global.GVA_DB.WithContext(ctx).AutoMigrate(new(model.TenderSite))
	if err != nil {
		zap.L().Error(fmt.Sprintf("%+v", errors.Wrap(err, "注册招标网址表失败")))
		return
	}
	if err = new(service.TenderService).FillCode(); err != nil {
		zap.L().Error(fmt.Sprintf("%+v", errors.Wrap(err, "补齐招标网址编号失败")))
		return
	}
	_ = global.GVA_DB.Exec("CREATE UNIQUE INDEX IF NOT EXISTS uk_tender_site_code ON tender_site (site_code)").Error
}
