package initialize

import (
	"context"
	"fmt"

	"github.com/koomx/feking/server/global"
	"github.com/koomx/feking/server/plugin/report/model"
	"github.com/koomx/feking/server/utils/logger"
	"gorm.io/gorm"
)

func Gorm(ctx context.Context) {
	if global.GVA_DB == nil {
		panic("Report 初始化失败: 数据库尚未初始化")
	}
	if global.GVA_CONFIG.System.DisableAutoMigrate {
		if err := verifySchema(global.GVA_DB); err != nil {
			logger.WithCtx(ctx).Mod("report").Err(err).Error("Report Schema 校验失败")
			panic(err)
		}
		return
	}
	if err := global.GVA_DB.WithContext(ctx).AutoMigrate(model.AllModels()...); err != nil {
		panic(err)
	}
	if err := migrateLegacySchema(global.GVA_DB); err != nil {
		panic(err)
	}
	if err := verifySchema(global.GVA_DB); err != nil {
		panic(err)
	}
}

func verifySchema(db *gorm.DB) error {
	migrator := db.Migrator()
	if migrator.HasColumn(&model.Report{}, "creator_user_id") {
		return fmt.Errorf("Report 遗留字段 gva_reports.creator_user_id 尚未迁移")
	}
	for _, entity := range model.AllModels() {
		if !migrator.HasTable(entity) {
			return fmt.Errorf("Report 必需表 %T 不存在", entity)
		}
	}
	for _, item := range []struct {
		entity any
		column string
	}{
		{&model.Report{}, "version"}, {&model.Report{}, "draft_revision_id"},
		{&model.Revision{}, "definition_json"}, {&model.Grant{}, "can_export"},
		{&model.Run{}, "lease_until"}, {&model.Artifact{}, "storage_key"}, {&model.Artifact{}, "storage_root"},
		{&model.DeliveryLog{}, "next_retry_at"}, {&model.DeliveryLog{}, "lease_until"},
		{&model.ReportConfig{}, "version"}, {&model.ReportConfig{}, "artifact_local_path"},
		{&model.ReportConfig{}, "max_concurrent_exports"},
	} {
		if !migrator.HasColumn(item.entity, item.column) {
			return fmt.Errorf("Report 必需字段 %T.%s 不存在", item.entity, item.column)
		}
	}
	for _, item := range []struct {
		entity any
		index  string
	}{
		{&model.Report{}, "idx_gva_reports_code"},
		{&model.Revision{}, "idx_report_revision"},
		{&model.Grant{}, "idx_report_authority"},
		{&model.Run{}, "idx_gva_report_runs_idempotency_key"},
		{&model.Artifact{}, "idx_gva_report_artifacts_run_id"},
		{&model.DeliveryLog{}, "idx_report_delivery_recipient"},
	} {
		if !migrator.HasIndex(item.entity, item.index) {
			return fmt.Errorf("Report 必需索引 %T.%s 不存在", item.entity, item.index)
		}
	}
	return nil
}

func migrateLegacySchema(db *gorm.DB) error {
	migrator := db.Migrator()
	if !migrator.HasColumn(&model.Report{}, "creator_user_id") {
		return nil
	}
	if err := db.Exec("ALTER TABLE gva_reports DROP COLUMN creator_user_id").Error; err != nil {
		return fmt.Errorf("删除 Report 遗留字段 creator_user_id 失败: %w", err)
	}
	return nil
}
