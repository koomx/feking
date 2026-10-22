package service

import (
	"context"
	"errors"
	"net/url"
	"regexp"
	"strings"
	"sync/atomic"
	"time"

	"github.com/gocolly/colly/v2"
	"github.com/koomx/feking/server/global"
	"github.com/koomx/feking/server/plugin/crawler/model"
	"go.uber.org/zap"
)

const downloadGap = 2 * time.Second

func downloaderLoop(ctx context.Context, _ string) {
	var running atomic.Int32
	for {
		if ctx.Err() != nil {
			return
		}
		if running.Load() > 10 {
			time.Sleep(100 * time.Millisecond)
			continue
		}
		db, err := Client()
		if err != nil {
			time.Sleep(100 * time.Millisecond)
			continue
		}
		taskID, err := db.LPop(ctx, keyWait).Result()
		if err != nil || taskID == "" {
			time.Sleep(100 * time.Millisecond)
			continue
		}
		if err = takeTask(taskID); err != nil {
			zap.L().Warn("取出下载任务失败", zap.String("task", taskID), zap.Error(err))
			continue
		}
		running.Add(1)
		go func(id string) {
			defer running.Add(-1)
			downloadTask(id)
		}(taskID)
	}
}

func takeTask(taskID string) error {
	db, err := Client()
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	fields, err := db.HGetAll(ctx, taskKey(taskID)).Result()
	if err != nil {
		return err
	}
	if err = db.RPush(ctx, keyRun, taskID).Err(); err != nil {
		return err
	}
	if err = db.HSet(ctx, taskKey(taskID), "status", "正在下载").Err(); err != nil {
		return err
	}
	siteID := fields["siteId"]
	mapID := fields["mapId"]
	if siteID != "" {
		_ = db.HSet(ctx, "crawl:node:"+siteID+":"+mapID, "running", taskID).Err()
	}
	return nil
}

