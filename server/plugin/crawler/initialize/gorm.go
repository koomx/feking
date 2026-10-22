package initialize

import (
	"context"
	"fmt"

	"github.com/koomx/feking/server/global"
	"github.com/koomx/feking/server/plugin/crawler/model"
	"github.com/pkg/errors"
	"go.uber.org/zap"
)

func Gorm(ctx context.Context) {
	if global.GVA_DB == nil {
		return
	}
	err := global.GVA_DB.WithContext(ctx).AutoMigrate(new(model.CrawlCategory), new(model.CrawlTag), new(model.CrawlLabel), new(model.CrawlSite), new(model.CrawlMap), new(model.CrawlConfig), new(model.CrawlNodeConfig), new(model.CrawlPage), new(model.CrawlSchedule))
	if err != nil {
		zap.L().Error(fmt.Sprintf("%+v", errors.Wrap(err, "注册网站类型表失败")))
	}
}
