package initialize

import (
	"fmt"

	"github.com/koomx/feking/server/global"
	"github.com/koomx/feking/server/plugin/flow/plugin"
	"github.com/pkg/errors"
	"go.uber.org/zap"
)

func Viper() {
	err := global.GVA_VP.UnmarshalKey("flow", &plugin.Config)
	if err != nil {
		err = errors.Wrap(err, "initialize flow config failed")
		zap.L().Error(fmt.Sprintf("%+v", err))
	}
}
