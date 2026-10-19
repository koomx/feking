package initialize

import (
	"context"
	"fmt"

	"github.com/koomx/feking/server/global"
	"github.com/koomx/feking/server/plugin/dashboard/model"
	"github.com/koomx/feking/server/utils/logger"
	"gorm.io/gorm"
)

func Gorm(ctx context.Context) {
	if global.GVA_DB == nil {
		err := fmt.Errorf("Dashboard 初始化失败: 数据库尚未初始化")
		logger.WithCtx(ctx).Mod("dashboard").Err(err).Error("Dashboard Schema 校验失败")
		panic(err)
	}
	if global.GVA_CONFIG.System.DisableAutoMigrate {
		if err := verifyDashboardSchema(global.GVA_DB); err != nil {
			logger.WithCtx(ctx).Mod("dashboard").Err(err).Error("Dashboard Schema 校验失败")
			panic(err)
		}
		logger.WithCtx(ctx).Mod("dashboard").Info("Dashboard 自动迁移已关闭，Schema 校验通过")
		return
	}
	if err := global.GVA_DB.WithContext(ctx).AutoMigrate(model.AllModels()...); err != nil {
		logger.WithCtx(ctx).Mod("dashboard").Err(err).Error("Dashboard 表迁移失败")
		panic(err)
	}
	if err := verifyDashboardSchema(global.GVA_DB); err != nil {
		logger.WithCtx(ctx).Mod("dashboard").Err(err).Error("Dashboard Schema 校验失败")
		panic(err)
	}
}

func verifyDashboardSchema(db *gorm.DB) error {
	migrator := db.Migrator()
	for _, entity := range model.AllModels() {
		if !migrator.HasTable(entity) {
			return fmt.Errorf("Dashboard 必需表 %T 不存在，请先执行数据库迁移", entity)
		}
	}
	requiredColumns := []struct {
		entity any
		name   string
	}{
		{entity: &model.Dashboard{}, name: "version"},
		{entity: &model.DashboardGrant{}, name: "authority_id"},
		{entity: &model.DashboardGrant{}, name: "can_view"},
		{entity: &model.DashboardGrant{}, name: "can_edit"},
		{entity: &model.DashboardGrant{}, name: "can_manage"},
		{entity: &model.DashboardConfig{}, name: "version"},
		{entity: &model.DashboardConfig{}, name: "max_concurrent_queries"},
		{entity: &model.DashboardConfig{}, name: "max_concurrent_runs_per_user"},
	}
	for _, column := range requiredColumns {
		if !migrator.HasColumn(column.entity, column.name) {
			return fmt.Errorf("Dashboard 必需字段 %T.%s 不存在，请先执行数据库迁移", column.entity, column.name)
		}
	}
	return nil
}
