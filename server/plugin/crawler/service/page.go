package service

import (
	"context"
	"crypto/sha1"
	"encoding/hex"
	"errors"
	"sort"
	"strings"
	"time"

	"github.com/koomx/feking/server/global"
	"github.com/koomx/feking/server/plugin/crawler/model"
	"gorm.io/gorm"
)

type PageInput struct {
	URL        string `json:"url"`
	Content    string `json:"content"`
	SiteID     uint   `json:"siteId"`
	MapID      uint   `json:"mapId"`
	Title      string `json:"title"`
	StatusCode int    `json:"statusCode"`
	LabelID    uint   `json:"labelId"`
}

func PageStat() (total int64, today int64, err error) {
	if err = global.GVA_DB.Model(&model.CrawlPage{}).Count(&total).Error; err != nil {
		return 0, 0, err
	}
	now := time.Now()
	start := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	err = global.GVA_DB.Model(&model.CrawlPage{}).
		Where("downloaded_at >= ? AND downloaded_at < ?", start.Unix(), start.Add(24*time.Hour).Unix()).
		Count(&today).Error
	return total, today, err
}

type PageField struct {
	Key   string `json:"key"`
	Value string `json:"value"`
}

type PageView struct {
	model.CrawlPage
	SiteName string      `json:"siteName"`
	Content  string      `json:"content,omitempty"`
	Fields   []PageField `json:"fields"`
}

func ListPage(url, title, processed string, siteID uint) ([]PageView, error) {
	db := global.GVA_DB.Model(&model.CrawlPage{})
	url = strings.TrimSpace(url)
	if url != "" {
		db = db.Where("url = ?", url)
	} else {
		title = strings.TrimSpace(title)
		if title != "" {
			db = db.Where("title LIKE ?", "%"+strings.ReplaceAll(title, "%", "")+"%")
		}
		switch processed {
		case "done":
			db = db.Where("processed_at > 0")
		case "all":
		default:
			db = db.Where("processed_at = 0")
		}
		if siteID > 0 {
			db = db.Where("site_id = ?", siteID)
		}
	}
	var rows []model.CrawlPage
	if err := db.Order("downloaded_at desc, id desc").Limit(10).Find(&rows).Error; err != nil {
		return nil, err
	}
	list := make([]PageView, 0, len(rows))
	for _, row := range rows {
		item := PageView{CrawlPage: row}
		var site model.CrawlSite
		if row.SiteID > 0 && global.GVA_DB.First(&site, row.SiteID).Error == nil {
			item.SiteName = site.Name
		}
		list = append(list, item)
	}
	return list, nil
}

func GetPage(id uint) (PageView, error) {
	var row model.CrawlPage
	if err := global.GVA_DB.First(&row, id).Error; err != nil {
		return PageView{}, errors.New("记录不存在")
	}
	item := PageView{CrawlPage: row, Fields: []PageField{}}
	var site model.CrawlSite
	if row.SiteID > 0 && global.GVA_DB.First(&site, row.SiteID).Error == nil {
		item.SiteName = site.Name
	}
	db, err := Client()
	if err != nil {
		return item, nil
	}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	vals, err := db.HGetAll(ctx, "crawl:page:"+row.PageKey).Result()
	if err != nil {
		return item, nil
	}
	item.Content = vals["content"]
	item.Fields = make([]PageField, 0, len(vals))
	reserved := map[string]bool{"url": true, "content": true, "title": true, "downloadedAt": true, "processedAt": true}
	for key, value := range vals {
		if reserved[key] {
			continue
		}
		item.Fields = append(item.Fields, PageField{Key: key, Value: value})
	}
	sort.Slice(item.Fields, func(i, j int) bool { return item.Fields[i].Key < item.Fields[j].Key })
	return item, nil
}

func ProcessPage(id uint, title string, labelID uint, fields []PageField) (model.CrawlPage, error) {
	title = strings.TrimSpace(title)
	if id == 0 || title == "" || labelID == 0 {
		return model.CrawlPage{}, errors.New("标题和网页分类都要填")
	}
	var label model.CrawlLabel
	if err := global.GVA_DB.First(&label, labelID).Error; err != nil {
		return model.CrawlPage{}, errors.New("网页分类不存在")
	}
	var row model.CrawlPage
	if err := global.GVA_DB.First(&row, id).Error; err != nil {
		return model.CrawlPage{}, errors.New("记录不存在")
	}
	row.Title = title
	row.LabelID = labelID
	row.ProcessedAt = time.Now().Unix()
	if err := global.GVA_DB.Save(&row).Error; err != nil {
		return model.CrawlPage{}, err
	}
	db, err := Client()
	if err != nil {
		return row, err
	}
	reserved := map[string]bool{"url": true, "content": true, "title": true, "downloadedAt": true, "processedAt": true}
	attrs := map[string]any{
		"title":       row.Title,
		"processedAt": row.ProcessedAt,
	}
	keep := map[string]bool{}
	for _, field := range fields {
		key := strings.TrimSpace(field.Key)
		if key == "" {
			continue
		}
		if reserved[key] {
			return row, errors.New(key + " 不是属性")
		}
		attrs[key] = field.Value
		keep[key] = true
	}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	keyName := "crawl:page:" + row.PageKey
	current, err := db.HGetAll(ctx, keyName).Result()
	if err != nil {
		return row, errors.New("属性写入失败")
	}
	var removed []string
	for key := range current {
		if !reserved[key] && !keep[key] {
			removed = append(removed, key)
		}
	}
	if len(removed) > 0 {
		if err = db.HDel(ctx, keyName, removed...).Err(); err != nil {
			return row, errors.New("属性写入失败")
		}
	}
	if err = db.HSet(ctx, keyName, attrs).Err(); err != nil {
		return row, errors.New("属性写入失败")
	}
	return row, nil
}

