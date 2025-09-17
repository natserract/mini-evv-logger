package commands

import (
	"context"

	"github.com/natserract/mini-evv-logger/config"
	"github.com/natserract/mini-evv-logger/internal/tasks/features/update_task/v1/dtos"
	"github.com/natserract/mini-evv-logger/pkg/database/postgres"
	"github.com/natserract/mini-evv-logger/pkg/logger"
	"github.com/natserract/mini-evv-logger/schema/postgres/gen"
)

type UpdateTaskHandler struct {
	cfg *config.Config
	log logger.Logger
	db  *postgres.Postgres
	dal gen.Querier
}

func NewUpdateTaskHandler(
	cfg *config.Config,
	log logger.Logger,
	db *postgres.Postgres,
	dal gen.Querier,
) *UpdateTaskHandler {
	return &UpdateTaskHandler{
		cfg: cfg,
		log: log,
		db:  db,
		dal: dal,
	}
}

func (h *UpdateTaskHandler) Handle(ctx context.Context, command *UpdateTask) (*dtos.UpdateTaskResponseDTO, error) {
	return nil, nil
}
