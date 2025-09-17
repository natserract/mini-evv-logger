package postgres

import (
	"context"

	"github.com/natserract/mini-evv-logger/pkg/logger"
	"go.uber.org/fx"
)

// Module provided to fxlog
// https://uber-go.github.io/fx/modules.html
var Module = fx.Module("postgresfx",
	fx.Provide(NewFromConfig, provideConfig),
	fx.Invoke(registerHooks),
)

func registerHooks(lc fx.Lifecycle, pg *Postgres, logger logger.Logger) {
	lc.Append(fx.Hook{
		OnStop: func(ctx context.Context) error {
			pg.Close()
			logger.Info("Sqlx postgres connection closed gracefully")
			return nil
		},
	})
}
