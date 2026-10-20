package service

import (
	"net/url"
	"strings"
	"sync"
	"time"

	"github.com/gocolly/colly/v2"
	"github.com/koomx/feking/server/global"
	"github.com/koomx/feking/server/plugin/crawl/model"
)

type CrawlService struct{}

var CrawlServiceApp = new(CrawlService)

var (
	runMu   sync.Mutex
	running bool
	timer   *time.Timer
)

func (s *CrawlService) Get() (model.CrawlTask, error) {
	var task model.CrawlTask
	err := global.GVA_DB.Order("id asc").First(&task).Error
	return task, err
}

func (s *CrawlService) Save(task model.CrawlTask) (model.CrawlTask, error) {
	task.URL = strings.TrimSpace(task.URL)
	parsed, err := url.ParseRequestURI(task.URL)
	if err != nil || parsed.Host == "" || (parsed.Scheme != "http" && parsed.Scheme != "https") {
		return task, errBadURL
	}
	if task.Level < 1 {
		task.Level = 1
	}
	if task.IntervalMin < 1 {
		task.IntervalMin = 1
	}
	var current model.CrawlTask
	err = global.GVA_DB.Order("id asc").First(&current).Error
	if err == nil {
		task.ID = current.ID
		task.LastRunAt = current.LastRunAt
		task.LastError = current.LastError
		task.LastCount = current.LastCount
		task.RunID = current.RunID
		err = global.GVA_DB.Save(&task).Error
	} else {
		err = global.GVA_DB.Create(&task).Error
	}
	if err != nil {
		return task, err
	}
	Schedule(task)
	return task, nil
}

func (s *CrawlService) Pages(page, pageSize int) ([]model.CrawlPage, int64, error) {
	task, err := s.Get()
	if err != nil {
		return nil, 0, err
	}
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 20
	}
	db := global.GVA_DB.Model(&model.CrawlPage{}).Where("task_id = ? AND run_id = ?", task.ID, task.RunID)
	var total int64
	if err = db.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var list []model.CrawlPage
	err = db.Order("id asc").Offset((page - 1) * pageSize).Limit(pageSize).Find(&list).Error
	return list, total, err
}

func Schedule(task model.CrawlTask) {
	if timer != nil {
		timer.Stop()
		timer = nil
	}
	if !task.Enabled || task.IntervalMin < 1 || task.URL == "" {
		return
	}
	delay := time.Duration(task.IntervalMin) * time.Minute
	timer = time.AfterFunc(delay, func() {
		_ = CrawlServiceApp.Run()
		var latest model.CrawlTask
		if err := global.GVA_DB.Order("id asc").First(&latest).Error; err == nil {
			Schedule(latest)
		}
	})
}

func (s *CrawlService) Run() error {
	runMu.Lock()
	if running {
		runMu.Unlock()
		return errBusy
	}
	running = true
	runMu.Unlock()
	defer func() {
		runMu.Lock()
		running = false
		runMu.Unlock()
	}()

	task, err := s.Get()
	if err != nil {
		return err
	}
	parsed, err := url.Parse(task.URL)
	if err != nil || parsed.Host == "" {
		return errBadURL
	}
	runID := task.RunID + 1
	pages := make([]model.CrawlPage, 0)
	var pageMu sync.Mutex

	c := colly.NewCollector(
		colly.MaxDepth(task.Level),
		colly.AllowedDomains(parsed.Hostname()),
		colly.IgnoreRobotsTxt(),
		colly.UserAgent("Mozilla/5.0 (compatible; feking-crawl/1.0)"),
	)
	c.SetRequestTimeout(20 * time.Second)
	_ = c.Limit(&colly.LimitRule{DomainGlob: "*", Parallelism: 2, Delay: time.Second})
	c.OnHTML("a[href]", func(e *colly.HTMLElement) {
		link := e.Request.AbsoluteURL(strings.TrimSpace(e.Attr("href")))
		if link == "" {
			return
		}
		u, err := url.Parse(link)
		if err != nil || u.Host != parsed.Host {
			return
		}
		u.Fragment = ""
		if u.Scheme != "http" && u.Scheme != "https" {
			return
		}
		_ = e.Request.Visit(u.String())
	})
	c.OnResponse(func(r *colly.Response) {
		title := ""
		if i := strings.Index(strings.ToLower(string(r.Body)), "<title>"); i >= 0 {
			rest := string(r.Body)[i+7:]
			if j := strings.Index(strings.ToLower(rest), "</title>"); j >= 0 {
				title = strings.TrimSpace(rest[:j])
			}
		}
		if len(title) > 300 {
			title = title[:300]
		}
		pageMu.Lock()
		pages = append(pages, model.CrawlPage{
			TaskID:     task.ID,
			RunID:      runID,
			URL:        r.Request.URL.String(),
			Depth:      r.Request.Depth,
			StatusCode: r.StatusCode,
			Title:      title,
		})
		pageMu.Unlock()
	})
	visitErr := c.Visit(task.URL)
	c.Wait()

	now := time.Now()
	task.RunID = runID
	task.LastRunAt = &now
	task.LastCount = len(pages)
	task.LastError = ""
	if visitErr != nil && len(pages) == 0 {
		task.LastError = visitErr.Error()
		if len(task.LastError) > 500 {
			task.LastError = task.LastError[:500]
		}
	}
	if err = global.GVA_DB.Save(&task).Error; err != nil {
		return err
	}
	if len(pages) > 0 {
		if err = global.GVA_DB.Create(&pages).Error; err != nil {
			return err
		}
	}
	_ = global.GVA_DB.Where("task_id = ? AND run_id < ?", task.ID, runID).Delete(&model.CrawlPage{}).Error
	if visitErr != nil && len(pages) == 0 {
		return visitErr
	}
	return nil
}
