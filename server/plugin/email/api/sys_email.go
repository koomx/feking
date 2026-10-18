package api

import (
	"github.com/gin-gonic/gin"
	"github.com/koomx/feking/server/global"
	"github.com/koomx/feking/server/model/common/response"
	"github.com/koomx/feking/server/model/system"
	email_response "github.com/koomx/feking/server/plugin/email/model/response"
	"github.com/koomx/feking/server/plugin/email/service"
	"github.com/koomx/feking/server/utils"
	"go.uber.org/zap"
)

type EmailApi struct{}

// EmailTest
// @Tags      System
// @Summary   发送测试邮件
// @Security  ApiKeyAuth
// @Produce   application/json
// @Success   200  {string}  string  "{"success":true,"data":{},"msg":"发送成功"}"
// @Router    /email/emailTest [post]
func (s *EmailApi) EmailTest(c *gin.Context) {
	err := service.ServiceGroupApp.EmailTest()
	if err != nil {
		global.GVA_LOG.Error("发送失败!", zap.Error(err))
		response.FailWithMessage("发送失败", c)
		return
	}
	response.OkWithMessage("发送成功", c)
}

// SendEmail
// @Tags      System
// @Summary   发送邮件
// @Security  ApiKeyAuth
// @Produce   application/json
// @Param     data  body      email_response.Email  true  "发送邮件必须的参数"
// @Success   200   {string}  string                "{"success":true,"data":{},"msg":"发送成功"}"
// @Router    /email/sendEmail [post]
func (s *EmailApi) SendEmail(c *gin.Context) {
	var email email_response.Email
	err := c.ShouldBindJSON(&email)
	if err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	err = service.ServiceGroupApp.SendEmail(email.To, email.Subject, email.Body)
	if err != nil {
		global.GVA_LOG.Error("发送失败!", zap.Error(err))
		response.FailWithMessage("发送失败", c)
		return
	}
	response.OkWithMessage("发送成功", c)
}

func (s *EmailApi) CreateSender(c *gin.Context) {
	var row system.EmailSender
	if err := c.ShouldBindJSON(&row); err != nil {
		response.FailWithMessage("参数异常", c)
		return
	}
	if err := service.ServiceGroupApp.CreateSender(utils.GetUserID(c), row); err != nil {
		global.GVA_LOG.Error("新增发件邮箱失败", zap.Error(err))
		response.FailWithMessage("新增失败", c)
		return
	}
	response.OkWithMessage("新增成功", c)
}

func (s *EmailApi) UpdateSender(c *gin.Context) {
	var row system.EmailSender
	if err := c.ShouldBindJSON(&row); err != nil || row.ID == 0 {
		response.FailWithMessage("参数异常", c)
		return
	}
	if err := service.ServiceGroupApp.UpdateSender(utils.GetUserID(c), row); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	response.OkWithMessage("修改成功", c)
}

func (s *EmailApi) ListSender(c *gin.Context) {
	list, err := service.ServiceGroupApp.ListSender(utils.GetUserID(c))
	if err != nil {
		response.FailWithMessage("查询失败", c)
		return
	}
	response.OkWithData(list, c)
}

func (s *EmailApi) DeleteSender(c *gin.Context) {
	var row system.EmailSender
	if err := c.ShouldBindJSON(&row); err != nil || row.ID == 0 {
		response.FailWithMessage("参数异常", c)
		return
	}
	if err := service.ServiceGroupApp.DeleteSender(utils.GetUserID(c), row.ID); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	response.OkWithMessage("删除成功", c)
}

func (s *EmailApi) CreateReceiver(c *gin.Context) {
	var row system.EmailReceiver
	if err := c.ShouldBindJSON(&row); err != nil {
		response.FailWithMessage("参数异常", c)
		return
	}
	if err := service.ServiceGroupApp.CreateReceiver(utils.GetUserID(c), row); err != nil {
		response.FailWithMessage("新增失败", c)
		return
	}
	response.OkWithMessage("新增成功", c)
}

func (s *EmailApi) UpdateReceiver(c *gin.Context) {
	var row system.EmailReceiver
	if err := c.ShouldBindJSON(&row); err != nil || row.ID == 0 {
		response.FailWithMessage("参数异常", c)
		return
	}
	if err := service.ServiceGroupApp.UpdateReceiver(utils.GetUserID(c), row); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	response.OkWithMessage("修改成功", c)
}

func (s *EmailApi) ListReceiver(c *gin.Context) {
	list, err := service.ServiceGroupApp.ListReceiver(utils.GetUserID(c))
	if err != nil {
		response.FailWithMessage("查询失败", c)
		return
	}
	response.OkWithData(list, c)
}

func (s *EmailApi) DeleteReceiver(c *gin.Context) {
	var row system.EmailReceiver
	if err := c.ShouldBindJSON(&row); err != nil || row.ID == 0 {
		response.FailWithMessage("参数异常", c)
		return
	}
	if err := service.ServiceGroupApp.DeleteReceiver(utils.GetUserID(c), row.ID); err != nil {
		response.FailWithMessage(err.Error(), c)
		return
	}
	response.OkWithMessage("删除成功", c)
}

func (s *EmailApi) SendByAuth(c *gin.Context) {
	var req struct {
		SenderID    uint   `json:"senderId"`
		ReceiverIDs []uint `json:"receiverIds"`
		Subject     string `json:"subject"`
		Body        string `json:"body"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.FailWithMessage("参数异常", c)
		return
	}
	if err := service.ServiceGroupApp.SendWithSender(utils.GetUserID(c), req.SenderID, req.ReceiverIDs, req.Subject, req.Body); err != nil {
		global.GVA_LOG.Error("发送失败", zap.Error(err))
		response.FailWithMessage(err.Error(), c)
		return
	}
	response.OkWithMessage("发送成功", c)
}
