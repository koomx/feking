package model

import "github.com/koomx/feking/server/global"

// TenderSite 地方政府或全国的招标网址
type TenderSite struct {
	global.GVA_MODEL
	Name       string `json:"name" gorm:"column:name;type:varchar(128);comment:站点名称"`
	SiteCode   string `json:"siteCode" gorm:"column:site_code;type:varchar(16);index;comment:网址编号"`
	Url        string `json:"url" gorm:"column:url;type:varchar(500);comment:招标网址"`
	RegionCode string `json:"regionCode" gorm:"column:region_code;type:varchar(12);index;comment:行政区划代码"`
	Remark     string `json:"remark" gorm:"column:remark;type:varchar(500);comment:备注"`
}

func (TenderSite) TableName() string {
	return "tender_site"
}

type TenderSiteView struct {
	TenderSite
	RegionName  string `json:"regionName" gorm:"column:region_name"`
	RegionLevel int    `json:"regionLevel" gorm:"column:region_level"`
}

type RegionStat struct {
	Code  string `json:"code"`
	Name  string `json:"name"`
	Count int64  `json:"count"`
}
