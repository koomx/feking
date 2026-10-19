package api

import (
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/koomx/feking/server/global"
	"github.com/koomx/feking/server/model/common/response"
	"github.com/koomx/feking/server/plugin/tendernews/model"
	"github.com/koomx/feking/server/plugin/tendernews/service"
	"github.com/koomx/feking/server/utils"
	"go.uber.org/zap"
)

type NewsApi struct{}

var newsService = new(service.NewsService)

type newsBody struct {
	NewsCode    string `json:"newsCode"`
	SiteCode    string `json:"siteCode"`
	Title       string `json:"title"`
	Url         string `json:"url"`
	Content     string `json:"content"`
	PublishDate string `json:"publishDate"`
	ExpireDate  string `json:"expireDate"`
	NeedPush    int    `json:"needPush"`
}

type handleBody struct {
	Code         string `json:"code"`
	HandleStatus int    `json:"handleStatus"`
}

func (a *NewsApi) List(c *gin.Context) {
	page := 1
	pageSize := 20
	bindPage(c, &page, &pageSize)
	list, total, err := newsService.List(utils.GetUserID(c), c.Query("siteCode"), c.Query("handleStatus"), c.Query("read"), c.Query("expired"), c.Query("needPush"), page, pageSize)
	if err != nil {
		global.GVA_LOG.Error("查询招标新闻失败", zap.Error(err))
		response.FailWithMessage("查询失败", c)
		return
	}
	response.OkWithDetailed(response.PageResult{List: list, Total: total, Page: page, PageSize: pageSize}, "查询成功", c)
}

func (a *NewsApi) Stats(c *gin.Context) {
	active, unread, list, err := newsService.Stats(utils.GetUserID(c), c.Query("regionCode"))
	if err != nil {
		global.GVA_LOG.Error("统计招标新闻失败", zap.Error(err))
		response.FailWithMessage(err.Error(), c)
		return
	}
	response.OkWithData(gin.H{"active": active, "unread": unread, "list": list}, c)
}

func (a *NewsApi) Get(c *gin.Context) {
	row, err := newsService.Get(utils.GetUserID(c), c.Query("code"))
	if err != nil {
		response.FailWithMessage("查询失败", c)
		return
	}
	response.OkWithData(row, c)
}

func (a *NewsApi) Create(c *gin.Context) {
	row, err := bindNews(c)
	if err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	if err = newsService.Create(row); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	response.OkWithMessage("添加成功", c)
}

func (a *NewsApi) Update(c *gin.Context) {
	row, err := bindNews(c)
	if err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	if err = newsService.Update(row); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	response.OkWithMessage("修改成功", c)
}

func (a *NewsApi) Handle(c *gin.Context) {
	var body handleBody
	if err := c.ShouldBindJSON(&body); err != nil {
		response.FailWithMessage("参数错误", c)
		return
	}
	if err := newsService.Handle(body.Code, body.HandleStatus); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	response.OkWithMessage("已处理", c)
}

func (a *NewsApi) Notify(c *gin.Context) {
	groups, selected, err := newsService.NotifyList(utils.GetUserID(c))
	if err != nil {
		response.FailWithMessage("查询失败", c)
		return
	}
	response.OkWithData(gin.H{"groups": groups, "ids": selected}, c)
}

func (a *NewsApi) SaveNotify(c *gin.Context) {
	var body struct {
		IDs []uint `json:"ids"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		response.FailWithMessage("参数错误", c)
		return
	}
	if err := newsService.SaveNotify(utils.GetUserID(c), body.IDs); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	response.OkWithMessage("保存成功", c)
}

func (a *NewsApi) Delete(c *gin.Context) {
	if err := newsService.Delete(c.Query("code")); err != nil {
		response.FailWithMessage("删除失败", c)
		return
	}
	response.OkWithMessage("删除成功", c)
}

func bindNews(c *gin.Context) (model.TenderNews, error) {
	var body newsBody
	if err := c.ShouldBindJSON(&body); err != nil {
		return model.TenderNews{}, err
	}
	publish, err := time.Parse("2006-01-02", body.PublishDate)
	if err != nil {
		return model.TenderNews{}, err
	}
	expire, err := time.Parse("2006-01-02", body.ExpireDate)
	if err != nil {
		return model.TenderNews{}, err
	}
	return model.TenderNews{
		NewsCode:    body.NewsCode,
		SiteCode:    body.SiteCode,
		Title:       body.Title,
		Url:         body.Url,
		Content:     body.Content,
		PublishDate: publish,
		ExpireDate:  expire,
		NeedPush:    body.NeedPush,
	}, nil
}

func bindPage(c *gin.Context, page, pageSize *int) {
	if v := c.Query("page"); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			*page = n
		}
	}
	if v := c.Query("pageSize"); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			*pageSize = n
		}
	}
}
