package api

import (
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/koomx/feking/server/model/common/response"
	"github.com/koomx/feking/server/plugin/crawler/model"
	"github.com/koomx/feking/server/plugin/crawler/service"
)

type Api struct{}

func (a *Api) Redis(c *gin.Context) {
	meta, err := service.RedisMeta()
	if err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	response.OkWithData(meta, c)
}

func (a *Api) Get(c *gin.Context) {
	cfg, exists, err := service.Load()
	if err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	response.OkWithData(gin.H{
		"exists": exists,
		"config": cfg,
	}, c)
}

func (a *Api) Default(c *gin.Context) {
	response.OkWithData(model.DefaultConfig(), c)
}

func (a *Api) SiteSources(c *gin.Context) {
	response.OkWithData(service.SiteSources(), c)
}

func (a *Api) Sites(c *gin.Context) {
	list, err := service.ListSites(c.Query("source"), c.Query("keyword"))
	if err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	response.OkWithData(gin.H{"list": list}, c)
}

func (a *Api) ImportSites(c *gin.Context) {
	var body struct {
		Source string `json:"source"`
	}
	if err := c.ShouldBindJSON(&body); err != nil || body.Source == "" {
		response.FailWithMessage("参数异常", c)
		return
	}
	added, skipped, err := service.ImportSites(body.Source)
	if err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	response.OkWithData(gin.H{"added": added, "skipped": skipped}, c)
}

func (a *Api) SaveSite(c *gin.Context) {
	var row model.SiteConfig
	if err := c.ShouldBindJSON(&row); err != nil {
		response.FailWithMessage("参数异常", c)
		return
	}
	if err := service.SaveSite(row); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	response.OkWithMessage("已保存", c)
}

func (a *Api) Categories(c *gin.Context) {
	list, err := service.ListCategory()
	if err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	response.OkWithData(gin.H{"list": list}, c)
}

func (a *Api) CreateCategory(c *gin.Context) {
	var row model.CrawlCategory
	if err := c.ShouldBindJSON(&row); err != nil {
		response.FailWithMessage("参数异常", c)
		return
	}
	if err := service.CreateCategory(row); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	response.OkWithMessage("已新增", c)
}

func (a *Api) UpdateCategory(c *gin.Context) {
	var row model.CrawlCategory
	if err := c.ShouldBindJSON(&row); err != nil {
		response.FailWithMessage("参数异常", c)
		return
	}
	if err := service.UpdateCategory(row); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	response.OkWithMessage("已保存", c)
}

func (a *Api) DeleteCategory(c *gin.Context) {
	var row model.CrawlCategory
	if err := c.ShouldBindJSON(&row); err != nil || row.ID == 0 {
		response.FailWithMessage("参数异常", c)
		return
	}
	if err := service.DeleteCategory(row.ID); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	response.OkWithMessage("已删除", c)
}

func (a *Api) Tags(c *gin.Context) {
	list, err := service.ListTag()
	if err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	response.OkWithData(gin.H{"list": list}, c)
}

func (a *Api) CreateTag(c *gin.Context) {
	var row model.CrawlTag
	if err := c.ShouldBindJSON(&row); err != nil {
		response.FailWithMessage("参数异常", c)
		return
	}
	if err := service.CreateTag(row); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	response.OkWithMessage("已新增", c)
}

func (a *Api) UpdateTag(c *gin.Context) {
	var row model.CrawlTag
	if err := c.ShouldBindJSON(&row); err != nil {
		response.FailWithMessage("参数异常", c)
		return
	}
	if err := service.UpdateTag(row); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	response.OkWithMessage("已保存", c)
}

func (a *Api) DeleteTag(c *gin.Context) {
	var row model.CrawlTag
	if err := c.ShouldBindJSON(&row); err != nil || row.ID == 0 {
		response.FailWithMessage("参数异常", c)
		return
	}
	if err := service.DeleteTag(row.ID); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	response.OkWithMessage("已删除", c)
}

func (a *Api) Labels(c *gin.Context) {
	list, err := service.ListLabel()
	if err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	response.OkWithData(gin.H{"list": list}, c)
}

func (a *Api) CreateLabel(c *gin.Context) {
	var row model.CrawlLabel
	if err := c.ShouldBindJSON(&row); err != nil {
		response.FailWithMessage("参数异常", c)
		return
	}
	if err := service.CreateLabel(row); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	response.OkWithMessage("已新增", c)
}

func (a *Api) UpdateLabel(c *gin.Context) {
	var row model.CrawlLabel
	if err := c.ShouldBindJSON(&row); err != nil {
		response.FailWithMessage("参数异常", c)
		return
	}
	if err := service.UpdateLabel(row); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	response.OkWithMessage("已保存", c)
}

