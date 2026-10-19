package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/koomx/feking/server/global"
	"github.com/koomx/feking/server/plugin/report/model"
	reportReq "github.com/koomx/feking/server/plugin/report/model/request"
	reportRes "github.com/koomx/feking/server/plugin/report/model/response"
	"github.com/koomx/feking/server/utils/datascope"
	"gorm.io/datatypes"
	"gorm.io/gorm"
)

type ReportService struct{}

func (s ReportService) Create(ctx context.Context, input reportReq.SaveReport) (reportRes.ReportDetail, error) {
	if global.GVA_DB == nil {
		return reportRes.ReportDetail{}, errors.New("数据库尚未初始化")
	}
	identity, ok := datascope.FromContext(ctx)
	if !ok || identity == nil {
		return reportRes.ReportDetail{}, ErrReportForbidden
	}
	input.ID, input.Version = 0, 1
	if err := normalizeAndValidate(&input); err != nil {
		return reportRes.ReportDetail{}, err
	}
	if err := validateContracts(ctx, &input.Definition); err != nil {
		return reportRes.ReportDetail{}, err
	}
	input.Grants = createGrants(ctx, input.Grants)
	if err := normalizeGrants(&input.Grants); err != nil {
		return reportRes.ReportDetail{}, err
	}
	payload, hash, err := definitionPayload(input.Definition)
	if err != nil {
		return reportRes.ReportDetail{}, err
	}
	report := model.Report{
		Name: input.Name, Code: input.Code, Description: input.Description,
		Status: model.ReportStatusDraft, Version: 1,
	}
	revision := model.Revision{Revision: 1, SchemaVersion: 1, DefinitionJSON: datatypes.JSON(payload), ContractHash: hash, AuthorUserID: identity.UserID}
	grants := grantEntities(input.Grants)
	err = global.GVA_DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := validateGrantAuthorities(tx, grants); err != nil {
			return err
		}
		if err := tx.Create(&report).Error; err != nil {
			return err
		}
		revision.ReportID = report.ID
		if err := tx.Create(&revision).Error; err != nil {
			return err
		}
		if err := tx.Model(&report).Update("draft_revision_id", revision.ID).Error; err != nil {
			return err
		}
		return replaceGrants(tx, report.ID, grants)
	})
	if err != nil {
		return reportRes.ReportDetail{}, err
	}
	return s.Get(ctx, report.ID, true)
}

func (s ReportService) Update(ctx context.Context, input reportReq.SaveReport) (reportRes.ReportDetail, error) {
	if input.ID == 0 {
		return reportRes.ReportDetail{}, validationError("报表 ID 不合法")
	}
	permission, err := reportPermissionFor(ctx, global.GVA_DB, input.ID)
	if err != nil {
		return reportRes.ReportDetail{}, err
	}
	if !permission.CanEdit || (input.Grants != nil && !permission.CanManage) {
		return reportRes.ReportDetail{}, ErrReportForbidden
	}
	if err = normalizeAndValidate(&input); err != nil {
		return reportRes.ReportDetail{}, err
	}
	if err = validateContracts(ctx, &input.Definition); err != nil {
		return reportRes.ReportDetail{}, err
	}
	if input.Grants != nil {
		input.Grants = createGrants(ctx, input.Grants)
		if err = normalizeGrants(&input.Grants); err != nil {
			return reportRes.ReportDetail{}, err
		}
	}
	payload, hash, err := definitionPayload(input.Definition)
	if err != nil {
		return reportRes.ReportDetail{}, err
	}
	grants := grantEntities(input.Grants)
	identity, _ := datascope.FromContext(ctx)
	err = global.GVA_DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var current model.Report
		if err := tx.First(&current, input.ID).Error; err != nil {
			return normalizeNotFound(err)
		}
		p, err := reportPermissionFor(ctx, tx, current.ID)
		if err != nil {
			return err
		}
		if !p.CanEdit || (input.Grants != nil && !p.CanManage) {
			return ErrReportForbidden
		}
		if input.Version == 0 || current.Version != input.Version {
			return ErrReportConflict
		}
		if current.Code != input.Code {
			return validationError("报表 Code 创建后不可修改")
		}
		var nextRevision int
		if err := tx.Model(&model.Revision{}).Where("report_id = ?", current.ID).
			Select("COALESCE(MAX(revision), 0) + 1").Scan(&nextRevision).Error; err != nil {
			return err
		}
		revision := model.Revision{
			ReportID: current.ID, Revision: nextRevision, SchemaVersion: 1,
			DefinitionJSON: datatypes.JSON(payload), ContractHash: hash,
		}
		if identity != nil {
			revision.AuthorUserID = identity.UserID
		}
		if err := tx.Create(&revision).Error; err != nil {
			return err
		}
		updated := tx.Model(&model.Report{}).Where("id = ? AND version = ?", current.ID, input.Version).Updates(map[string]any{
			"name": input.Name, "description": input.Description, "draft_revision_id": revision.ID,
			"version": gorm.Expr("version + 1"),
		})
		if updated.Error != nil {
			return updated.Error
		}
		if updated.RowsAffected != 1 {
			return ErrReportConflict
		}
		if input.Grants != nil {
			if err := validateGrantAuthorities(tx, grants); err != nil {
				return err
			}
			if err := replaceGrants(tx, current.ID, grants); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return reportRes.ReportDetail{}, err
	}
	return s.Get(ctx, input.ID, true)
}

