package router

import (
	"github.com/koomx/feking/server/router/example"
	"github.com/koomx/feking/server/router/system"
)

var RouterGroupApp = new(RouterGroup)

type RouterGroup struct {
	System  system.RouterGroup
	Example example.RouterGroup
}
