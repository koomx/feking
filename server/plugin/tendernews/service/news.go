package service

import (
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/koomx/feking/server/global"
	"github.com/koomx/feking/server/model/system"
	feishuService "github.com/koomx/feking/server/plugin/feishu/service"
	regionModel "github.com/koomx/feking/server/plugin/region/model"
	siteModel "github.com/koomx/feking/server/plugin/tender/model"
	"github.com/koomx/feking/server/plugin/tendernews/model"
	"gorm.io/gorm"
)

type NewsService struct{}

func (s *NewsService) Create(row model.TenderNews) error {
	if row.Title == "" || row.Url == "" || row.SiteCode == "" || row.PublishDate.IsZero() || row.ExpireDate.IsZero() {
		return errors.New("标题、具体网址、来源网址和日期不能为空")
	}
	if row.NeedPush != 0 && row.NeedPush != 1 {
		return errors.New("是否推送不正确")
	}
	if err := s.checkSite(row.SiteCode); err != nil {
		return err
	}
	row.NewsCode = ""
	row.HandleStatus = 0
	if err := global.GVA_DB.Create(&row).Error; err != nil {
		return err
	}
	code := fmt.Sprintf("N%06d", row.ID)
	if err := global.GVA_DB.Model(&model.TenderNews{}).Where("id = ?", row.ID).Update("news_code", code).Error; err != nil {
		return err
	}
	if row.NeedPush != 1 {
		return nil
	}
	if err := s.push(row.ID, row.SiteCode, row.Title); err != nil {
		return fmt.Errorf("已保存，推送失败：%w", err)
	}
	return nil
}

func (s *NewsService) push(id uint, siteCode, title string) error {
	var site siteModel.TenderSite
	if err := global.GVA_DB.Where("site_code = ?", siteCode).First(&site).Error; err != nil {
		return errors.New("来源网址不存在")
	}
	var ids []uint
	if err := global.GVA_DB.Model(&model.TenderNewsNotify{}).Where("channel = ? AND enabled = ?", "feishu", 1).Pluck("target_id", &ids).Error; err != nil {
		return err
	}
	if len(ids) == 0 {
		return errors.New("没有启用的飞书群")
	}
	content := fmt.Sprintf("新招标 来自%s %s", site.Name, title)
	if err := new(feishuService.FeishuService).SendTextTo(ids, content); err != nil {
		return err
	}
	return global.GVA_DB.Model(&model.TenderNews{}).Where("id = ?", id).Update("pushed", 1).Error
}

func (s *NewsService) NotifyList(userID uint) ([]system.FeishuAuth, []uint, error) {
	groups := make([]system.FeishuAuth, 0)
	if err := global.GVA_DB.Where("user_id = ?", userID).Order("id desc").Find(&groups).Error; err != nil {
		return nil, nil, err
	}
	selected := make([]uint, 0)
	if len(groups) == 0 {
		return groups, selected, nil
	}
	own := make([]uint, 0, len(groups))
	for _, item := range groups {
		own = append(own, item.ID)
	}
	err := global.GVA_DB.Model(&model.TenderNewsNotify{}).
		Where("channel = ? AND enabled = ? AND target_id IN ?", "feishu", 1, own).
		Pluck("target_id", &selected).Error
	return groups, selected, err
}

