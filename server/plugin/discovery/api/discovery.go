package api

import (
	"github.com/gin-gonic/gin"
	"github.com/koomx/feking/server/model/common/response"
	"github.com/koomx/feking/server/plugin/discovery/service"
)

type Api struct{}

var ApiGroupApp = new(struct{ Api Api })

func (a *Api) Ready(c *gin.Context) {
	if err := service.Ready(); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	response.Ok(c)
}

func (a *Api) Apps(c *gin.Context) {
	list, err := service.ListApps()
	if err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	response.OkWithData(gin.H{"list": list}, c)
}

func (a *Api) RegisterApp(c *gin.Context) {
	var body struct {
		Name string `json:"name"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		response.FailWithMessage("参数异常", c)
		return
	}
	if err := service.RegisterApp(body.Name); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	response.OkWithMessage("已注册", c)
}

func (a *Api) SetApp(c *gin.Context) {
	var body struct {
		Name    string `json:"name"`
		Enabled bool   `json:"enabled"`
	}
	if err := c.ShouldBindJSON(&body); err != nil || body.Name == "" {
		response.FailWithMessage("参数异常", c)
		return
	}
	if err := service.SetAppEnabled(body.Name, body.Enabled); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	response.OkWithMessage("已保存", c)
}

func (a *Api) DeleteApp(c *gin.Context) {
	var body struct {
		Name string `json:"name"`
	}
	if err := c.ShouldBindJSON(&body); err != nil || body.Name == "" {
		response.FailWithMessage("参数异常", c)
		return
	}
	if err := service.DeleteApp(body.Name); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	response.OkWithMessage("已删除", c)
}

func (a *Api) Envs(c *gin.Context) {
	list, err := service.ListEnvs()
	if err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	response.OkWithData(gin.H{"list": list}, c)
}

func (a *Api) CreateEnv(c *gin.Context) {
	var body struct {
		Name string `json:"name"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		response.FailWithMessage("参数异常", c)
		return
	}
	if err := service.CreateEnv(body.Name); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	response.OkWithMessage("已添加", c)
}

func (a *Api) DeleteEnv(c *gin.Context) {
	var body struct {
		Name string `json:"name"`
	}
	if err := c.ShouldBindJSON(&body); err != nil || body.Name == "" {
		response.FailWithMessage("参数异常", c)
		return
	}
	if err := service.DeleteEnv(body.Name); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	response.OkWithMessage("已删除", c)
}

func (a *Api) Regions(c *gin.Context) {
	list, err := service.ListRegions()
	if err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	response.OkWithData(gin.H{"list": list}, c)
}

func (a *Api) CreateRegion(c *gin.Context) {
	var body struct {
		Name string `json:"name"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		response.FailWithMessage("参数异常", c)
		return
	}
	if err := service.CreateRegion(body.Name); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	response.OkWithMessage("已添加", c)
}

func (a *Api) DeleteRegion(c *gin.Context) {
	var body struct {
		Name string `json:"name"`
	}
	if err := c.ShouldBindJSON(&body); err != nil || body.Name == "" {
		response.FailWithMessage("参数异常", c)
		return
	}
	if err := service.DeleteRegion(body.Name); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	response.OkWithMessage("已删除", c)
}

func (a *Api) Query(c *gin.Context) {
	list, err := service.QueryApps(c.Query("name"), c.Query("env"), c.Query("region"), c.Query("online"))
	if err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	response.OkWithData(gin.H{"list": list}, c)
}

func (a *Api) Nodes(c *gin.Context) {
	list, err := service.Nodes(c.Query("app"), c.Query("env"), c.Query("region"), c.Query("online"))
	if err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	response.OkWithData(gin.H{"list": list}, c)
}

func (a *Api) RegisterInstance(c *gin.Context) {
	var in service.InstanceInput
	if err := c.ShouldBindJSON(&in); err != nil {
		response.FailWithMessage("参数异常", c)
		return
	}
	if err := service.RegisterInstance(in); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	response.OkWithMessage("已注册", c)
}

func (a *Api) RenewInstance(c *gin.Context) {
	var body struct {
		AppName  string `json:"appName"`
		Hostname string `json:"hostname"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		response.FailWithMessage("参数异常", c)
		return
	}
	if err := service.RenewInstance(body.AppName, body.Hostname); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	response.OkWithMessage("已续约", c)
}

func (a *Api) Simulators(c *gin.Context) {
	if err := service.Ready(); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	response.OkWithData(gin.H{"list": service.ListSimulators(c.Query("app"))}, c)
}

func (a *Api) StartSimulators(c *gin.Context) {
	var body struct {
		AppName string `json:"appName"`
		Env     string `json:"env"`
		Region  string `json:"region"`
		Count   int    `json:"count"`
	}
	if err := c.ShouldBindJSON(&body); err != nil || body.AppName == "" {
		response.FailWithMessage("参数异常", c)
		return
	}
	list, err := service.StartSimulators(body.AppName, body.Env, body.Region, body.Count)
	if err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	response.OkWithData(gin.H{"list": list}, c)
}

func (a *Api) StopSimulator(c *gin.Context) {
	var body struct {
		ID uint `json:"id"`
	}
	if err := c.ShouldBindJSON(&body); err != nil || body.ID == 0 {
		response.FailWithMessage("参数异常", c)
		return
	}
	if err := service.StopSimulator(body.ID); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	response.OkWithMessage("已停止", c)
}

func (a *Api) CancelInstance(c *gin.Context) {
	var body struct {
		AppName  string `json:"appName"`
		Hostname string `json:"hostname"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		response.FailWithMessage("参数异常", c)
		return
	}
	if err := service.CancelInstance(body.AppName, body.Hostname); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	response.OkWithMessage("已下线", c)
}
