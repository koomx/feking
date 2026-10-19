package initialize

import (
	"context"

	"github.com/koomx/feking/server/global"
	"github.com/koomx/feking/server/plugin/dataset/model"
	"github.com/koomx/feking/server/utils/logger"
)

func Gorm(ctx context.Context) {
	if global.GVA_DB == nil {
		logger.WithCtx(ctx).Mod("dataset").Error("Dataset 表迁移失败: 数据库尚未初始化")
		return
	}
	if err := global.GVA_DB.WithContext(ctx).AutoMigrate(model.AllModels()...); err != nil {
		logger.WithCtx(ctx).Mod("dataset").Err(err).Error("Dataset 表迁移失败")
	}
}