func (s *NewsService) SaveNotify(userID uint, ids []uint) error {
	var own []uint
	if err := global.GVA_DB.Model(&system.FeishuAuth{}).Where("user_id = ?", userID).Pluck("id", &own).Error; err != nil {
		return err
	}
	allowed := map[uint]struct{}{}
	for _, id := range own {
		allowed[id] = struct{}{}
	}
	picked := make([]uint, 0, len(ids))
	seen := map[uint]struct{}{}
	for _, id := range ids {
		if _, ok := allowed[id]; !ok {
			return errors.New("飞书群不存在")
		}
		if _, ok := seen[id]; ok {
			continue
		}
		seen[id] = struct{}{}
		picked = append(picked, id)
	}
	return global.GVA_DB.Transaction(func(tx *gorm.DB) error {
		if len(own) > 0 {
			if err := tx.Unscoped().Where("channel = ? AND target_id IN ?", "feishu", own).Delete(&model.TenderNewsNotify{}).Error; err != nil {
				return err
			}
		}
		if len(picked) == 0 {
			return nil
		}
		rows := make([]model.TenderNewsNotify, 0, len(picked))
		for _, id := range picked {
			rows = append(rows, model.TenderNewsNotify{Channel: "feishu", TargetID: id, Enabled: 1})
		}
		return tx.Create(&rows).Error
	})
}

func (s *NewsService) Update(row model.TenderNews) error {
	if row.NewsCode == "" {
		return errors.New("缺少编号")
	}
	if row.Title == "" || row.Url == "" || row.SiteCode == "" || row.PublishDate.IsZero() || row.ExpireDate.IsZero() {
		return errors.New("标题、具体网址、来源网址和日期不能为空")
	}
	if row.NeedPush != 0 && row.NeedPush != 1 {
		return errors.New("是否推送不正确")
	}
	if err := s.checkSite(row.SiteCode); err != nil {
		return err
	}
	return global.GVA_DB.Model(&model.TenderNews{}).Where("news_code = ?", row.NewsCode).Updates(map[string]interface{}{
		"site_code":    row.SiteCode,
		"title":        row.Title,
		"url":          row.Url,
		"content":      row.Content,
		"publish_date": row.PublishDate,
		"expire_date":  row.ExpireDate,
		"need_push":    row.NeedPush,
	}).Error
}

func (s *NewsService) Handle(code string, status int) error {
	if status < 0 || status > 2 {
		return errors.New("处理状态不正确")
	}
	res := global.GVA_DB.Model(&model.TenderNews{}).Where("news_code = ?", code).Update("handle_status", status)
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return errors.New("新闻不存在")
	}
	return nil
}

func (s *NewsService) Delete(code string) error {
	if err := global.GVA_DB.Where("news_code = ?", code).Delete(&model.TenderNews{}).Error; err != nil {
		return err
	}
	return global.GVA_DB.Unscoped().Where("news_code = ?", code).Delete(&model.TenderNewsRead{}).Error
}

func (s *NewsService) List(userID uint, siteCode, handleStatus, read, expired, needPush string, page, pageSize int) (list []model.TenderNewsView, total int64, err error) {
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 || pageSize > 200 {
		pageSize = 20
	}
	db := s.baseQuery(userID)
	if siteCode != "" {
		db = db.Where("tender_news.site_code = ?", siteCode)
	}
	if handleStatus != "" {
		db = db.Where("tender_news.handle_status = ?", handleStatus)
	}
	if read == "1" {
		db = db.Where("tender_news_read.id IS NOT NULL")
	} else if read == "0" {
		db = db.Where("tender_news_read.id IS NULL")
	}
	today := time.Now().Format("2006-01-02")
	if expired == "1" {
		db = db.Where("tender_news.expire_date < ?", today)
	} else if expired == "0" {
		db = db.Where("tender_news.expire_date >= ?", today)
	}
	if needPush == "0" || needPush == "1" {
		db = db.Where("tender_news.need_push = ?", needPush)
	}
	if err = db.Count(&total).Error; err != nil {
		return
	}
	err = db.Order("tender_news.id desc").Offset((page - 1) * pageSize).Limit(pageSize).Find(&list).Error
	if list == nil {
		list = make([]model.TenderNewsView, 0)
	}
	s.markExpired(list)
	return
}

