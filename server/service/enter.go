package service

import (
	"github.com/koomx/feking/server/service/example"
	"github.com/koomx/feking/server/service/system"
)

var ServiceGroupApp = new(ServiceGroup)

type ServiceGroup struct {
	SystemServiceGroup  system.ServiceGroup
	ExampleServiceGroup example.ServiceGroup
}