func downloadTask(taskID string) {
	defer finishTask(taskID)
	db, err := Client()
	if err != nil {
		zap.L().Warn("下载任务失败", zap.String("task", taskID), zap.Error(err))
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	fields, err := db.HGetAll(ctx, taskKey(taskID)).Result()
	cancel()
	if err != nil {
		zap.L().Warn("下载任务失败", zap.String("task", taskID), zap.Error(err))
		return
	}
	siteID, mapID := parseIDs(fields["siteId"], fields["mapId"])
	if siteID == 0 {
		return
	}
	seed, err := seedURL(siteID, mapID)
	if err != nil {
		zap.L().Warn("种子地址失败", zap.String("task", taskID), zap.Error(err))
		return
	}
	setting, _, _ := LoadNodeConfig(siteID, mapID)
	links := fetchLinks(seed, setting)
	links = filterLinks(links, setting.Whitelist, setting.Blacklist)
	var saved []string
	for _, link := range links {
		time.Sleep(downloadGap)
		if PageStored(link) {
			break
		}
		title, body, code, err := fetchPage(link, setting)
		if err != nil {
			zap.L().Warn("下载失败", zap.String("task", taskID), zap.String("url", link), zap.Error(err))
			continue
		}
		if err = SaveDownloaded(siteID, mapID, link, title, body, code); err != nil {
			zap.L().Warn("写入存储失败", zap.String("task", taskID), zap.String("url", link), zap.Error(err))
			continue
		}
		saved = append(saved, link)
		_ = db.HSet(context.Background(), taskKey(taskID), "downloaded", len(saved)).Err()
	}
	ctx, cancel = context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	_ = db.HSet(ctx, taskKey(taskID),
		"total", len(links),
		"downloaded", len(saved),
		"urls", stringsJoin(saved),
	).Err()
}

func finishTask(taskID string) {
	db, err := Client()
	if err != nil {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	_ = db.LRem(ctx, keyRun, 0, taskID).Err()
	_ = db.RPush(ctx, keyDone, taskID).Err()
	_ = db.HSet(ctx, taskKey(taskID), "status", "下载完成").Err()
	fields, _ := db.HGetAll(ctx, taskKey(taskID)).Result()
	if fields["siteId"] != "" {
		key := "crawl:node:" + fields["siteId"] + ":" + fields["mapId"]
		cur, _ := db.HGet(ctx, key, "running").Result()
		if cur == taskID {
			_ = db.HDel(ctx, key, "running").Err()
		}
	}
}

func fetchLinks(seed string, setting model.NodeSetting) []string {
	host := hostOf(seed)
	var links []string
	c := collector(seed, setting)
	c.OnHTML("a[href]", func(e *colly.HTMLElement) {
		if e.Request.URL.String() != seed {
			return
		}
		link := cleanURL(e.Request.AbsoluteURL(stringsTrim(e.Attr("href"))), host)
		if link != "" && link != seed {
			links = append(links, link)
		}
	})
	if err := c.Visit(seed); err != nil {
		zap.L().Warn("下载种子失败", zap.String("url", seed), zap.Error(err))
	}
	c.Wait()
	return unique(links)
}

func fetchPage(raw string, setting model.NodeSetting) (string, string, int, error) {
	var title, body string
	var code int
	var visitErr error
	c := collector(raw, setting)
	c.OnResponse(func(r *colly.Response) {
		code = r.StatusCode
		body = string(r.Body)
		title = pageTitle(body)
	})
	c.OnError(func(_ *colly.Response, err error) { visitErr = err })
	if err := c.Visit(raw); err != nil && visitErr == nil {
		visitErr = err
	}
	c.Wait()
	if visitErr != nil {
		return "", "", code, visitErr
	}
	if stringsTrim(body) == "" {
		return "", "", code, errors.New("页面没有内容")
	}
	return title, body, code, nil
}

func collector(raw string, setting model.NodeSetting) *colly.Collector {
	c := colly.NewCollector(colly.AllowedDomains(hostOf(raw)), colly.IgnoreRobotsTxt(), colly.UserAgent(setting.UserAgent))
	sec := setting.TimeoutSec
	if sec < 1 {
		sec = 20
	}
	c.SetRequestTimeout(time.Duration(sec) * time.Second)
	return c
}

func filterLinks(links []string, whitelist, blacklist string) []string {
	white, whiteOn := compileRule(whitelist)
	black, blackOn := compileRule(blacklist)
	var out []string
	for _, link := range links {
		if whiteOn && !white.MatchString(link) {
			continue
		}
		if blackOn && black.MatchString(link) {
			continue
		}
		out = append(out, link)
	}
	return out
}

func compileRule(expr string) (*regexp.Regexp, bool) {
	expr = stringsTrim(expr)
	if expr == "" {
		return nil, false
	}
	re, err := regexp.Compile(expr)
	if err != nil {
		zap.L().Warn("正则无效", zap.String("expr", expr), zap.Error(err))
		return nil, false
	}
	return re, true
}

func cleanURL(raw, host string) string {
	raw = stringsTrim(raw)
	u, err := url.Parse(raw)
	if err != nil || u.Host == "" || u.Host != host {
		return ""
	}
	if u.Scheme != "http" && u.Scheme != "https" {
		return ""
	}
	u.Fragment = ""
	return u.String()
}

func seedURL(siteID, mapID uint) (string, error) {
	var site model.CrawlSite
	if err := global.GVA_DB.First(&site, siteID).Error; err != nil {
		return "", err
	}
	if mapID == 0 {
		return stringsTrim(site.RootURL), nil
	}
	var node model.CrawlMap
	if err := global.GVA_DB.Where("id = ? AND site_id = ?", mapID, siteID).First(&node).Error; err != nil {
		return "", err
	}
	base, err := url.Parse(stringsTrim(site.RootURL))
	if err != nil {
		return "", err
	}
	ref, err := url.Parse(stringsTrim(node.Path))
	if err != nil {
		return "", err
	}
	return base.ResolveReference(ref).String(), nil
}

func parseIDs(site, mapID string) (uint, uint) {
	return uint(atoi(site)), uint(atoi(mapID))
}

func atoi(s string) int {
	n := 0
	for _, c := range s {
		if c < '0' || c > '9' {
			break
		}
		n = n*10 + int(c-'0')
	}
	return n
}

func hostOf(raw string) string {
	u, err := url.Parse(raw)
	if err != nil {
		return ""
	}
	return u.Host
}

func pageTitle(body string) string {
	low := strings.ToLower(body)
	i := strings.Index(low, "<title>")
	if i < 0 {
		return ""
	}
	rest := body[i+7:]
	j := strings.Index(strings.ToLower(rest), "</title>")
	if j < 0 {
		return ""
	}
	title := stringsTrim(rest[:j])
	if len(title) > 300 {
		title = title[:300]
	}
	return title
}

func unique(in []string) []string {
	seen := map[string]bool{}
	var out []string
	for _, item := range in {
		if item == "" || seen[item] {
			continue
		}
		seen[item] = true
		out = append(out, item)
	}
	return out
}

func stringsTrim(s string) string { return strings.TrimSpace(s) }

func stringsJoin(items []string) string { return strings.Join(items, "\n") }
