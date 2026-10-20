package service

import (
	"errors"
	"strings"

	"github.com/koomx/feking/server/global"
	"github.com/koomx/feking/server/plugin/crawler/model"
	regionModel "github.com/koomx/feking/server/plugin/region/model"
)

type SiteView struct {
	model.CrawlSite
	CategoryName string `json:"categoryName"`
	RegionName   string `json:"regionName"`
}

type MapView struct {
	model.CrawlMap
	TagName string `json:"tagName"`
}

type AtlasFilter struct {
	KeepID     uint
	Name       string
	NameMode   string
	CategoryID uint
	RankOp     string
	RankSet    bool
	Rank       int
}

func (f AtlasFilter) filtered() bool {
	return strings.TrimSpace(f.Name) != "" || f.CategoryID > 0 || (f.RankSet && f.RankOp != "")
}

func ListAtlas(filter AtlasFilter) ([]SiteView, error) {
	var rows []model.CrawlSite
	if filter.filtered() {
		db := global.GVA_DB.Model(&model.CrawlSite{})
		name := strings.TrimSpace(filter.Name)
		if name != "" {
			if filter.NameMode == "exact" {
				db = db.Where("name = ?", name)
			} else {
				db = db.Where("name LIKE ?", "%"+strings.ReplaceAll(name, "%", "")+"%")
			}
		}
		if filter.CategoryID > 0 {
			db = db.Where("category_id = ?", filter.CategoryID)
		}
		if filter.RankSet && filter.RankOp != "" {
			switch filter.RankOp {
			case "gt":
				db = db.Where("rank > ?", filter.Rank)
			case "gte":
				db = db.Where("rank >= ?", filter.Rank)
			case "lt":
				db = db.Where("rank < ?", filter.Rank)
			case "lte":
				db = db.Where("rank <= ?", filter.Rank)
			default:
				db = db.Where("rank = ?", filter.Rank)
			}
		}
		if err := db.Order("rank desc, id asc").Find(&rows).Error; err != nil {
			return nil, err
		}
	} else {
		if filter.KeepID > 0 {
			var kept model.CrawlSite
			if err := global.GVA_DB.First(&kept, filter.KeepID).Error; err == nil {
				rows = append(rows, kept)
			}
		}
		limit := 10 - len(rows)
		if limit > 0 {
			var rest []model.CrawlSite
			db := global.GVA_DB
			if filter.KeepID > 0 {
				db = db.Where("id <> ?", filter.KeepID)
			}
			if err := db.Order("RANDOM()").Limit(limit).Find(&rest).Error; err != nil {
				return nil, err
			}
			rows = append(rows, rest...)
		}
	}
	list := make([]SiteView, 0, len(rows))
	for _, row := range rows {
		item := SiteView{CrawlSite: row}
		var category model.CrawlCategory
		if row.CategoryID > 0 && global.GVA_DB.First(&category, row.CategoryID).Error == nil {
			item.CategoryName = category.Name
		}
		var region regionModel.Region
		if row.RegionCode != "" && global.GVA_DB.Where("code = ?", row.RegionCode).First(&region).Error == nil {
			item.RegionName = region.Name
		}
		list = append(list, item)
	}
	return list, nil
}

func SaveAtlas(row *model.CrawlSite) error {
	row.Name = strings.TrimSpace(row.Name)
	row.RootURL = strings.TrimSpace(row.RootURL)
	row.RegionCode = strings.TrimSpace(row.RegionCode)
	if row.Name == "" || row.RootURL == "" {
		return errors.New("名称和根地址不能为空")
	}
	if err := CategoryExists(row.CategoryID); err != nil {
		return err
	}
	var region regionModel.Region
	if err := global.GVA_DB.Where("code = ?", row.RegionCode).First(&region).Error; err != nil {
		return errors.New("地区不存在")
	}
	var err error
	if row.ID == 0 {
		err = global.GVA_DB.Create(row).Error
	} else {
		err = global.GVA_DB.Model(&model.CrawlSite{}).Where("id = ?", row.ID).Updates(map[string]any{
			"name":        row.Name,
			"root_url":    row.RootURL,
			"rank":        row.Rank,
			"region_code": row.RegionCode,
			"category_id": row.CategoryID,
		}).Error
	}
	if err != nil && strings.Contains(err.Error(), "UNIQUE") {
		return errors.New("根地址已存在")
	}
	return err
}

func DeleteAtlas(id uint) error {
	if id == 0 {
		return errors.New("缺少站点")
	}
	var count int64
	if err := global.GVA_DB.Model(&model.CrawlMap{}).Where("site_id = ?", id).Count(&count).Error; err != nil {
		return err
	}
	if count > 0 {
		return errors.New("先删除这个站点的地图节点")
	}
	return global.GVA_DB.Delete(&model.CrawlSite{}, id).Error
}

func ListMap(siteID uint) ([]MapView, error) {
	var rows []model.CrawlMap
	if err := global.GVA_DB.Where("site_id = ?", siteID).Order("path asc, id asc").Find(&rows).Error; err != nil {
		return nil, err
	}
	list := make([]MapView, 0, len(rows))
	for _, row := range rows {
		item := MapView{CrawlMap: row}
		var tag model.CrawlTag
		if row.TagID > 0 && global.GVA_DB.First(&tag, row.TagID).Error == nil {
			item.TagName = tag.Name
		}
		list = append(list, item)
	}
	return list, nil
}

func SaveMap(row model.CrawlMap) error {
	row.Name = strings.TrimSpace(row.Name)
	row.Path = strings.TrimSpace(row.Path)
	if row.SiteID == 0 || row.Name == "" || row.Path == "" {
		return errors.New("站点、名称和 path 不能为空")
	}
	if !strings.HasPrefix(row.Path, "/") {
		row.Path = "/" + row.Path
	}
	var site model.CrawlSite
	if err := global.GVA_DB.First(&site, row.SiteID).Error; err != nil {
		return errors.New("站点不存在")
	}
	var tag model.CrawlTag
	if err := global.GVA_DB.First(&tag, row.TagID).Error; err != nil {
		return errors.New("标签不存在")
	}
	row.Depth = 1
	if row.ParentID != 0 {
		var parent model.CrawlMap
		if err := global.GVA_DB.Where("id = ? AND site_id = ?", row.ParentID, row.SiteID).First(&parent).Error; err != nil {
			return errors.New("父节点不存在")
		}
		row.Depth = parent.Depth + 1
	}
	var err error
	if row.ID == 0 {
		err = global.GVA_DB.Create(&row).Error
	} else {
		err = global.GVA_DB.Model(&model.CrawlMap{}).Where("id = ? AND site_id = ?", row.ID, row.SiteID).Updates(map[string]any{
			"parent_id": row.ParentID,
			"depth":     row.Depth,
			"path":      row.Path,
			"name":      row.Name,
			"tag_id":    row.TagID,
		}).Error
	}
	if err != nil && strings.Contains(err.Error(), "UNIQUE") {
		return errors.New("这个 path 已存在")
	}
	return err
}

func DeleteMap(id uint) error {
	if id == 0 {
		return errors.New("缺少节点")
	}
	var count int64
	if err := global.GVA_DB.Model(&model.CrawlMap{}).Where("parent_id = ?", id).Count(&count).Error; err != nil {
		return err
	}
	if count > 0 {
		return errors.New("先删除子节点")
	}
	return global.GVA_DB.Delete(&model.CrawlMap{}, id).Error
}