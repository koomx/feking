package router

import (
	"github.com/koomx/feking/server/middleware"
	"github.com/gin-gonic/gin"
)

var Flow = new(flow)

type flow struct{}

// Init initializes flow routes.
func (r *flow) Init(public *gin.RouterGroup, private *gin.RouterGroup) {
	_ = public

	{
		group := private.Group("flow").Use(middleware.OperationRecord())
		group.POST("createFlow", apiFlow.CreateFlow)
		group.DELETE("deleteFlow", apiFlow.DeleteFlow)
		group.DELETE("deleteFlowByIds", apiFlow.DeleteFlowByIds)
		group.PUT("updateFlow", apiFlow.UpdateFlow)
		group.POST("startTransitionExample", apiFlow.StartTransitionExample)
		group.POST("transitionExampleNext", apiFlow.TransitionExampleNext)
		group.POST("transitionExampleRollback", apiFlow.TransitionExampleRollback)
	}
	{
		group := private.Group("flow")
		group.POST("saveGraph", apiFlow.SaveGraph)
		group.GET("findFlow", apiFlow.FindFlow)
		group.GET("getFlowList", apiFlow.GetFlowList)
		group.GET("findGraph", apiFlow.FindGraph)
		group.GET("getTransitionExampleStep", apiFlow.GetTransitionExampleStep)
		group.GET("getTransitionExampleList", apiFlow.GetTransitionExampleList)
	}
}
