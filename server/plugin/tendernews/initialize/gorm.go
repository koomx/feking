package initialize

import (
	"context"
	"fmt"

	"github.com/koomx/feking/server/global"
	"github.com/koomx/feking/server/plugin/tendernews/model"
	"github.com/koomx/feking/server/plugin/tendernews/service"
	"github.com/pkg/errors"
	"go.uber.org/zap"
)

func Gorm(ctx context.Context) {
	if global.GVA_DB == nil {
		return
	}
	err := global.GVA_DB.WithContext(ctx).AutoMigrate(new(model.TenderNews), new(model.TenderNewsRead), new(model.TenderNewsNotify))
	if err != nil {
		zap.L().Error(fmt.Sprintf("%+v", errors.Wrap(err, "注册招标新闻表失败")))
		return
	}
	if err = new(service.NewsService).FillCode(); err != nil {
		zap.L().Error(fmt.Sprintf("%+v", errors.Wrap(err, "补齐招标新闻编号失败")))
		return
	}
	_ = global.GVA_DB.Exec("CREATE UNIQUE INDEX IF NOT EXISTS uk_tender_news_code ON tender_news (news_code)").Error
}
