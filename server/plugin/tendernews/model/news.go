package model

import (
	"time"

	"github.com/koomx/feking/server/global"
)

// TenderNews 招标新闻
type TenderNews struct {
	global.GVA_MODEL
	NewsCode     string    `json:"newsCode" gorm:"column:news_code;type:varchar(16);index;comment:新闻编号"`
	SiteCode     string    `json:"siteCode" gorm:"column:site_code;type:varchar(16);index;comment:来源网址编号"`
	Title        string    `json:"title" gorm:"column:title;type:varchar(200);comment:标题"`
	Url          string    `json:"url" gorm:"column:url;type:varchar(500);comment:具体网址"`
	Content      string    `json:"content" gorm:"column:content;type:text;comment:正文"`
	PublishDate  time.Time `json:"publishDate" gorm:"column:publish_date;type:date;comment:发布日期"`
	ExpireDate   time.Time `json:"expireDate" gorm:"column:expire_date;type:date;comment:过期日期"`
	HandleStatus int       `json:"handleStatus" gorm:"column:handle_status;default:0;comment:0未处理 1投标成功 2放弃投标"`
	NeedPush     int       `json:"needPush" gorm:"column:need_push;default:0;comment:0不推送 1要推送"`
	Pushed       int       `json:"pushed" gorm:"column:pushed;default:0;comment:0未推送 1已推送"`
}

func (TenderNews) TableName() string {
	return "tender_news"
}

// TenderNewsRead 当前用户是否已读
type TenderNewsRead struct {
	global.GVA_MODEL
	UserID   uint      `json:"userId" gorm:"column:user_id;uniqueIndex:uk_news_read;comment:用户"`
	NewsCode string    `json:"newsCode" gorm:"column:news_code;type:varchar(16);uniqueIndex:uk_news_read;comment:新闻编号"`
	ReadAt   time.Time `json:"readAt" gorm:"column:read_at;comment:阅读时间"`
}

func (TenderNewsRead) TableName() string {
	return "tender_news_read"
}

type TenderNewsView struct {
	TenderNews
	Read       bool   `json:"read" gorm:"column:read_flag"`
	SiteName   string `json:"siteName" gorm:"column:site_name"`
	SiteUrl    string `json:"siteUrl" gorm:"column:site_url"`
	RegionName string `json:"regionName" gorm:"column:region_name"`
	Expired    bool   `json:"expired" gorm:"-"`
}

// TenderNewsNotify 招标新闻通知配置
type TenderNewsNotify struct {
	global.GVA_MODEL
	Channel  string `json:"channel" gorm:"column:channel;type:varchar(16);index;comment:渠道"`
	TargetID uint   `json:"targetId" gorm:"column:target_id;comment:渠道目标"`
	Enabled  int    `json:"enabled" gorm:"column:enabled;default:1;comment:1启用"`
}

func (TenderNewsNotify) TableName() string {
	return "tender_news_notify"
}

type NewsRegionStat struct {
	Code   string `json:"code"`
	Name   string `json:"name"`
	Active int64  `json:"active"`
	Unread int64  `json:"unread"`
}
