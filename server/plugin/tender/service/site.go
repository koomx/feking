package service

import (
	"errors"
	"fmt"
	"strings"

	"github.com/koomx/feking/server/global"
	regionModel "github.com/koomx/feking/server/plugin/region/model"
	"github.com/koomx/feking/server/plugin/tender/model"
	"gorm.io/gorm"
)

type TenderService struct{}

func (s *TenderService) Create(row model.TenderSite) error {
	if err := s.checkRegion(row.RegionCode); err != nil {
		return err
	}
	if row.Name == "" || row.Url == "" {
		return errors.New("名称和网址不能为空")
	}
	row.SiteCode = ""
	if err := global.GVA_DB.Create(&row).Error; err != nil {
		return err
	}
	code := fmt.Sprintf("B%06d", row.ID)
	return global.GVA_DB.Model(&model.TenderSite{}).Where("id = ?", row.ID).Update("site_code", code).Error
}

func (s *TenderService) Update(row model.TenderSite) error {
	if row.ID == 0 {
		return errors.New("缺少记录")
	}
	if err := s.checkRegion(row.RegionCode); err != nil {
		return err
	}
	if row.Name == "" || row.Url == "" {
		return errors.New("名称和网址不能为空")
	}
	return global.GVA_DB.Model(&model.TenderSite{}).Where("id = ?", row.ID).Updates(map[string]interface{}{
		"name":        row.Name,
		"url":         row.Url,
		"region_code": row.RegionCode,
		"remark":      row.Remark,
	}).Error
}

func (s *TenderService) Delete(id uint) error {
	return global.GVA_DB.Delete(&model.TenderSite{}, id).Error
}

func (s *TenderService) List(regionCode, keyword string, page, pageSize int) (list []model.TenderSiteView, total int64, err error) {
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 || pageSize > 200 {
		pageSize = 20
	}
	db := s.baseQuery()
	if regionCode != "" {
		db = s.applyRegion(db, regionCode)
	}
	if keyword != "" {
		db = db.Where("tender_site.name LIKE ? OR tender_site.url LIKE ? OR tender_site.site_code LIKE ?", "%"+keyword+"%", "%"+keyword+"%", "%"+keyword+"%")
	}
	if err = db.Count(&total).Error; err != nil {
		return
	}
	err = db.Order("tender_site.id desc").Offset((page - 1) * pageSize).Limit(pageSize).Find(&list).Error
	if list == nil {
		list = make([]model.TenderSiteView, 0)
	}
	return
}

func (s *TenderService) Stats(regionCode string) (total int64, list []model.RegionStat, err error) {
	list = make([]model.RegionStat, 0)
	if regionCode == "" {
		var provinces []regionModel.Region
		if err = global.GVA_DB.Where("level = ?", 1).Order("code").Find(&provinces).Error; err != nil {
			return
		}
		counts, err2 := s.countByPrefix("")
		if err2 != nil {
			err = err2
			return
		}
		for _, item := range provinces {
			n := counts[item.Code[:2]]
			total += n
			list = append(list, model.RegionStat{Code: item.Code, Name: item.Name, Count: n})
		}
		return
	}
	var region regionModel.Region
	if err = global.GVA_DB.Where("code = ? AND level = ?", regionCode, 1).Take(&region).Error; err != nil {
		err = errors.New("请选择省级区划")
		return
	}
	if total, err = s.countPrefix(regionCode[:2]); err != nil {
		return
	}
	if municipality(regionCode) {
		var areas []regionModel.Region
		if err = global.GVA_DB.Where("level = ? AND code LIKE ?", 3, regionCode[:2]+"%").Order("code").Find(&areas).Error; err != nil {
			return
		}
		counts, err2 := s.countExact(regionCode[:2])
		if err2 != nil {
			err = err2
			return
		}
		for _, item := range areas {
			list = append(list, model.RegionStat{Code: item.Code, Name: item.Name, Count: counts[item.Code]})
		}
		return
	}
	var cities []regionModel.Region
	if err = global.GVA_DB.Where("level = ? AND parent_code = ?", 2, regionCode).Order("code").Find(&cities).Error; err != nil {
		return
	}
	counts, err2 := s.countCity(regionCode[:2])
	if err2 != nil {
		err = err2
		return
	}
	exact, err2 := s.countExact(regionCode[:2])
	if err2 != nil {
		err = err2
		return
	}
	for _, item := range cities {
		if !directAdmin(item.Name) {
			list = append(list, model.RegionStat{Code: item.Code, Name: item.Name, Count: counts[item.Code]})
			continue
		}
		var children []regionModel.Region
		if err = global.GVA_DB.Where("level = ? AND parent_code = ?", 3, item.Code).Order("code").Find(&children).Error; err != nil {
			return
		}
		for _, child := range children {
			list = append(list, model.RegionStat{Code: child.Code, Name: child.Name, Count: exact[child.Code]})
		}
	}
	return
}

