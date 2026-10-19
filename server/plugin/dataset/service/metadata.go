package service

import (
	"context"
	"fmt"
	"sort"
	"strings"

	"github.com/koomx/feking/server/global"
	common "github.com/koomx/feking/server/model/common/request"
	datasetRes "github.com/koomx/feking/server/plugin/dataset/model/response"
)

func (s DatasetService) ListTables(ctx context.Context, alias, keyword string, page, pageSize int) ([]datasetRes.TableInfo, int64, error) {
	db, err := resolveDatasetDB(alias)
	if err != nil {
		return nil, 0, err
	}
	tables, err := db.WithContext(ctx).Migrator().GetTables()
	if err != nil {
		return nil, 0, err
	}
	keyword = strings.ToLower(strings.TrimSpace(keyword))
	filtered := make([]string, 0, len(tables))
	for _, table := range tables {
		if keyword == "" || strings.Contains(strings.ToLower(table), keyword) {
			filtered = append(filtered, table)
		}
	}
	sort.Strings(filtered)
	info := common.PageInfo{Page: page, PageSize: pageSize}
	if info.PageSize <= 0 {
		info.PageSize = 20
	}
	limit, offset := info.LimitOffset()
	if offset >= len(filtered) {
		return []datasetRes.TableInfo{}, int64(len(filtered)), nil
	}
	end := offset + limit
	if end > len(filtered) {
		end = len(filtered)
	}
	result := make([]datasetRes.TableInfo, 0, end-offset)
	for _, table := range filtered[offset:end] {
		result = append(result, datasetRes.TableInfo{Name: table})
	}
	return result, int64(len(filtered)), nil
}

func (s DatasetService) ListColumns(ctx context.Context, alias, tableName string) ([]datasetRes.ColumnInfo, error) {
	if !isSafeQualifiedIdentifier(tableName) {
		return nil, fmt.Errorf("数据表名称不合法")
	}
	db, err := resolveDatasetDB(alias)
	if err != nil {
		return nil, err
	}
	if !db.WithContext(ctx).Migrator().HasTable(tableName) {
		return nil, fmt.Errorf("数据表 %s 不存在", tableName)
	}
	columns, err := db.WithContext(ctx).Migrator().ColumnTypes(tableName)
	if err != nil {
		return nil, err
	}
	result := make([]datasetRes.ColumnInfo, 0, len(columns))
	for _, column := range columns {
		nullable, _ := column.Nullable()
		comment, _ := column.Comment()
		result = append(result, datasetRes.ColumnInfo{
			Name: column.Name(), DatabaseType: column.DatabaseTypeName(), Comment: comment, Nullable: nullable,
		})
	}
	return result, nil
}

func (s DatasetService) ListConnections(context.Context) []string {
	aliases := make([]string, 0, len(global.GVA_CONFIG.DBList)+1)
	aliases = append(aliases, "system")
	seen := map[string]struct{}{"system": {}}
	for _, connection := range global.GVA_CONFIG.DBList {
		if connection.Disable || connection.AliasName == "" {
			continue
		}
		if _, exists := seen[connection.AliasName]; exists {
			continue
		}
		seen[connection.AliasName] = struct{}{}
		aliases = append(aliases, connection.AliasName)
	}
	if len(aliases) > 2 {
		sort.Strings(aliases[1:])
	}
	return aliases
}

func (s DatasetService) ParseSQL(sql string) ([]string, []string, error) {
	return analyzeDatasetSQL(sql)
}
