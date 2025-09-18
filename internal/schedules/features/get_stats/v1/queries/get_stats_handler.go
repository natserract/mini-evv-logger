package queries

import (
	"context"

	"github.com/natserract/mini-evv-logger/config"
	"github.com/natserract/mini-evv-logger/internal/schedules/features/get_stats/v1/dtos"
	"github.com/natserract/mini-evv-logger/pkg/database/postgres"
	"github.com/natserract/mini-evv-logger/pkg/logger"
	"github.com/natserract/mini-evv-logger/schema/postgres/gen"
)

type GetScheduleStatsHandler struct {
	cfg *config.Config
	log logger.Logger
	db  *postgres.Postgres
	dal gen.Querier
}

func NewGetScheduleStatsHandler(
	cfg *config.Config,
	log logger.Logger,
	db *postgres.Postgres,
	dal gen.Querier,
) *GetScheduleStatsHandler {
	return &GetScheduleStatsHandler{}
}

func (h *GetScheduleStatsHandler) Handle(ctx context.Context, query *GetScheduleStats) (*dtos.GetScheduleStatsResponseDTO, error) {
	return &dtos.GetScheduleStatsResponseDTO{}, nil
}