func (s ReportService) Publish(ctx context.Context, reportID uint, version uint64) (reportRes.ReportDetail, error) {
	if reportID == 0 || version == 0 {
		return reportRes.ReportDetail{}, validationError("报表 ID 或版本不合法")
	}
	permission, err := reportPermissionFor(ctx, global.GVA_DB, reportID)
	if err != nil {
		return reportRes.ReportDetail{}, err
	}
	if !permission.CanManage {
		return reportRes.ReportDetail{}, ErrReportForbidden
	}
	var pending model.Report
	if err = global.GVA_DB.WithContext(ctx).First(&pending, reportID).Error; err != nil {
		return reportRes.ReportDetail{}, normalizeNotFound(err)
	}
	if pending.Version != version || pending.DraftRevisionID == nil {
		return reportRes.ReportDetail{}, ErrReportConflict
	}
	var pendingRevision model.Revision
	if err = global.GVA_DB.WithContext(ctx).Where("id = ? AND report_id = ?", *pending.DraftRevisionID, reportID).First(&pendingRevision).Error; err != nil {
		return reportRes.ReportDetail{}, normalizeNotFound(err)
	}
	if err = validateStoredRevisionContracts(ctx, pendingRevision); err != nil {
		return reportRes.ReportDetail{}, err
	}
	err = global.GVA_DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var report model.Report
		if err := tx.First(&report, reportID).Error; err != nil {
			return normalizeNotFound(err)
		}
		permission, err := reportPermissionFor(ctx, tx, reportID)
		if err != nil {
			return err
		}
		if !permission.CanManage {
			return ErrReportForbidden
		}
		if report.Version != version || report.DraftRevisionID == nil || *report.DraftRevisionID != pendingRevision.ID {
			return ErrReportConflict
		}
		now := nowUTC()
		if err := tx.Model(&model.Revision{}).Where("id = ? AND report_id = ?", *report.DraftRevisionID, reportID).Update("published_at", now).Error; err != nil {
			return err
		}
		updated := tx.Model(&model.Report{}).Where("id = ? AND version = ?", reportID, version).Updates(map[string]any{
			"published_revision_id": *report.DraftRevisionID, "status": model.ReportStatusEnabled,
			"version": gorm.Expr("version + 1"),
		})
		if updated.Error != nil {
			return updated.Error
		}
		if updated.RowsAffected != 1 {
			return ErrReportConflict
		}
		return nil
	})
	if err != nil {
		return reportRes.ReportDetail{}, err
	}
	return s.Get(ctx, reportID, true)
}

