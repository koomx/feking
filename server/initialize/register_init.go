package initialize

import (
	_ "github.com/koomx/feking/server/source/example"
	_ "github.com/koomx/feking/server/source/system"
)

func init() {
	// do nothing,only import source package so that inits can be registered
}
