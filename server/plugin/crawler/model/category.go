package model

import "github.com/koomx/feking/server/global"

// CrawlCategory 网站类型，由用户自己维护，不预置。
type CrawlCategory struct {
	global.GVA_MODEL
	Name string `json:"name" gorm:"column:name;type:varchar(64);uniqueIndex;comment:类型名称"`
}

func (CrawlCategory) TableName() string {
	return "crawl_category"
}
