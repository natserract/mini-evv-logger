package commands

import (
	"context"

	"github.com/natserract/mini-evv-logger/config"
	"github.com/natserract/mini-evv-logger/internal/schedules/features/visits/v1/dtos"
	"github.com/natserract/mini-evv-logger/pkg/database/postgres"
	"github.com/natserract/mini-evv-logger/pkg/logger"
	"github.com/natserract/mini-evv-logger/schema/postgres/gen"
)

type EndVisitHandler struct {
	cfg *config.Config
	log logger.Logger
	db  *postgres.Postgres
	dal gen.Querier
}

func NewEndVisitHandler(cfg *config.Config, log logger.Logger, db *postgres.Postgres, dal gen.Querier) *EndVisitHandler {
	return &EndVisitHandler{
		cfg: cfg,
		log: log,
		db:  db,
		dal: dal,
	}
}

func (h *EndVisitHandler) Handle(ctx context.Context, command *EndVisit) (*dtos.EndVisitResponseDTO, error) {
	return &dtos.EndVisitResponseDTO{}, nil
}
