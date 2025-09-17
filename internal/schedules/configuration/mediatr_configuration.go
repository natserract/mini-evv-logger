package configuration

import (
	"emperror.dev/errors"
	"github.com/mehdihadeli/go-mediatr"
	"github.com/natserract/mini-evv-logger/config"
	getSchedulesDTOsV1 "github.com/natserract/mini-evv-logger/internal/schedules/features/get_schedules/v1/dtos"
	getSchedulesQueriesV1 "github.com/natserract/mini-evv-logger/internal/schedules/features/get_schedules/v1/queries"
	"github.com/natserract/mini-evv-logger/pkg/database/postgres"
	"github.com/natserract/mini-evv-logger/pkg/logger"
	"github.com/natserract/mini-evv-logger/schema/postgres/gen"
)

func ConfigureMediator(
	cfg *config.Config,
	log logger.Logger,
	db *postgres.Postgres,
	dal gen.Querier,
) error {
	err := mediatr.RegisterRequestHandler[*getSchedulesQueriesV1.GetSchedules, *getSchedulesDTOsV1.GetSchedulesResponseDTO](
		getSchedulesQueriesV1.NewGetSchedulesHandler(cfg, log, db, dal),
	)
	if err != nil {
		return errors.WrapIf(err, "error while registering handlers in the mediator")
	}

	return nil
}
