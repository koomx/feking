package api

import (
	"github.com/gin-gonic/gin"
	"github.com/koomx/feking/server/global"
	"github.com/koomx/feking/server/model/common/response"
	"github.com/koomx/feking/server/model/system"
	feishu_response "github.com/koomx/feking/server/plugin/feishu/model/response"
	"github.com/koomx/feking/server/plugin/feishu/service"
	"github.com/koomx/feking/server/utils"
	"go.uber.org/zap"
)

type Api struct {
}

// @Tags Feishu
// @Summary 发送文字消息接口
// @Security ApiKeyAuth
// @Produce  application/json
// @Param data body feishu_response.TextFeishu true "发送文字消息的参数"
// @Success 200 {string} string "{"success":true,"data":{},"msg":"发送成功"}"
// @Router /feishu/sendTextMessage [post]
func (s *Api) SendTextMessage(c *gin.Context) {
	var textFeishu feishu_response.TextFeishu
	if err := c.ShouldBindJSON(&textFeishu); err != nil {
		response.FailWithMessage("参数异常", c)
		return
	}
	ids := textFeishu.IDs
	if len(ids) == 0 && textFeishu.ID != 0 {
		ids = []uint{textFeishu.ID}
	}
	if err := service.ServiceGroupApp.SendTextMessage(utils.GetUserID(c), ids, textFeishu.Content); err != nil {
		global.GVA_LOG.Error("发送失败!", zap.Any("err", err))
		response.FailWithMessage("发送失败", c)
	} else {
		response.OkWithData("发送成功", c)
	}
}

// @Tags Feishu
// @Summary 发送富文本消息接口
// @Security ApiKeyAuth
// @Produce  application/json
// @Param data body feishu_response.PostFeishu true "发送富文本消息的参数"
// @Success 200 {string} string "{"success":true,"data":{},"msg":"发送成功"}"
// @Router /feishu/sendPostMessage [post]
func (s *Api) SendPostMessage(c *gin.Context) {
	var postFeishu feishu_response.PostFeishu
	_ = c.ShouldBindJSON(&postFeishu)
	if err := service.ServiceGroupApp.SendPostMessage(postFeishu.Content); err != nil {
		global.GVA_LOG.Error("发送失败!", zap.Any("err", err))
		response.FailWithMessage("发送失败", c)
	} else {
		response.OkWithData("发送成功", c)
	}
}

func (s *Api) CreateAuth(c *gin.Context) {
	var row system.FeishuAuth
	if err := c.ShouldBindJSON(&row); err != nil {
		response.FailWithMessage("参数异常", c)
		return
	}
	if err := service.ServiceGroupApp.CreateAuth(utils.GetUserID(c), row); err != nil {
		global.GVA_LOG.Error("新增飞书配置失败", zap.Error(err))
		response.FailWithMessage("新增失败", c)
		return
	}
	response.OkWithMessage("新增成功", c)
}

func (s *Api) UpdateAuth(c *gin.Context) {
	var row system.FeishuAuth
	if err := c.ShouldBindJSON(&row); err != nil || row.ID == 0 {
		response.FailWithMessage("参数异常", c)
		return
	}
	if err := service.ServiceGroupApp.UpdateAuth(utils.GetUserID(c), row); err != nil {
		global.GVA_LOG.Error("修改飞书配置失败", zap.Error(err))
		response.FailWithMessage(err.Error(), c)
		return
	}
	response.OkWithMessage("修改成功", c)
}

func (s *Api) ListAuth(c *gin.Context) {
	list, err := service.ServiceGroupApp.ListAuth(utils.GetUserID(c))
	if err != nil {
		global.GVA_LOG.Error("查询飞书配置失败", zap.Error(err))
		response.FailWithMessage("查询失败", c)
		return
	}
	response.OkWithData(list, c)
}

func (s *Api) DeleteAuth(c *gin.Context) {
	var row system.FeishuAuth
	if err := c.ShouldBindJSON(&row); err != nil || row.ID == 0 {
		response.FailWithMessage("参数异常", c)
		return
	}
	if err := service.ServiceGroupApp.DeleteAuth(utils.GetUserID(c), row.ID); err != nil {
		global.GVA_LOG.Error("删除飞书配置失败", zap.Error(err))
		response.FailWithMessage(err.Error(), c)
		return
	}
	response.OkWithMessage("删除成功", c)
}
