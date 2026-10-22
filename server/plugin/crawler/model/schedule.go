package model

import "github.com/koomx/feking/server/global"

// CrawlSchedule 一次启动调度的历史。
type CrawlSchedule struct {
	global.GVA_MODEL
	SiteID uint   `json:"siteId" gorm:"column:site_id;index:idx_crawl_schedule_node"`
	MapID  uint   `json:"mapId" gorm:"column:map_id;index:idx_crawl_schedule_node"`
	TaskID string `json:"taskId" gorm:"column:task_id;type:varchar(64);index"`
	At     int64  `json:"at" gorm:"column:at"`
}

func (CrawlSchedule) TableName() string { return "crawl_schedule" }
