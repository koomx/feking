package model

// SiteConfig 单个站点的抓取配置。Source 区分来源，招标网址是 tender。
type SiteConfig struct {
	Source      string `json:"source"`
	SiteCode    string `json:"siteCode"`
	Name        string `json:"name"`
	URL         string `json:"url"`
	Level       int    `json:"level"`
	IntervalMin int    `json:"intervalMin"`
	DelayMs     int    `json:"delayMs"`
	Parallelism int    `json:"parallelism"`
	TimeoutSec  int    `json:"timeoutSec"`
	UserAgent   string `json:"userAgent"`
	Enabled     bool   `json:"enabled"`
}

type SiteSource struct {
	Source string `json:"source"`
	Name   string `json:"name"`
}

func SiteSources() []SiteSource {
	return []SiteSource{
		{Source: "tender", Name: "招标网站"},
	}
}
