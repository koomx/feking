package initialize

import (
	"context"
	"fmt"

	"github.com/koomx/feking/server/global"
	"github.com/koomx/feking/server/plugin/flow/model"
	"github.com/pkg/errors"
	"go.uber.org/zap"
)

func Gorm(ctx context.Context) {
	err := global.GVA_DB.WithContext(ctx).AutoMigrate(
		new(model.Flow),
		new(model.Graph),
		new(model.Edge),
		new(model.Node),
		new(model.NodeData),
		new(model.EdgeData),
		new(model.Source),
		new(model.Target),
		new(model.TransitionExample),
		new(model.TransitionExampleStep),
	)
	if err != nil {
		err = errors.Wrap(err, "register flow tables failed")
		zap.L().Error(fmt.Sprintf("%+v", err))
	}
}