func DeletePage(id uint) error {
	if id == 0 {
		return errors.New("缺少记录")
	}
	var row model.CrawlPage
	if err := global.GVA_DB.First(&row, id).Error; err != nil {
		return errors.New("记录不存在")
	}
	if err := global.GVA_DB.Unscoped().Delete(&model.CrawlPage{}, id).Error; err != nil {
		return err
	}
	if db, err := Client(); err == nil {
		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		_ = db.Del(ctx, "crawl:page:"+row.PageKey).Err()
		cancel()
	}
	return nil
}

func ListPageSites() ([]model.CrawlSite, error) {
	var list []model.CrawlSite
	err := global.GVA_DB.Order("id asc").Find(&list).Error
	if list == nil {
		list = []model.CrawlSite{}
	}
	return list, err
}

func PageStored(rawURL string) bool {
	rawURL = strings.TrimSpace(rawURL)
	if rawURL == "" {
		return false
	}
	sum := sha1.Sum([]byte(rawURL))
	var n int64
	err := global.GVA_DB.Model(&model.CrawlPage{}).Where("page_key = ?", hex.EncodeToString(sum[:])).Count(&n).Error
	return err == nil && n > 0
}

func SaveDownloaded(siteID, mapID uint, rawURL, title, content string, statusCode int) error {
	_, err := savePage(PageInput{
		URL: rawURL, Content: content, SiteID: siteID, MapID: mapID, Title: title, StatusCode: statusCode,
	}, true)
	return err
}

func SavePage(in PageInput) (model.CrawlPage, error) {
	return savePage(in, false)
}

func savePage(in PageInput, downloaded bool) (model.CrawlPage, error) {
	in.URL = strings.TrimSpace(in.URL)
	in.Title = strings.TrimSpace(in.Title)
	if in.URL == "" || strings.TrimSpace(in.Content) == "" || in.SiteID == 0 || (!downloaded && in.LabelID == 0) {
		return model.CrawlPage{}, errors.New("地址、内容、站点和网页分类都要填")
	}
	if err := nodeExists(in.SiteID, in.MapID); err != nil {
		return model.CrawlPage{}, err
	}
	if !downloaded {
		var label model.CrawlLabel
		if err := global.GVA_DB.First(&label, in.LabelID).Error; err != nil {
			return model.CrawlPage{}, errors.New("网页分类不存在")
		}
	}
	sum := sha1.Sum([]byte(in.URL))
	pageKey := hex.EncodeToString(sum[:])
	now := time.Now().Unix()

	var row model.CrawlPage
	err := global.GVA_DB.Unscoped().Where("page_key = ?", pageKey).First(&row).Error
	created := false
	revived := false
	if errors.Is(err, gorm.ErrRecordNotFound) {
		row = model.CrawlPage{PageKey: pageKey}
		created = true
		err = nil
	}
	if err != nil {
		return model.CrawlPage{}, err
	}
	if !created && row.DeletedAt.Valid {
		row.DeletedAt = gorm.DeletedAt{}
		row.ProcessedAt = 0
		revived = true
	}
	row.URL = in.URL
	row.Title = in.Title
	row.SiteID = in.SiteID
	row.MapID = in.MapID
	row.StatusCode = in.StatusCode
	row.LabelID = in.LabelID
	row.DownloadedAt = now
	if created {
		err = global.GVA_DB.Create(&row).Error
	} else if revived {
		err = global.GVA_DB.Unscoped().Save(&row).Error
	} else {
		err = global.GVA_DB.Save(&row).Error
	}
	if err != nil {
		return model.CrawlPage{}, err
	}

	db, err := Client()
	if err != nil {
		if created {
			_ = global.GVA_DB.Delete(&model.CrawlPage{}, row.ID).Error
		}
		return model.CrawlPage{}, err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	err = db.HSet(ctx, "crawl:page:"+pageKey, map[string]any{
		"url":          in.URL,
		"content":      in.Content,
		"title":        in.Title,
		"downloadedAt": now,
	}).Err()
	if err != nil {
		if created {
			_ = global.GVA_DB.Delete(&model.CrawlPage{}, row.ID).Error
		}
		return model.CrawlPage{}, errors.New("内容写入失败")
	}
	return row, nil
}