func (s ReportService) SetEnabled(ctx context.Context, reportID uint, version uint64, enabled bool) (reportRes.ReportDetail, error) {
	permission, err := reportPermissionFor(ctx, global.GVA_DB, reportID)
	if err != nil {
		return reportRes.ReportDetail{}, err
	}
	if !permission.CanManage {
		return reportRes.ReportDetail{}, ErrReportForbidden
	}
	if enabled {
		var report model.Report
		if err = global.GVA_DB.WithContext(ctx).First(&report, reportID).Error; err != nil {
			return reportRes.ReportDetail{}, normalizeNotFound(err)
		}
		if report.Version != version || report.PublishedRevisionID == nil {
			return reportRes.ReportDetail{}, ErrReportConflict
		}
		var revision model.Revision
		if err = global.GVA_DB.WithContext(ctx).Where("id = ? AND report_id = ?", *report.PublishedRevisionID, reportID).First(&revision).Error; err != nil {
			return reportRes.ReportDetail{}, normalizeNotFound(err)
		}
		if err = validateStoredRevisionContracts(ctx, revision); err != nil {
			return reportRes.ReportDetail{}, err
		}
	}
	status := model.ReportStatusDisabled
	if enabled {
		status = model.ReportStatusEnabled
	}
	result := global.GVA_DB.WithContext(ctx).Model(&model.Report{}).
		Where("id = ? AND version = ? AND published_revision_id IS NOT NULL", reportID, version).
		Updates(map[string]any{"status": status, "version": gorm.Expr("version + 1")})
	if result.Error != nil {
		return reportRes.ReportDetail{}, result.Error
	}
	if result.RowsAffected != 1 {
		return reportRes.ReportDetail{}, ErrReportConflict
	}
	return s.Get(ctx, reportID, true)
}

func (s ReportService) Rollback(ctx context.Context, reportID uint, revisionNumber int, version uint64) (reportRes.ReportDetail, error) {
	permission, err := reportPermissionFor(ctx, global.GVA_DB, reportID)
	if err != nil {
		return reportRes.ReportDetail{}, err
	}
	if !permission.CanEdit {
		return reportRes.ReportDetail{}, ErrReportForbidden
	}
	var source model.Revision
	if err = global.GVA_DB.WithContext(ctx).Where("report_id = ? AND revision = ?", reportID, revisionNumber).First(&source).Error; err != nil {
		return reportRes.ReportDetail{}, normalizeNotFound(err)
	}
	if err = validateStoredRevisionContracts(ctx, source); err != nil {
		return reportRes.ReportDetail{}, err
	}
	identity, _ := datascope.FromContext(ctx)
	err = global.GVA_DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var report model.Report
		if err := tx.First(&report, reportID).Error; err != nil {
			return normalizeNotFound(err)
		}
		if report.Version != version {
			return ErrReportConflict
		}
		var next int
		if err := tx.Model(&model.Revision{}).Where("report_id = ?", reportID).Select("COALESCE(MAX(revision), 0) + 1").Scan(&next).Error; err != nil {
			return err
		}
		copyRevision := model.Revision{ReportID: reportID, Revision: next, SchemaVersion: source.SchemaVersion, DefinitionJSON: source.DefinitionJSON, ContractHash: source.ContractHash}
		if identity != nil {
			copyRevision.AuthorUserID = identity.UserID
		}
		if err := tx.Create(&copyRevision).Error; err != nil {
			return err
		}
		updated := tx.Model(&model.Report{}).Where("id = ? AND version = ?", reportID, version).Updates(map[string]any{
			"draft_revision_id": copyRevision.ID, "version": gorm.Expr("version + 1"),
		})
		if updated.Error != nil {
			return updated.Error
		}
		if updated.RowsAffected != 1 {
			return ErrReportConflict
		}
		return nil
	})
	if err != nil {
		return reportRes.ReportDetail{}, err
	}
	return s.Get(ctx, reportID, true)
}

