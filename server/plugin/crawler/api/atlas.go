package api

import (
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/koomx/feking/server/model/common/response"
	"github.com/koomx/feking/server/plugin/crawler/model"
	"github.com/koomx/feking/server/plugin/crawler/service"
)

func (a *Api) AtlasList(c *gin.Context) {
	keepID, _ := strconv.ParseUint(c.Query("keepId"), 10, 64)
	categoryID, _ := strconv.ParseUint(c.Query("categoryId"), 10, 64)
	filter := service.AtlasFilter{
		KeepID:     uint(keepID),
		Name:       c.Query("name"),
		NameMode:   c.Query("nameMode"),
		CategoryID: uint(categoryID),
		RankOp:     c.Query("rankOp"),
	}
	if c.Query("rank") != "" {
		rank, err := strconv.Atoi(c.Query("rank"))
		if err == nil {
			filter.RankSet = true
			filter.Rank = rank
		}
	}
	list, err := service.ListAtlas(filter)
	if err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	response.OkWithData(gin.H{"list": list}, c)
}

func (a *Api) AtlasSave(c *gin.Context) {
	var row model.CrawlSite
	if err := c.ShouldBindJSON(&row); err != nil {
		response.FailWithMessage("参数异常", c)
		return
	}
	if err := service.SaveAtlas(&row); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	response.OkWithData(gin.H{"ID": row.ID}, c)
}

func (a *Api) AtlasDelete(c *gin.Context) {
	var row model.CrawlSite
	if err := c.ShouldBindJSON(&row); err != nil || row.ID == 0 {
		response.FailWithMessage("参数异常", c)
		return
	}
	if err := service.DeleteAtlas(row.ID); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	response.OkWithMessage("已删除", c)
}

func (a *Api) MapList(c *gin.Context) {
	siteID, _ := strconv.ParseUint(c.Query("siteId"), 10, 64)
	list, err := service.ListMap(uint(siteID))
	if err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	response.OkWithData(gin.H{"list": list}, c)
}

func (a *Api) MapSave(c *gin.Context) {
	var row model.CrawlMap
	if err := c.ShouldBindJSON(&row); err != nil {
		response.FailWithMessage("参数异常", c)
		return
	}
	if err := service.SaveMap(row); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	response.OkWithMessage("已保存", c)
}

func (a *Api) MapDelete(c *gin.Context) {
	var row model.CrawlMap
	if err := c.ShouldBindJSON(&row); err != nil || row.ID == 0 {
		response.FailWithMessage("参数异常", c)
		return
	}
	if err := service.DeleteMap(row.ID); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	response.OkWithMessage("已删除", c)
}
