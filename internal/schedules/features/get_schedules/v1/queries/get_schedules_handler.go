package queries

import (
	"context"

	"github.com/natserract/mini-evv-logger/config"
	"github.com/natserract/mini-evv-logger/internal/schedules/features/get_schedules/v1/dtos"
	"github.com/natserract/mini-evv-logger/pkg/database/postgres"
	"github.com/natserract/mini-evv-logger/pkg/logger"
	"github.com/natserract/mini-evv-logger/schema/postgres/gen"
)

type GetSchedulesHandler struct {
	cfg *config.Config
	log logger.Logger
	db  *postgres.Postgres
	dal gen.Querier
}

func NewGetSchedulesHandler(
	cfg *config.Config,
	log logger.Logger,
	db *postgres.Postgres,
	dal gen.Querier,
) *GetSchedulesHandler {
	return &GetSchedulesHandler{}
}

func (h *GetSchedulesHandler) Handle(ctx context.Context, query *GetSchedules) (*dtos.GetSchedulesResponseDTO, error) {
	return &dtos.GetSchedulesResponseDTO{}, nil
}