func (s ReportService) Get(ctx context.Context, reportID uint, preferDraft bool) (reportRes.ReportDetail, error) {
	if reportID == 0 {
		return reportRes.ReportDetail{}, validationError("报表 ID 不合法")
	}
	permission, err := reportPermissionFor(ctx, global.GVA_DB, reportID)
	if err != nil {
		return reportRes.ReportDetail{}, err
	}
	if !permission.CanView {
		return reportRes.ReportDetail{}, ErrReportForbidden
	}
	var report model.Report
	db := global.GVA_DB.WithContext(ctx)
	if permission.CanManage {
		db = db.Preload("Grants", func(db *gorm.DB) *gorm.DB { return db.Order("authority_id ASC") })
	}
	if err = db.First(&report, reportID).Error; err != nil {
		return reportRes.ReportDetail{}, normalizeNotFound(err)
	}
	applyPermission(&report, permission)
	revisionID := report.PublishedRevisionID
	if preferDraft && permission.CanEdit {
		revisionID = report.DraftRevisionID
	}
	if revisionID == nil {
		return reportRes.ReportDetail{Report: report}, nil
	}
	var revision model.Revision
	if err = global.GVA_DB.WithContext(ctx).Where("id = ? AND report_id = ?", *revisionID, report.ID).First(&revision).Error; err != nil {
		return reportRes.ReportDetail{}, err
	}
	var definition reportReq.Definition
	if err = json.Unmarshal(revision.DefinitionJSON, &definition); err != nil {
		return reportRes.ReportDetail{}, fmt.Errorf("报表定义损坏: %w", err)
	}
	return reportRes.ReportDetail{Report: report, Revision: &revision, Definition: definition}, nil
}

func (s ReportService) List(ctx context.Context, input reportReq.ReportSearch) ([]model.Report, int64, error) {
	input.NormalizePagination()
	identity, ok := datascope.FromContext(ctx)
	if !ok || identity == nil {
		return nil, 0, ErrReportForbidden
	}
	db := global.GVA_DB.WithContext(ctx).Model(&model.Report{})
	admin := identity.IsSystem || identity.AuthorityID == reportAdminAuthorityID
	if !admin {
		db = db.Joins("JOIN gva_report_grants report_grant ON report_grant.report_id = gva_reports.id AND report_grant.deleted_at IS NULL").
			Where("report_grant.authority_id = ? AND (report_grant.can_view = ? OR report_grant.can_edit = ? OR report_grant.can_manage = ? OR report_grant.can_export = ? OR report_grant.can_schedule = ?)", identity.AuthorityID, true, true, true, true, true)
	}
	if name := strings.TrimSpace(input.Name); name != "" {
		db = db.Where("gva_reports.name LIKE ?", "%"+name+"%")
	}
	if code := strings.TrimSpace(input.Code); code != "" {
		db = db.Where("gva_reports.code LIKE ?", "%"+code+"%")
	}
	if input.Status != "" {
		db = db.Where("gva_reports.status = ?", input.Status)
	}
	var total int64
	if err := db.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var list []model.Report
	limit, offset := input.PageInfo.LimitOffset()
	if err := db.Order("gva_reports.updated_at DESC, gva_reports.id DESC").Limit(limit).Offset(offset).Find(&list).Error; err != nil {
		return nil, 0, err
	}
	if admin {
		for i := range list {
			applyPermission(&list[i], reportPermission{true, true, true, true, true})
		}
		return list, total, nil
	}
	ids := make([]uint, 0, len(list))
	for _, item := range list {
		ids = append(ids, item.ID)
	}
	var grants []model.Grant
	if len(ids) > 0 {
		if err := global.GVA_DB.WithContext(ctx).Where("report_id IN ? AND authority_id = ?", ids, identity.AuthorityID).Find(&grants).Error; err != nil {
			return nil, 0, err
		}
	}
	permissions := make(map[uint]reportPermission, len(grants))
	for _, grant := range grants {
		permissions[grant.ReportID] = permissionFromGrant(grant)
	}
	for i := range list {
		applyPermission(&list[i], permissions[list[i].ID])
	}
	return list, total, nil
}

