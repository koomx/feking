package service

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/koomx/feking/server/global"
	"github.com/koomx/feking/server/plugin/dataset/model"
	datasetReq "github.com/koomx/feking/server/plugin/dataset/model/request"
	datasetRes "github.com/koomx/feking/server/plugin/dataset/model/response"
	"github.com/koomx/feking/server/utils/datascope"
	"gorm.io/gorm"
)

func (s DatasetService) Execute(ctx context.Context, request datasetReq.ExecuteDataset) (result datasetRes.DatasetResult, err error) {
	started := time.Now()
	var dataset model.Dataset
	var revision model.DatasetRevision
	identity, hasIdentity := datascope.FromContext(ctx)

	defer func() {
		result.Duration = time.Since(started).Milliseconds()
		if dataset.ID != 0 && revision.ID != 0 {
			s.writeQueryLog(ctx, dataset, revision, identity, request, result, err)
		}
	}()

	if global.GVA_DB == nil {
		return result, fmt.Errorf("数据库尚未初始化")
	}
	if err = global.GVA_DB.WithContext(ctx).Where("code = ?", request.DatasetCode).First(&dataset).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return result, ErrDatasetNotFound
		}
		return result, err
	}
	if dataset.Status != model.DatasetStatusEnabled {
		return result, ErrDatasetDisabled
	}
	if dataset.PublishedRevisionID == nil {
		return result, ErrDatasetNotPublished
	}
	if !hasIdentity || identity == nil {
		return result, ErrDatasetForbidden
	}
	if !identity.IsSystem {
		var count int64
		err = global.GVA_DB.WithContext(ctx).Model(&model.DatasetGrant{}).
			Where("dataset_id = ? AND authority_id = ? AND can_execute = ?", dataset.ID, identity.AuthorityID, true).
			Count(&count).Error
		if err != nil {
			return result, err
		}
		if count == 0 {
			return result, ErrDatasetForbidden
		}
	}

	revisionQuery := global.GVA_DB.WithContext(ctx).Preload("Fields").Preload("Parameters").Preload("Joins", func(db *gorm.DB) *gorm.DB {
		return db.Order("sort ASC, id ASC")
	}).Where("dataset_id = ? AND published_at IS NOT NULL", dataset.ID)
	if request.Revision > 0 {
		revisionQuery = revisionQuery.Where("revision = ?", request.Revision)
	} else {
		revisionQuery = revisionQuery.Where("id = ?", *dataset.PublishedRevisionID)
	}
	if err = revisionQuery.First(&revision).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return result, ErrDatasetNotPublished
		}
		return result, err
	}
	result.Revision = revision.Revision
	if request.Mode == "" {
		request.Mode = model.QueryModeDetail
	}
	if request.Mode != model.QueryModeDetail && request.Mode != model.QueryModeAggregate {
		return result, fmt.Errorf("不支持的查询模式 %s", request.Mode)
	}

	queryDB, err := resolveDatasetDB(revision.ConnectionAlias)
	if err != nil {
		return result, err
	}
	timeout := time.Duration(revision.Timeout) * time.Second
	if timeout <= 0 {
		timeout = 30 * time.Second
	}
	queryCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	cacheKey := ""
	if revision.CacheEnabled && global.GVA_CACHE != nil {
		cacheKey = datasetCacheKey(dataset, revision, identity, request)
		if cached, hit := global.GVA_CACHE.Get(cacheKey); hit {
			var payload []byte
			switch value := cached.(type) {
			case string:
				payload = []byte(value)
			case []byte:
				payload = value
			}
			if len(payload) > 0 && json.Unmarshal(payload, &result) == nil {
				if result.Metadata == nil {
					result.Metadata = make(map[string]any)
				}
				result.Metadata["cacheHit"] = true
				return result, nil
			}
		}
	}

	switch revision.Type {
	case model.DatasetTypeTable:
		result, err = executeTableDataset(queryCtx, queryDB, revision, request)
	case model.DatasetTypeSQL:
		if !identity.IsSystem && identity.Scope != datascope.ScopeAll {
			return result, ErrSQLDatasetGlobalScopeOnly
		}
		result, err = executeSQLDataset(queryCtx, queryDB, revision, request)
	default:
		return result, fmt.Errorf("不支持的数据集类型 %s", revision.Type)
	}
	if err != nil {
		return result, err
	}
	if result.Metadata == nil {
		result.Metadata = make(map[string]any)
	}
	result.Metadata["cacheHit"] = false
	if cacheKey != "" {
		if payload, marshalErr := json.Marshal(result); marshalErr == nil {
			ttl := time.Duration(revision.CacheTTL) * time.Second
			if ttl <= 0 {
				ttl = 5 * time.Minute
			}
			global.GVA_CACHE.Set(cacheKey, string(payload), ttl)
		}
	}
	return result, nil
}

