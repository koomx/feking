package model

import "github.com/koomx/feking/server/global"

// CrawlLabel 网页类型，由用户自己维护，不预置。和节点用途标签不是一回事。
type CrawlLabel struct {
	global.GVA_MODEL
	Name string `json:"name" gorm:"column:name;type:varchar(64);uniqueIndex;comment:网页类型"`
}

func (CrawlLabel) TableName() string {
	return "crawl_label"
}
