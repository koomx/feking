package service

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"time"

	"github.com/koomx/feking/server/plugin/crawler/model"
	tenderService "github.com/koomx/feking/server/plugin/tender/service"
)

const siteHash = "crawl:site"

func SiteSources() []model.SiteSource {
	return model.SiteSources()
}

func ListSites(source, keyword string) ([]model.SiteConfig, error) {
	db, err := Client()
	if err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	vals, err := db.HGetAll(ctx, siteHash).Result()
	if err != nil {
		return nil, errRedis
	}
	keyword = strings.TrimSpace(keyword)
	list := make([]model.SiteConfig, 0)
	for _, raw := range vals {
		var row model.SiteConfig
		if json.Unmarshal([]byte(raw), &row) != nil {
			continue
		}
		if source != "" && row.Source != source {
			continue
		}
		if keyword != "" && !strings.Contains(row.Name, keyword) && !strings.Contains(row.URL, keyword) && !strings.Contains(row.SiteCode, keyword) {
			continue
		}
		list = append(list, row)
	}
	return list, nil
}

func SaveSite(row model.SiteConfig) error {
	row.SiteCode = strings.TrimSpace(row.SiteCode)
	row.Name = strings.TrimSpace(row.Name)
	row.URL = strings.TrimSpace(row.URL)
	if row.Source == "" || row.SiteCode == "" || row.Name == "" || row.URL == "" {
		return errors.New("编号、名称和网址都要填")
	}
	base, exists, err := Load()
	if err != nil {
		return err
	}
	if !exists {
		base = model.DefaultConfig()
	}
	row.Level = orPositive(row.Level, base.Level)
	row.IntervalMin = orPositive(row.IntervalMin, base.IntervalMin)
	if row.DelayMs < 0 {
		row.DelayMs = base.DelayMs
	}
	row.Parallelism = orPositive(row.Parallelism, base.Parallelism)
	row.TimeoutSec = orPositive(row.TimeoutSec, base.TimeoutSec)
	if row.UserAgent == "" {
		row.UserAgent = base.UserAgent
	}
	raw, err := json.Marshal(row)
	if err != nil {
		return err
	}
	db, err := Client()
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	if err = db.HSet(ctx, siteHash, siteField(row.Source, row.SiteCode), string(raw)).Err(); err != nil {
		return errRedis
	}
	return nil
}

func ImportSites(source string) (added int, skipped int, err error) {
	if source != "tender" {
		return 0, 0, errors.New("不支持的来源")
	}
	base, exists, err := Load()
	if err != nil {
		return 0, 0, err
	}
	if !exists {
		base = model.DefaultConfig()
	}
	db, err := Client()
	if err != nil {
		return 0, 0, err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	existing, err := db.HKeys(ctx, siteHash).Result()
	if err != nil {
		return 0, 0, errRedis
	}
	have := map[string]struct{}{}
	for _, key := range existing {
		have[key] = struct{}{}
	}
	page := 1
	for {
		list, _, err := new(tenderService.TenderService).List("", "", page, 200)
		if err != nil {
			return added, skipped, err
		}
		if len(list) == 0 {
			break
		}
		for _, site := range list {
			field := siteField("tender", site.SiteCode)
			if _, ok := have[field]; ok {
				skipped++
				continue
			}
			row := model.SiteConfig{
				Source:      "tender",
				SiteCode:    site.SiteCode,
				Name:        site.Name,
				URL:         site.Url,
				Level:       base.Level,
				IntervalMin: base.IntervalMin,
				DelayMs:     base.DelayMs,
				Parallelism: base.Parallelism,
				TimeoutSec:  base.TimeoutSec,
				UserAgent:   base.UserAgent,
				Enabled:     base.Enabled,
			}
			raw, err := json.Marshal(row)
			if err != nil {
				return added, skipped, err
			}
			if err = db.HSet(ctx, siteHash, field, string(raw)).Err(); err != nil {
				return added, skipped, errRedis
			}
			have[field] = struct{}{}
			added++
		}
		if len(list) < 200 {
			break
		}
		page++
	}
	return added, skipped, nil
}

func siteField(source, code string) string {
	return source + ":" + code
}

func orPositive(value, fallback int) int {
	if value < 1 {
		return fallback
	}
	return value
}
