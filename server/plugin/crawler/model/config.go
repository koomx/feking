package model

import "github.com/koomx/feking/server/global"

// CrawlConfig 通用配置存根，只有一行。
type CrawlConfig struct {
	global.GVA_MODEL
	Level       int    `json:"level" gorm:"column:level"`
	IntervalMin int    `json:"intervalMin" gorm:"column:interval_min"`
	DelayMs     int    `json:"delayMs" gorm:"column:delay_ms"`
	Parallelism int    `json:"parallelism" gorm:"column:parallelism"`
	TimeoutSec  int    `json:"timeoutSec" gorm:"column:timeout_sec"`
	UserAgent   string `json:"userAgent" gorm:"column:user_agent;type:varchar(255)"`
	Enabled     bool   `json:"enabled" gorm:"column:enabled"`
}

func (CrawlConfig) TableName() string {
	return "crawl_config"
}

// Config 是通用配置的读写结构。
type Config struct {
	Level       int    `json:"level"`
	IntervalMin int    `json:"intervalMin"`
	DelayMs     int    `json:"delayMs"`
	Parallelism int    `json:"parallelism"`
	TimeoutSec  int    `json:"timeoutSec"`
	UserAgent   string `json:"userAgent"`
	Enabled     bool   `json:"enabled"`
}

func DefaultConfig() Config {
	return Config{
		Level:       1,
		IntervalMin: 60,
		DelayMs:     1000,
		Parallelism: 2,
		TimeoutSec:  20,
		UserAgent:   "Mozilla/5.0 (compatible; feking-crawl/1.0)",
		Enabled:     false,
	}
}