func resolveDatasetDB(alias string) (*gorm.DB, error) {
	if alias == "" || alias == "system" {
		if global.GVA_DB == nil {
			return nil, fmt.Errorf("主数据库尚未初始化")
		}
		return global.GVA_DB, nil
	}
	db := global.GetGlobalDBByDBName(alias)
	if db == nil {
		return nil, fmt.Errorf("数据库连接 %s 不存在或未启用", alias)
	}
	return db, nil
}

func datasetCacheKey(dataset model.Dataset, revision model.DatasetRevision, identity *datascope.Identity, request datasetReq.ExecuteDataset) string {
	type scopeSignature struct {
		UserID         uint
		AuthorityID    uint
		DeptID         uint
		DeptIDs        []uint
		VisibleDeptIDs []uint
		CustomDeptIDs  []uint
		Scope          int
		IsSystem       bool
	}
	payload := struct {
		DatasetID  uint
		RevisionID uint
		Scope      scopeSignature
		Request    datasetReq.ExecuteDataset
	}{
		DatasetID: dataset.ID, RevisionID: revision.ID, Request: request,
	}
	if identity != nil {
		payload.Scope = scopeSignature{
			UserID: identity.UserID, AuthorityID: identity.AuthorityID, DeptID: identity.DeptID,
			DeptIDs: identity.DeptIDs, VisibleDeptIDs: identity.VisibleDeptIDs,
			CustomDeptIDs: identity.CustomDeptIDs, Scope: identity.Scope, IsSystem: identity.IsSystem,
		}
	}
	encoded, _ := json.Marshal(payload)
	hash := sha256.Sum256(encoded)
	return "dataset:query:" + hex.EncodeToString(hash[:])
}

func (s DatasetService) writeQueryLog(
	ctx context.Context,
	dataset model.Dataset,
	revision model.DatasetRevision,
	identity *datascope.Identity,
	request datasetReq.ExecuteDataset,
	result datasetRes.DatasetResult,
	executeErr error,
) {
	if global.GVA_DB == nil {
		return
	}
	safeRequest := request
	safeRequest.Parameters = nil
	payload, _ := json.Marshal(safeRequest)
	hash := sha256.Sum256(payload)
	parameterNames := make([]string, 0, len(request.Parameters))
	for name := range request.Parameters {
		parameterNames = append(parameterNames, name)
	}
	sort.Strings(parameterNames)
	entry := model.DatasetQueryLog{
		DatasetID:      dataset.ID,
		RevisionID:     revision.ID,
		DatasetCode:    dataset.Code,
		RequestHash:    hex.EncodeToString(hash[:]),
		ParameterNames: strings.Join(parameterNames, ","),
		DurationMS:     result.Duration,
		Rows:           len(result.Rows),
		Success:        executeErr == nil,
	}
	if identity != nil {
		entry.UserID = identity.UserID
		entry.AuthorityID = identity.AuthorityID
	}
	if executeErr != nil {
		entry.ErrorSummary = executeErr.Error()
		if len(entry.ErrorSummary) > 512 {
			entry.ErrorSummary = entry.ErrorSummary[:512]
		}
	}
	_ = global.GVA_DB.WithContext(datascope.WithSystem(context.WithoutCancel(ctx))).Create(&entry).Error
}

func resultColumns(fields []model.DatasetField, selected []string) []datasetRes.Column {
	if len(fields) == 0 {
		columns := make([]datasetRes.Column, 0, len(selected))
		for _, name := range selected {
			columns = append(columns, datasetRes.Column{
				Name: name, Label: name, Type: "string", Role: "dimension",
			})
		}
		return columns
	}
	allowed := make(map[string]struct{}, len(selected))
	for _, name := range selected {
		allowed[name] = struct{}{}
	}
	columns := make([]datasetRes.Column, 0, len(fields))
	for _, field := range fields {
		if len(allowed) > 0 {
			if _, exists := allowed[field.Name]; !exists {
				continue
			}
		} else if !field.Visible {
			continue
		}
		columns = append(columns, datasetRes.Column{
			Name: field.Name, Label: field.Label, Type: field.Type, Role: field.Role,
			OriginalType: field.OriginalType, DefaultAggregation: field.DefaultAggregation,
			Unit: field.Unit, TimeGrain: field.TimeGrain, Precision: field.Precision,
			Format: field.Format, Filterable: field.Filterable, Sortable: field.Sortable,
			Aggregatable: field.Aggregatable, Description: field.Description,
		})
	}
	return columns
}
