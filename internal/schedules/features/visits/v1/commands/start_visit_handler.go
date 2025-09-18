package commands

import (
	"context"

	"github.com/natserract/mini-evv-logger/config"
	"github.com/natserract/mini-evv-logger/internal/schedules/features/visits/v1/dtos"
	"github.com/natserract/mini-evv-logger/pkg/database/postgres"
	"github.com/natserract/mini-evv-logger/pkg/logger"
	"github.com/natserract/mini-evv-logger/schema/postgres/gen"
)

type StartVisitHandler struct {
	cfg *config.Config
	log logger.Logger
	db  *postgres.Postgres
	dal gen.Querier
}

func NewStartVisitHandler(cfg *config.Config, log logger.Logger, db *postgres.Postgres, dal gen.Querier) *StartVisitHandler {
	return &StartVisitHandler{
		cfg: cfg,
		log: log,
		db:  db,
		dal: dal,
	}
}

func (h *StartVisitHandler) Handle(ctx context.Context, command *StartVisit) (*dtos.StartVisitResponseDTO, error) {
	return &dtos.StartVisitResponseDTO{}, nil
}
