package model

import "github.com/koomx/feking/server/global"

// CrawlTag 网站节点用途，由用户自己维护，不预置。
type CrawlTag struct {
	global.GVA_MODEL
	Name string `json:"name" gorm:"column:name;type:varchar(64);uniqueIndex;comment:标签名称"`
}

func (CrawlTag) TableName() string {
	return "crawl_tag"
}