func directAdmin(name string) bool {
	return strings.Contains(name, "直辖")
}

func municipality(code string) bool {
	switch code[:2] {
	case "11", "12", "31", "50":
		return true
	default:
		return false
	}
}

func (s *TenderService) countPrefix(prefix string) (int64, error) {
	var n int64
	err := global.GVA_DB.Model(&model.TenderSite{}).Where("region_code LIKE ?", prefix+"%").Count(&n).Error
	return n, err
}

func (s *TenderService) countByPrefix(prefix string) (map[string]int64, error) {
	var codes []string
	db := global.GVA_DB.Model(&model.TenderSite{}).Where("region_code <> ?", "000000000000")
	if prefix != "" {
		db = db.Where("region_code LIKE ?", prefix+"%")
	}
	if err := db.Pluck("region_code", &codes).Error; err != nil {
		return nil, err
	}
	out := map[string]int64{}
	for _, code := range codes {
		if len(code) < 2 {
			continue
		}
		out[code[:2]]++
	}
	return out, nil
}

func (s *TenderService) countExact(prefix string) (map[string]int64, error) {
	type row struct {
		Code string
		Cnt  int64
	}
	var rows []row
	err := global.GVA_DB.Model(&model.TenderSite{}).
		Select("region_code as code, count(*) as cnt").
		Where("region_code LIKE ?", prefix+"%").
		Group("region_code").Scan(&rows).Error
	out := map[string]int64{}
	for _, item := range rows {
		out[item.Code] = item.Cnt
	}
	return out, err
}

func (s *TenderService) countCity(prefix string) (map[string]int64, error) {
	type row struct {
		Code string
		Cnt  int64
	}
	var rows []row
	err := global.GVA_DB.Raw(`
		SELECT CASE WHEN r.level = 3 THEN r.parent_code ELSE t.region_code END AS code, COUNT(*) AS cnt
		FROM tender_site t
		JOIN sys_region r ON r.code = t.region_code
		WHERE t.region_code LIKE ? AND r.level IN (2, 3) AND t.deleted_at IS NULL
		GROUP BY code
	`, prefix+"%").Scan(&rows).Error
	out := map[string]int64{}
	for _, item := range rows {
		out[item.Code] = item.Cnt
	}
	return out, err
}

func (s *TenderService) GetByCode(code string) (model.TenderSiteView, error) {
	var row model.TenderSiteView
	err := s.baseQuery().Where("tender_site.site_code = ?", code).Take(&row).Error
	return row, err
}

func (s *TenderService) ByRegion(regionCode string) ([]model.TenderSiteView, error) {
	var list []model.TenderSiteView
	err := s.applyRegion(s.baseQuery(), regionCode).Order("tender_site.id desc").Find(&list).Error
	if list == nil {
		list = make([]model.TenderSiteView, 0)
	}
	return list, err
}

func (s *TenderService) FillCode() error {
	var rows []model.TenderSite
	if err := global.GVA_DB.Where("site_code = '' OR site_code IS NULL").Find(&rows).Error; err != nil {
		return err
	}
	for _, row := range rows {
		code := fmt.Sprintf("B%06d", row.ID)
		if err := global.GVA_DB.Model(&model.TenderSite{}).Where("id = ?", row.ID).Update("site_code", code).Error; err != nil {
			return err
		}
	}
	return nil
}

func (s *TenderService) applyRegion(db *gorm.DB, regionCode string) *gorm.DB {
	var region regionModel.Region
	if err := global.GVA_DB.Where("code = ?", regionCode).Take(&region).Error; err != nil {
		return db.Where("tender_site.region_code = ?", regionCode)
	}
	if len(regionCode) < 12 {
		return db.Where("tender_site.region_code = ?", regionCode)
	}
	switch region.Level {
	case 1:
		return db.Where("tender_site.region_code LIKE ?", regionCode[:2]+"%")
	case 2:
		return db.Where(
			"tender_site.region_code = ? OR sys_region.parent_code = ?",
			regionCode, regionCode,
		)
	default:
		return db.Where("tender_site.region_code = ?", regionCode)
	}
}

func (s *TenderService) checkRegion(code string) error {
	var count int64
	err := global.GVA_DB.Model(&regionModel.Region{}).Where("code = ? AND enabled = ?", code, 1).Count(&count).Error
	if err != nil {
		return err
	}
	if count == 0 {
		return errors.New("地域不存在")
	}
	return nil
}

func (s *TenderService) baseQuery() *gorm.DB {
	return global.GVA_DB.Model(&model.TenderSite{}).
		Select("tender_site.*, sys_region.name AS region_name, sys_region.level AS region_level").
		Joins("LEFT JOIN sys_region ON sys_region.code = tender_site.region_code")
}