func (s ReportService) Delete(ctx context.Context, reportID uint) error {
	permission, err := reportPermissionFor(ctx, global.GVA_DB, reportID)
	if err != nil {
		return err
	}
	if !permission.CanManage {
		return ErrReportForbidden
	}
	var activeRuns int64
	if err = global.GVA_DB.WithContext(ctx).Model(&model.Run{}).Where("report_id = ? AND status IN ?", reportID, []string{model.RunStatusQueued, model.RunStatusRunning}).Count(&activeRuns).Error; err != nil {
		return err
	}
	if activeRuns > 0 {
		return validationError("报表仍有排队或执行中的导出任务，请取消或等待任务结束后再删除")
	}
	var artifacts []model.Artifact
	if err = global.GVA_DB.WithContext(ctx).Model(&model.Artifact{}).
		Joins("JOIN gva_report_runs ON gva_report_runs.id = gva_report_artifacts.run_id AND gva_report_runs.deleted_at IS NULL").
		Where("gva_report_runs.report_id = ?", reportID).Find(&artifacts).Error; err != nil {
		return err
	}
	err = global.GVA_DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var report model.Report
		if err := tx.First(&report, reportID).Error; err != nil {
			return normalizeNotFound(err)
		}
		var runIDs []uint
		if err := tx.Model(&model.Run{}).Where("report_id = ?", reportID).Pluck("id", &runIDs).Error; err != nil {
			return err
		}
		if len(runIDs) > 0 {
			if err := tx.Where("run_id IN ?", runIDs).Delete(&model.DeliveryLog{}).Error; err != nil {
				return err
			}
			if err := tx.Where("run_id IN ?", runIDs).Delete(&model.Artifact{}).Error; err != nil {
				return err
			}
		}
		for _, entity := range []any{&model.Run{}, &model.Schedule{}, &model.Grant{}, &model.Revision{}} {
			if err := tx.Where("report_id = ?", reportID).Delete(entity).Error; err != nil {
				return err
			}
		}
		return tx.Delete(&report).Error
	})
	if err != nil {
		return err
	}
	deleteArtifactObjects(ctx, artifacts)
	return nil
}

func (s ReportService) Copy(ctx context.Context, input reportReq.CopyReport) (reportRes.ReportDetail, error) {
	if input.ReportID == 0 {
		return reportRes.ReportDetail{}, validationError("源报表 ID 不合法")
	}
	permission, err := reportPermissionFor(ctx, global.GVA_DB, input.ReportID)
	if err != nil {
		return reportRes.ReportDetail{}, err
	}
	if !permission.CanView {
		return reportRes.ReportDetail{}, ErrReportForbidden
	}
	detail, err := s.Get(ctx, input.ReportID, permission.CanEdit)
	if err != nil {
		return reportRes.ReportDetail{}, err
	}
	if detail.Revision == nil {
		return reportRes.ReportDetail{}, validationError("源报表没有可复制版本")
	}
	return s.Create(ctx, reportReq.SaveReport{Name: input.Name, Code: input.Code, Description: detail.Report.Description, Definition: detail.Definition})
}

func (s ReportService) ListRevisions(ctx context.Context, input reportReq.RevisionSearch) ([]reportRes.RevisionSummary, int64, error) {
	input.NormalizePagination()
	permission, err := reportPermissionFor(ctx, global.GVA_DB, input.ReportID)
	if err != nil {
		return nil, 0, err
	}
	if !permission.CanEdit {
		return nil, 0, ErrReportForbidden
	}
	db := global.GVA_DB.WithContext(ctx).Model(&model.Revision{}).Where("report_id = ?", input.ReportID)
	var total int64
	if err = db.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var revisions []model.Revision
	limit, offset := input.PageInfo.LimitOffset()
	if err = db.Order("revision DESC").Limit(limit).Offset(offset).Find(&revisions).Error; err != nil {
		return nil, 0, err
	}
	list := make([]reportRes.RevisionSummary, 0, len(revisions))
	for _, revision := range revisions {
		list = append(list, reportRes.RevisionSummary{ID: revision.ID, Revision: revision.Revision, SchemaVersion: revision.SchemaVersion, ContractHash: revision.ContractHash, AuthorUserID: revision.AuthorUserID, PublishedAt: revision.PublishedAt, CreatedAt: revision.CreatedAt})
	}
	return list, total, nil
}

func grantEntities(items []reportReq.GrantConfig) []model.Grant {
	grants := make([]model.Grant, 0, len(items))
	for _, item := range items {
		grants = append(grants, model.Grant{AuthorityID: item.AuthorityID, CanView: item.CanView, CanEdit: item.CanEdit, CanManage: item.CanManage, CanExport: item.CanExport, CanSchedule: item.CanSchedule})
	}
	return grants
}

func normalizeNotFound(err error) error {
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return ErrReportNotFound
	}
	return err
}

var nowUTC = func() time.Time { return time.Now().UTC() }
