package model

import "github.com/koomx/feking/server/global"

// CrawlPage 一个已下载网页的记录。内容在 Redis，这里只做查询和统计。
type CrawlPage struct {
	global.GVA_MODEL
	PageKey     string `json:"pageKey" gorm:"column:page_key;type:varchar(64);uniqueIndex;comment:页面key"`
	URL         string `json:"url" gorm:"column:url;type:varchar(1000);comment:页面地址"`
	Title       string `json:"title" gorm:"column:title;type:varchar(500);comment:标题"`
	SiteID      uint   `json:"siteId" gorm:"column:site_id;index;comment:站点"`
	MapID       uint   `json:"mapId" gorm:"column:map_id;index;comment:节点，0为站点根"`
	LabelID     uint   `json:"labelId" gorm:"column:label_id;index;comment:网页分类"`
	DownloadedAt int64 `json:"downloadedAt" gorm:"column:downloaded_at;index;comment:下载时间戳"`
	ProcessedAt  int64 `json:"processedAt" gorm:"column:processed_at;index;comment:处理时间戳，0为未处理"`
	StatusCode   int   `json:"statusCode" gorm:"column:status_code"`
	ContentType  string `json:"contentType" gorm:"column:content_type;type:varchar(128)"`
}

func (CrawlPage) TableName() string {
	return "crawler_page"
}
