package initialize

import (
	"context"

	"github.com/koomx/feking/server/global"
	"github.com/koomx/feking/server/plugin/discovery/model"
)

func Gorm(ctx context.Context) {
	if global.GVA_DB == nil {
		return
	}
	_ = global.GVA_DB.WithContext(ctx).AutoMigrate(new(model.App), new(model.Instance), new(model.Env), new(model.Region))
}
