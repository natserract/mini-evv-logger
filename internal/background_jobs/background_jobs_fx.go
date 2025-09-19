package backgroundjobs

import (
	"context"

	workers "github.com/natserract/mini-evv-logger/internal/background_jobs/configuration"
	"github.com/natserract/mini-evv-logger/pkg/database/postgres"
	"github.com/natserract/mini-evv-logger/pkg/logger"
	"github.com/natserract/mini-evv-logger/schema/postgres/gen"
	"go.uber.org/fx"
)

var (
	Module                = fx.Module("backgroundjobs_fx", backgroundJobsInvokes)
	backgroundJobsInvokes = fx.Options(fx.Invoke(registerHooks))
)

func registerHooks(
	lc fx.Lifecycle,
	logger logger.Logger,
	db *postgres.Postgres,
	dal gen.Querier,
) {
	lc.Append(fx.Hook{
		OnStart: func(ctx context.Context) error {
			// Start background workers.
			workers.Start(logger, db, dal)

			return nil
		},
		OnStop: func(ctx context.Context) error {
			// Stop all background activity.
			workers.Shutdown(logger)

			return nil
		},
	})
}
