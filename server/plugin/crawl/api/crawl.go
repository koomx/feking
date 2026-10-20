package api

import (
	"github.com/gin-gonic/gin"
	"github.com/koomx/feking/server/model/common/response"
	"github.com/koomx/feking/server/plugin/crawl/model"
	"github.com/koomx/feking/server/plugin/crawl/service"
)

type Api struct{}

func (a *Api) Get(c *gin.Context) {
	task, err := service.CrawlServiceApp.Get()
	if err != nil {
		response.OkWithData(model.CrawlTask{Level: 1, IntervalMin: 60}, c)
		return
	}
	response.OkWithData(task, c)
}

func (a *Api) Save(c *gin.Context) {
	var task model.CrawlTask
	if err := c.ShouldBindJSON(&task); err != nil {
		response.FailWithMessage("参数异常", c)
		return
	}
	saved, err := service.CrawlServiceApp.Save(task)
	if err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	response.OkWithData(saved, c)
}

func (a *Api) Run(c *gin.Context) {
	if err := service.CrawlServiceApp.Run(); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	task, _ := service.CrawlServiceApp.Get()
	response.OkWithData(task, c)
}

func (a *Api) Pages(c *gin.Context) {
	var query struct {
		Page     int `form:"page"`
		PageSize int `form:"pageSize"`
	}
	_ = c.ShouldBindQuery(&query)
	list, total, err := service.CrawlServiceApp.Pages(query.Page, query.PageSize)
	if err != nil {
		response.OkWithData(gin.H{"list": []model.CrawlPage{}, "total": 0}, c)
		return
	}
	response.OkWithData(gin.H{"list": list, "total": total}, c)
}
