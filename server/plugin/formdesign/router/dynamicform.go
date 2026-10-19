package router

import (
	"github.com/koomx/feking/server/middleware"
	"github.com/gin-gonic/gin"
)

var DynamicForm = new(df)

type df struct{}

func (r *df) Init(public *gin.RouterGroup, private *gin.RouterGroup) {
	{
		group := private.Group("df").Use(middleware.OperationRecord())
		group.POST("createDynamicForm", apiDynamicForm.CreateDynamicForm)
		group.DELETE("deleteDynamicForm", apiDynamicForm.DeleteDynamicForm)
		group.DELETE("deleteDynamicFormByIds", apiDynamicForm.DeleteDynamicFormByIds)
		group.PUT("updateDynamicForm", apiDynamicForm.UpdateDynamicForm)
	}
	{
		group := private.Group("df")
		group.GET("findDynamicForm", apiDynamicForm.FindDynamicForm)
		group.GET("getDynamicFormList", apiDynamicForm.GetDynamicFormList)
	}
}
