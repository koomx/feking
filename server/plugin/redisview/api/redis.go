package api

import (
	"github.com/gin-gonic/gin"
	"github.com/koomx/feking/server/model/common/response"
	"github.com/koomx/feking/server/plugin/redisview/service"
)

type Api struct{}

func (a *Api) Info(c *gin.Context) {
	response.OkWithData(service.Info(), c)
}

func (a *Api) Command(c *gin.Context) {
	var body struct {
		Command string `json:"command"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		response.FailWithMessage("参数异常", c)
		return
	}
	text, err := service.Exec(body.Command)
	if err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	response.OkWithData(gin.H{"result": text}, c)
}

func (a *Api) Keys(c *gin.Context) {
	var query struct {
		Match  string `form:"match"`
		Cursor uint64 `form:"cursor"`
		Count  int64  `form:"count"`
	}
	_ = c.ShouldBindQuery(&query)
	data, err := service.Scan(query.Match, query.Cursor, query.Count)
	if err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	response.OkWithData(data, c)
}

func (a *Api) Value(c *gin.Context) {
	key := c.Query("key")
	if key == "" {
		response.FailWithMessage("缺少 key", c)
		return
	}
	data, err := service.Read(key)
	if err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	response.OkWithData(data, c)
}