func (a *Api) DeleteLabel(c *gin.Context) {
	var row model.CrawlLabel
	if err := c.ShouldBindJSON(&row); err != nil || row.ID == 0 {
		response.FailWithMessage("参数异常", c)
		return
	}
	if err := service.DeleteLabel(row.ID); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	response.OkWithMessage("已删除", c)
}

func (a *Api) PageGet(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Query("id"), 10, 64)
	if id == 0 {
		response.FailWithMessage("参数异常", c)
		return
	}
	item, err := service.GetPage(uint(id))
	if err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	response.OkWithData(item, c)
}

func (a *Api) PageProcess(c *gin.Context) {
	var body struct {
		ID      uint                `json:"id"`
		Title   string              `json:"title"`
		LabelID uint                `json:"labelId"`
		Fields  []service.PageField `json:"fields"`
	}
	if err := c.ShouldBindJSON(&body); err != nil || body.ID == 0 {
		response.FailWithMessage("参数异常", c)
		return
	}
	row, err := service.ProcessPage(body.ID, body.Title, body.LabelID, body.Fields)
	if err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	response.OkWithData(row, c)
}

func (a *Api) PageDelete(c *gin.Context) {
	var body struct {
		ID uint `json:"id"`
	}
	if err := c.ShouldBindJSON(&body); err != nil || body.ID == 0 {
		response.FailWithMessage("参数异常", c)
		return
	}
	if err := service.DeletePage(body.ID); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	response.OkWithMessage("已删除", c)
}

func (a *Api) PageList(c *gin.Context) {
	siteID, _ := strconv.ParseUint(c.Query("siteId"), 10, 64)
	list, err := service.ListPage(c.Query("url"), c.Query("title"), c.Query("processed"), uint(siteID))
	if err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	response.OkWithData(gin.H{"list": list}, c)
}

func (a *Api) PageSites(c *gin.Context) {
	list, err := service.ListPageSites()
	if err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	response.OkWithData(gin.H{"list": list}, c)
}

func (a *Api) PageSave(c *gin.Context) {
	var in service.PageInput
	if err := c.ShouldBindJSON(&in); err != nil {
		response.FailWithMessage("参数异常", c)
		return
	}
	row, err := service.SavePage(in)
	if err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	response.OkWithData(row, c)
}

func (a *Api) PageStat(c *gin.Context) {
	total, today, err := service.PageStat()
	if err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	response.OkWithData(gin.H{"total": total, "today": today}, c)
}

func (a *Api) Save(c *gin.Context) {
	var cfg model.Config
	if err := c.ShouldBindJSON(&cfg); err != nil {
		response.FailWithMessage("参数异常", c)
		return
	}
	if err := service.Save(cfg); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	saved, _, err := service.Load()
	if err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	response.OkWithData(saved, c)
}

func (a *Api) NodeConfigGet(c *gin.Context) {
	siteID, _ := strconv.ParseUint(c.Query("siteId"), 10, 64)
	mapID, _ := strconv.ParseUint(c.Query("mapId"), 10, 64)
	if siteID == 0 {
		response.FailWithMessage("参数异常", c)
		return
	}
	cfg, own, err := service.LoadNodeConfig(uint(siteID), uint(mapID))
	if err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	response.OkWithData(gin.H{"own": own, "config": cfg}, c)
}

func (a *Api) NodeConfigSave(c *gin.Context) {
	var body struct {
		SiteID uint `json:"siteId"`
		MapID  uint `json:"mapId"`
		model.NodeSetting
	}
	if err := c.ShouldBindJSON(&body); err != nil || body.SiteID == 0 {
		response.FailWithMessage("参数异常", c)
		return
	}
	if err := service.SaveNodeConfig(body.SiteID, body.MapID, body.NodeSetting); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	cfg, _, err := service.LoadNodeConfig(body.SiteID, body.MapID)
	if err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	response.OkWithData(cfg, c)
}

func (a *Api) NodeConfigDelete(c *gin.Context) {
	var body struct {
		SiteID uint `json:"siteId"`
		MapID  uint `json:"mapId"`
	}
	if err := c.ShouldBindJSON(&body); err != nil || body.SiteID == 0 {
		response.FailWithMessage("参数异常", c)
		return
	}
	if err := service.DeleteNodeConfig(body.SiteID, body.MapID); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	cfg, _, err := service.LoadNodeConfig(body.SiteID, body.MapID)
	if err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	response.OkWithData(cfg, c)
}
