package service

import (
	"context"
	"fmt"
	"time"

	"github.com/koomx/feking/server/global"
	"github.com/koomx/feking/server/plugin/dataset/model"
	datasetReq "github.com/koomx/feking/server/plugin/dataset/model/request"
	datasetRes "github.com/koomx/feking/server/plugin/dataset/model/response"
	"github.com/koomx/feking/server/utils/datascope"
	"gorm.io/gorm"
)

func (s DatasetService) TestDraft(ctx context.Context, input datasetReq.TestDataset) (datasetRes.DatasetResult, error) {
	identity, ok := datascope.FromContext(ctx)
	if !ok || identity == nil {
		return datasetRes.DatasetResult{}, ErrDatasetForbidden
	}
	var dataset model.Dataset
	if err := global.GVA_DB.WithContext(ctx).First(&dataset, input.DatasetID).Error; err != nil {
		return datasetRes.DatasetResult{}, err
	}
	if !identity.IsSystem {
		var count int64
		if err := global.GVA_DB.WithContext(ctx).Model(&model.DatasetGrant{}).
			Where("dataset_id = ? AND authority_id = ? AND can_execute = ?", dataset.ID, identity.AuthorityID, true).
			Count(&count).Error; err != nil {
			return datasetRes.DatasetResult{}, err
		}
		if count == 0 {
			return datasetRes.DatasetResult{}, ErrDatasetForbidden
		}
	}
	if dataset.DraftRevisionID == nil {
		return datasetRes.DatasetResult{}, fmt.Errorf("数据集没有可测试草稿")
	}
	var revision model.DatasetRevision
	if err := global.GVA_DB.WithContext(ctx).Preload("Fields").Preload("Parameters").Preload("Joins", func(db *gorm.DB) *gorm.DB {
		return db.Order("sort ASC, id ASC")
	}).First(&revision, *dataset.DraftRevisionID).Error; err != nil {
		return datasetRes.DatasetResult{}, err
	}
	if input.Query.Mode == "" {
		input.Query.Mode = model.QueryModeDetail
	}
	db, err := resolveDatasetDB(revision.ConnectionAlias)
	if err != nil {
		return datasetRes.DatasetResult{}, err
	}
	timeout := time.Duration(revision.Timeout) * time.Second
	if timeout <= 0 {
		timeout = 30 * time.Second
	}
	queryCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	if revision.Type == model.DatasetTypeSQL {
		if !identity.IsSystem && identity.Scope != datascope.ScopeAll {
			return datasetRes.DatasetResult{}, ErrSQLDatasetGlobalScopeOnly
		}
		return executeSQLDataset(queryCtx, db, revision, input.Query)
	}
	return executeTableDataset(queryCtx, db, revision, input.Query)
}
