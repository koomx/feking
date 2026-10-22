package api

import (
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/koomx/feking/server/model/common/response"
	"github.com/koomx/feking/server/plugin/crawler/service"
)

func (a *Api) StartSchedule(c *gin.Context) {
	var body struct {
		SiteID uint  `json:"siteId"`
		MapID  uint  `json:"mapId"`
		Score  int64 `json:"score"`
	}
	if err := c.ShouldBindJSON(&body); err != nil || body.SiteID == 0 {
		response.FailWithMessage("参数异常", c)
		return
	}
	taskID, err := service.StartSchedule(body.SiteID, body.MapID, body.Score)
	if err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	response.OkWithData(gin.H{"taskId": taskID}, c)
}

func (a *Api) RuntimeComponents(c *gin.Context) {
	data, err := service.Components()
	if err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	response.OkWithData(data, c)
}

func (a *Api) RuntimeNodes(c *gin.Context) {
	siteID, _ := strconv.ParseUint(c.Query("siteId"), 10, 64)
	list, err := service.RuntimeNodes(uint(siteID))
	if err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	response.OkWithData(gin.H{"list": list}, c)
}

func (a *Api) RuntimeNode(c *gin.Context) {
	siteID, _ := strconv.ParseUint(c.Query("siteId"), 10, 64)
	mapID, _ := strconv.ParseUint(c.Query("mapId"), 10, 64)
	if siteID == 0 {
		response.FailWithMessage("参数异常", c)
		return
	}
	data, err := service.RuntimeNode(uint(siteID), uint(mapID))
	if err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	response.OkWithData(data, c)
}
