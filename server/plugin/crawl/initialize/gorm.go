package initialize

import (
	"context"
	"fmt"

	"github.com/koomx/feking/server/global"
	"github.com/koomx/feking/server/plugin/crawl/model"
	"github.com/koomx/feking/server/plugin/crawl/service"
	"github.com/pkg/errors"
	"go.uber.org/zap"
)

func Gorm(ctx context.Context) {
	if global.GVA_DB == nil {
		return
	}
	err := global.GVA_DB.WithContext(ctx).AutoMigrate(new(model.CrawlTask), new(model.CrawlPage))
	if err != nil {
		zap.L().Error(fmt.Sprintf("%+v", errors.Wrap(err, "注册抓取表失败")))
		return
	}
	task, err := service.CrawlServiceApp.Get()
	if err == nil {
		service.Schedule(task)
	}
}
