package configuration

import (
	"emperror.dev/errors"
	"github.com/mehdihadeli/go-mediatr"
	"github.com/natserract/mini-evv-logger/config"
	updateTaskV1Commands "github.com/natserract/mini-evv-logger/internal/tasks/features/update_task/v1/commands"
	updateTaskV1DTOs "github.com/natserract/mini-evv-logger/internal/tasks/features/update_task/v1/dtos"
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
	err := mediatr.RegisterRequestHandler[*updateTaskV1Commands.UpdateTask, *updateTaskV1DTOs.UpdateTaskResponseDTO](
		updateTaskV1Commands.NewUpdateTaskHandler(cfg, log, db, dal),
	)
	if err != nil {
		return errors.WrapIf(err, "error while registering handlers in the mediator")
	}

	return nil
}
