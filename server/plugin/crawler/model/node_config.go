package model

import "github.com/koomx/feking/server/global"

// CrawlNodeConfig 某个节点自己的抓取配置。MapID 为 0 表示站点根。
type CrawlNodeConfig struct {
	global.GVA_MODEL
	SiteID      uint   `json:"siteId" gorm:"column:site_id;uniqueIndex:uk_crawl_node_config"`
	MapID       uint   `json:"mapId" gorm:"column:map_id;uniqueIndex:uk_crawl_node_config"`
	Level       int    `json:"level" gorm:"column:level"`
	IntervalMin int    `json:"intervalMin" gorm:"column:interval_min"`
	DelayMs     int    `json:"delayMs" gorm:"column:delay_ms"`
	Parallelism int    `json:"parallelism" gorm:"column:parallelism"`
	TimeoutSec  int    `json:"timeoutSec" gorm:"column:timeout_sec"`
	UserAgent   string `json:"userAgent" gorm:"column:user_agent;type:varchar(255)"`
	Enabled     bool   `json:"enabled" gorm:"column:enabled"`
	Whitelist   string `json:"whitelist" gorm:"column:whitelist;type:text"`
	Blacklist   string `json:"blacklist" gorm:"column:blacklist;type:text"`
}

// NodeSetting 是节点配置的读写结构。白名单和黑名单是子页面 URL 的正则，可空。
type NodeSetting struct {
	Config
	Whitelist string `json:"whitelist"`
	Blacklist string `json:"blacklist"`
}

func (CrawlNodeConfig) TableName() string {
	return "crawl_node_config"
}
