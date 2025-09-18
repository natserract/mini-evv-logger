package queries

import (
	"context"

	"github.com/natserract/mini-evv-logger/config"
	"github.com/natserract/mini-evv-logger/internal/schedules/features/get_schedule/v1/dtos"
	"github.com/natserract/mini-evv-logger/pkg/database/postgres"
	"github.com/natserract/mini-evv-logger/pkg/logger"
	"github.com/natserract/mini-evv-logger/schema/postgres/gen"
)

type GetScheduleHandler struct {
	cfg *config.Config
	log logger.Logger
	db  *postgres.Postgres
	dal gen.Querier
}

func NewGetScheduleHandler(cfg *config.Config, log logger.Logger, db *postgres.Postgres, dal gen.Querier) *GetScheduleHandler {
	return &GetScheduleHandler{
		cfg: cfg,
		log: log,
		db:  db,
		dal: dal,
	}
}

func (h *GetScheduleHandler) Handle(ctx context.Context, query *GetSchedule) (*dtos.GetScheduleResponseDTO, error) {
	return &dtos.GetScheduleResponseDTO{}, nil
}
