package model

import "github.com/koomx/feking/server/global"

// CrawlSite 一个源站，站点地图的树根。
type CrawlSite struct {
	global.GVA_MODEL
	Name       string `json:"name" gorm:"column:name;type:varchar(128);comment:站点名"`
	RootURL    string `json:"rootUrl" gorm:"column:root_url;type:varchar(500);uniqueIndex;comment:根地址"`
	Rank       int    `json:"rank" gorm:"column:rank;comment:重要程度"`
	RegionCode string `json:"regionCode" gorm:"column:region_code;type:varchar(12);index;comment:行政区划代码"`
	CategoryID uint   `json:"categoryId" gorm:"column:category_id;index;comment:网站类型"`
}

func (CrawlSite) TableName() string {
	return "crawl_site"
}

// CrawlMap 站点地图节点。path 是从站点根开始的相对路径。
type CrawlMap struct {
	global.GVA_MODEL
	SiteID   uint   `json:"siteId" gorm:"column:site_id;uniqueIndex:uk_crawl_map_path;comment:站点"`
	ParentID uint   `json:"parentId" gorm:"column:parent_id;comment:父节点，0 表示挂在根上"`
	Depth    int    `json:"depth" gorm:"column:depth;comment:层级"`
	Path     string `json:"path" gorm:"column:path;type:varchar(500);uniqueIndex:uk_crawl_map_path;comment:相对 path"`
	Name     string `json:"name" gorm:"column:name;type:varchar(128);comment:节点名称"`
	TagID    uint   `json:"tagId" gorm:"column:tag_id;index;comment:用途标签"`
}

func (CrawlMap) TableName() string {
	return "crawl_map"
}
