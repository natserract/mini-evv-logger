package configuration

import (
	"emperror.dev/errors"
	"github.com/mehdihadeli/go-mediatr"
	"github.com/natserract/mini-evv-logger/config"
	getScheduleDTOsV1 "github.com/natserract/mini-evv-logger/internal/schedules/features/get_schedule/v1/dtos"
	getScheduleQueriesV1 "github.com/natserract/mini-evv-logger/internal/schedules/features/get_schedule/v1/queries"
	getSchedulesDTOsV1 "github.com/natserract/mini-evv-logger/internal/schedules/features/get_schedules/v1/dtos"
	getSchedulesQueriesV1 "github.com/natserract/mini-evv-logger/internal/schedules/features/get_schedules/v1/queries"
	getScheduleStatsDTOsV1 "github.com/natserract/mini-evv-logger/internal/schedules/features/get_stats/v1/dtos"
	getScheduleStatsQueriesV1 "github.com/natserract/mini-evv-logger/internal/schedules/features/get_stats/v1/queries"
	visitsCommandV1 "github.com/natserract/mini-evv-logger/internal/schedules/features/visits/v1/commands"
	visitsDTOsV1 "github.com/natserract/mini-evv-logger/internal/schedules/features/visits/v1/dtos"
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

	err = mediatr.RegisterRequestHandler[*visitsCommandV1.StartVisit, *visitsDTOsV1.StartVisitResponseDTO](
		visitsCommandV1.NewStartVisitHandler(cfg, log, db, dal),
	)
	if err != nil {
		return errors.WrapIf(err, "error while registering handlers in the mediator")
	}

	err = mediatr.RegisterRequestHandler[*visitsCommandV1.EndVisit, *visitsDTOsV1.EndVisitResponseDTO](
		visitsCommandV1.NewEndVisitHandler(cfg, log, db, dal),
	)
	if err != nil {
		return errors.WrapIf(err, "error while registering handlers in the mediator")
	}

	err = mediatr.RegisterRequestHandler[*visitsCommandV1.CancelVisit, *visitsDTOsV1.CancelVisitResponseDTO](
		visitsCommandV1.NewCancelVisitHandler(cfg, log, db, dal),
	)
	if err != nil {
		return errors.WrapIf(err, "error while registering handlers in the mediator")
	}

	err = mediatr.RegisterRequestHandler[*getScheduleStatsQueriesV1.GetScheduleStats, *getScheduleStatsDTOsV1.GetScheduleStatsResponseDTO](
		getScheduleStatsQueriesV1.NewGetScheduleStatsHandler(cfg, log, db, dal),
	)
	if err != nil {
		return errors.WrapIf(err, "error while registering handlers in the mediator")
	}

	err = mediatr.RegisterRequestHandler[*getScheduleQueriesV1.GetSchedule, *getScheduleDTOsV1.GetScheduleResponseDTO](
		getScheduleQueriesV1.NewGetScheduleHandler(cfg, log, db, dal),
	)
	if err != nil {
		return errors.WrapIf(err, "error while registering handlers in the mediator")
	}

	return nil
}
