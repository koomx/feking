package model

import (
	"time"

	"github.com/koomx/feking/server/global"
)

// CrawlTask 一条抓取配置。Level 是从起始地址算起的层数，IntervalMin 是两次抓取的间隔分钟。
type CrawlTask struct {
	global.GVA_MODEL
	URL         string     `json:"url" gorm:"column:url;type:varchar(500);comment:起始地址"`
	Level       int        `json:"level" gorm:"column:level;comment:抓取层数"`
	IntervalMin int        `json:"intervalMin" gorm:"column:interval_min;comment:间隔分钟"`
	Enabled     bool       `json:"enabled" gorm:"column:enabled;comment:按间隔抓取"`
	LastRunAt   *time.Time `json:"lastRunAt" gorm:"column:last_run_at;comment:上次抓取时间"`
	LastError   string     `json:"lastError" gorm:"column:last_error;type:varchar(500);comment:上次错误"`
	LastCount   int        `json:"lastCount" gorm:"column:last_count;comment:上次抓到的页面数"`
	RunID       uint       `json:"runId" gorm:"column:run_id;comment:最近一次运行编号"`
}

func (CrawlTask) TableName() string {
	return "crawl_task"
}

// CrawlPage 一次运行里抓到的页面，只记地址和标题。
type CrawlPage struct {
	global.GVA_MODEL
	TaskID     uint   `json:"taskId" gorm:"column:task_id;index;comment:任务"`
	RunID      uint   `json:"runId" gorm:"column:run_id;index;comment:运行编号"`
	URL        string `json:"url" gorm:"column:url;type:varchar(500);comment:页面地址"`
	Depth      int    `json:"depth" gorm:"column:depth;comment:层数"`
	StatusCode int    `json:"statusCode" gorm:"column:status_code;comment:状态码"`
	Title      string `json:"title" gorm:"column:title;type:varchar(300);comment:标题"`
}

func (CrawlPage) TableName() string {
	return "crawl_page"
}
