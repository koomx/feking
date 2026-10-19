package initialize

import (
	"fmt"
	"github.com/koomx/feking/server/global"
	"github.com/koomx/feking/server/plugin/formdesign/plugin"
	"github.com/pkg/errors"
	"go.uber.org/zap"
)

func Viper() {
	err := global.GVA_VP.UnmarshalKey("formdesign", &plugin.Config)
	if err != nil {
		err = errors.Wrap(err, "初始化配置文件失败!")
		zap.L().Error(fmt.Sprintf("%+v", err))
	}
}