func (s *NewsService) Get(userID uint, code string) (model.TenderNewsView, error) {
	var row model.TenderNewsView
	err := s.baseQuery(userID).Where("tender_news.news_code = ?", code).Take(&row).Error
	if err != nil {
		return row, err
	}
	now := time.Now()
	read := model.TenderNewsRead{UserID: userID, NewsCode: code, ReadAt: now}
	var old model.TenderNewsRead
	err = global.GVA_DB.Where("user_id = ? AND news_code = ?", userID, code).First(&old).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		err = global.GVA_DB.Create(&read).Error
	}
	row.Read = true
	today := time.Now().Format("2006-01-02")
	row.Expired = !row.ExpireDate.IsZero() && row.ExpireDate.Format("2006-01-02") < today
	return row, err
}

func (s *NewsService) FillCode() error {
	var rows []model.TenderNews
	if err := global.GVA_DB.Where("news_code = '' OR news_code IS NULL").Find(&rows).Error; err != nil {
		return err
	}
	for _, row := range rows {
		code := fmt.Sprintf("N%06d", row.ID)
		if err := global.GVA_DB.Model(&model.TenderNews{}).Where("id = ?", row.ID).Update("news_code", code).Error; err != nil {
			return err
		}
	}
	return nil
}

func (s *NewsService) checkSite(code string) error {
	var count int64
	err := global.GVA_DB.Model(&siteModel.TenderSite{}).Where("site_code = ?", code).Count(&count).Error
	if err != nil {
		return err
	}
	if count == 0 {
		return errors.New("来源网址不存在")
	}
	return nil
}

func (s *NewsService) baseQuery(userID uint) *gorm.DB {
	return global.GVA_DB.Model(&model.TenderNews{}).
		Select("tender_news.*, tender_news_read.id IS NOT NULL AS read_flag, tender_site.name AS site_name, tender_site.url AS site_url, sys_region.name AS region_name").
		Joins("LEFT JOIN tender_news_read ON tender_news_read.news_code = tender_news.news_code AND tender_news_read.user_id = ? AND tender_news_read.deleted_at IS NULL", userID).
		Joins("LEFT JOIN tender_site ON tender_site.site_code = tender_news.site_code AND tender_site.deleted_at IS NULL").
		Joins("LEFT JOIN sys_region ON sys_region.code = tender_site.region_code")
}

func (s *NewsService) markExpired(list []model.TenderNewsView) {
	today := time.Now().Format("2006-01-02")
	for i := range list {
		list[i].Expired = !list[i].ExpireDate.IsZero() && list[i].ExpireDate.Format("2006-01-02") < today
	}
}

type newsPoint struct {
	RegionCode string
	Level      int
	ParentCode string
	ParentName string
	ExpireDate time.Time
	ReadID     *uint
}

type newsCount struct {
	Active int64
	Unread int64
}

