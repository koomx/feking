package service

import (
	"errors"
	"fmt"
	"io"
	"strings"

	"github.com/koomx/feking/server/global"
	"github.com/koomx/feking/server/plugin/exchange"
	"github.com/koomx/feking/server/plugin/tender/model"
	"gorm.io/gorm"
)

var siteHeaders = []string{"编号", "名称", "网址", "行政区划代码", "地域", "备注"}

type ImportResult struct {
	Created int      `json:"created"`
	Updated int      `json:"updated"`
	Errors  []string `json:"errors"`
}

func (s *TenderService) Export(regionCode, keyword, format string) ([]byte, string, error) {
	db := s.baseQuery()
	if regionCode != "" {
		db = s.applyRegion(db, regionCode)
	}
	if keyword != "" {
		like := "%" + keyword + "%"
		db = db.Where("tender_site.name LIKE ? OR tender_site.url LIKE ? OR tender_site.site_code LIKE ?", like, like, like)
	}
	var list []model.TenderSiteView
	if err := db.Order("tender_site.id desc").Limit(5000).Find(&list).Error; err != nil {
		return nil, "", err
	}
	rows := make([][]string, 0, len(list)+1)
	rows = append(rows, siteHeaders)
	for _, item := range list {
		rows = append(rows, []string{item.SiteCode, item.Name, item.Url, item.RegionCode, item.RegionName, item.Remark})
	}
	body, _, err := exchange.Write(format, rows)
	name := "tender-sites.xlsx"
	if format == "csv" {
		name = "tender-sites.csv"
	}
	return body, name, err
}

func (s *TenderService) Template(format string) ([]byte, string, error) {
	body, _, err := exchange.Write(format, [][]string{siteHeaders})
	name := "tender-sites-template.xlsx"
	if format == "csv" {
		name = "tender-sites-template.csv"
	}
	return body, name, err
}

func (s *TenderService) Import(filename string, src io.Reader) (ImportResult, error) {
	var result ImportResult
	result.Errors = make([]string, 0)
	rows, err := exchange.Read(filename, src)
	if err != nil {
		return result, err
	}
	if len(rows) < 2 {
		return result, errors.New("没有数据行")
	}
	index := map[string]int{}
	for i, name := range rows[0] {
		index[strings.TrimSpace(strings.TrimPrefix(name, "\ufeff"))] = i
	}
	nameCol, okName := index["名称"]
	urlCol, okURL := index["网址"]
	regionCol, okRegion := index["行政区划代码"]
	if !okName || !okURL || !okRegion {
		return result, errors.New("表头需要包含名称、网址、行政区划代码")
	}
	codeCol, hasCode := index["编号"]
	remarkCol, hasRemark := index["备注"]
	for i, row := range rows[1:] {
		name := cell(row, nameCol)
		url := cell(row, urlCol)
		region := normalizeRegion(cell(row, regionCol))
		if name == "" && url == "" && region == "" {
			continue
		}
		remark := ""
		if hasRemark {
			remark = cell(row, remarkCol)
		}
		code := ""
		if hasCode {
			code = cell(row, codeCol)
		}
		if err = s.importRow(code, name, url, region, remark, &result); err != nil && len(result.Errors) < 20 {
			result.Errors = append(result.Errors, fmt.Sprintf("第%d行：%s", i+2, err.Error()))
		}
	}
	return result, nil
}

func (s *TenderService) importRow(code, name, url, region, remark string, result *ImportResult) error {
	if name == "" || url == "" {
		return errors.New("名称和网址不能为空")
	}
	if err := s.checkRegion(region); err != nil {
		return err
	}
	if code != "" {
		var existing model.TenderSite
		err := global.GVA_DB.Where("site_code = ?", code).First(&existing).Error
		if err == nil {
			err = global.GVA_DB.Model(&model.TenderSite{}).Where("id = ?", existing.ID).Updates(map[string]interface{}{
				"name":        name,
				"url":         url,
				"region_code": region,
				"remark":      remark,
			}).Error
			if err != nil {
				return err
			}
			result.Updated++
			return nil
		}
		if !errors.Is(err, gorm.ErrRecordNotFound) {
			return err
		}
	}
	if err := s.Create(model.TenderSite{Name: name, Url: url, RegionCode: region, Remark: remark}); err != nil {
		return err
	}
	result.Created++
	return nil
}

func normalizeRegion(code string) string {
	code = strings.TrimSpace(code)
	if len(code) == 6 {
		return code + "000000"
	}
	return code
}

func cell(row []string, index int) string {
	if index < 0 || index >= len(row) {
		return ""
	}
	return strings.TrimSpace(row[index])
}