func (s *NewsService) Stats(userID uint, regionCode string) (active, unread int64, list []model.NewsRegionStat, err error) {
	list = make([]model.NewsRegionStat, 0)
	points, err := s.loadPoints(userID)
	if err != nil {
		return
	}
	today := time.Now().Format("2006-01-02")
	if regionCode == "" {
		var provinces []regionModel.Region
		if err = global.GVA_DB.Where("level = ?", 1).Order("code").Find(&provinces).Error; err != nil {
			return
		}
		counts := map[string]*newsCount{}
		for _, item := range points {
			if len(item.RegionCode) < 2 || item.RegionCode == "000000000000" {
				continue
			}
			s.addCount(counts, item.RegionCode[:2], item, today)
			if !item.ExpireDate.IsZero() && item.ExpireDate.Format("2006-01-02") >= today {
				active++
			}
			if item.ReadID == nil {
				unread++
			}
		}
		for _, item := range provinces {
			n := counts[item.Code[:2]]
			stat := model.NewsRegionStat{Code: item.Code, Name: item.Name}
			if n != nil {
				stat.Active = n.Active
				stat.Unread = n.Unread
			}
			list = append(list, stat)
		}
		return
	}
	var region regionModel.Region
	if err = global.GVA_DB.Where("code = ? AND level = ?", regionCode, 1).Take(&region).Error; err != nil {
		err = errors.New("请选择省级区划")
		return
	}
	prefix := regionCode[:2]
	counts := map[string]*newsCount{}
	muni := newsMunicipality(prefix)
	for _, item := range points {
		if len(item.RegionCode) < 2 || item.RegionCode[:2] != prefix {
			continue
		}
		if !item.ExpireDate.IsZero() && item.ExpireDate.Format("2006-01-02") >= today {
			active++
		}
		if item.ReadID == nil {
			unread++
		}
		key := newsBucket(item, muni)
		if key != "" {
			s.addCount(counts, key, item, today)
		}
	}
	if muni {
		var areas []regionModel.Region
		if err = global.GVA_DB.Where("level = ? AND code LIKE ?", 3, prefix+"%").Order("code").Find(&areas).Error; err != nil {
			return
		}
		for _, item := range areas {
			list = append(list, statOf(item, counts))
		}
		return
	}
	var cities []regionModel.Region
	if err = global.GVA_DB.Where("level = ? AND parent_code = ?", 2, regionCode).Order("code").Find(&cities).Error; err != nil {
		return
	}
	for _, item := range cities {
		if !strings.Contains(item.Name, "直辖") {
			list = append(list, statOf(item, counts))
			continue
		}
		var children []regionModel.Region
		if err = global.GVA_DB.Where("level = ? AND parent_code = ?", 3, item.Code).Order("code").Find(&children).Error; err != nil {
			return
		}
		for _, child := range children {
			list = append(list, statOf(child, counts))
		}
	}
	return
}

func statOf(item regionModel.Region, counts map[string]*newsCount) model.NewsRegionStat {
	stat := model.NewsRegionStat{Code: item.Code, Name: item.Name}
	if n := counts[item.Code]; n != nil {
		stat.Active = n.Active
		stat.Unread = n.Unread
	}
	return stat
}

func (s *NewsService) addCount(counts map[string]*newsCount, key string, item newsPoint, today string) {
	n := counts[key]
	if n == nil {
		n = &newsCount{}
		counts[key] = n
	}
	if !item.ExpireDate.IsZero() && item.ExpireDate.Format("2006-01-02") >= today {
		n.Active++
	}
	if item.ReadID == nil {
		n.Unread++
	}
}

func newsBucket(item newsPoint, muni bool) string {
	if muni {
		if item.Level == 3 {
			return item.RegionCode
		}
		return ""
	}
	if item.Level == 3 && strings.Contains(item.ParentName, "直辖") {
		return item.RegionCode
	}
	if item.Level == 3 {
		return item.ParentCode
	}
	if item.Level == 2 {
		return item.RegionCode
	}
	return ""
}

func newsMunicipality(prefix string) bool {
	switch prefix {
	case "11", "12", "31", "50":
		return true
	default:
		return false
	}
}

func (s *NewsService) loadPoints(userID uint) ([]newsPoint, error) {
	var rows []newsPoint
	err := global.GVA_DB.Table("tender_news").
		Select("tender_site.region_code as region_code, sys_region.level as level, sys_region.parent_code as parent_code, parent.name as parent_name, tender_news.expire_date as expire_date, tender_news_read.id as read_id").
		Joins("JOIN tender_site ON tender_site.site_code = tender_news.site_code AND tender_site.deleted_at IS NULL").
		Joins("LEFT JOIN sys_region ON sys_region.code = tender_site.region_code").
		Joins("LEFT JOIN sys_region AS parent ON parent.code = sys_region.parent_code").
		Joins("LEFT JOIN tender_news_read ON tender_news_read.news_code = tender_news.news_code AND tender_news_read.user_id = ? AND tender_news_read.deleted_at IS NULL", userID).
		Where("tender_news.deleted_at IS NULL").
		Scan(&rows).Error
	return rows, err
}
