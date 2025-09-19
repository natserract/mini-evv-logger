package queries

import (
	"context"

	"github.com/cloudwego/hertz/pkg/protocol/consts"
	"github.com/natserract/mini-evv-logger/config"
	"github.com/natserract/mini-evv-logger/internal/schedules/features/get_stats/v1/dtos"
	"github.com/natserract/mini-evv-logger/pkg/apperrs"
	"github.com/natserract/mini-evv-logger/pkg/database/postgres"
	"github.com/natserract/mini-evv-logger/pkg/errs"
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
	return &GetScheduleStatsHandler{
		cfg: cfg,
		log: log,
		db:  db,
		dal: dal,
	}
}

func (h *GetScheduleStatsHandler) Handle(ctx context.Context, query *GetScheduleStats) (*dtos.GetScheduleStatsResponseDTO, error) {
	user, err := h.dal.GetCurrentUser(ctx, h.db.Db)
	if err != nil {
		if postgres.IsNoRows(err) {
			return nil, apperrs.NewAppError("User not found", errs.ErrServerError, consts.StatusInternalServerError)
		}

		return nil, err
	}

	totalMissedSchedules, err := h.dal.CountMissedSchedules(ctx, h.db.Db, gen.CountMissedSchedulesParams{
		UserID: user.ID,
		Type:   gen.ScheduleTypeEnumOneTime, // Currently, we only use one-time schedule
	})
	if err != nil {
		return nil, err
	}

	totalUpcomingTodaySchedules, err := h.dal.CountUpcomingTodaySchedules(ctx, h.db.Db, gen.CountUpcomingTodaySchedulesParams{
		UserID: user.ID,
		Type:   gen.ScheduleTypeEnumOneTime,
	})
	if err != nil {
		return nil, err
	}

	totalTodaysCompletedSchedules, err := h.dal.CountTodayCompletedSchedules(ctx, h.db.Db, gen.CountTodayCompletedSchedulesParams{
		UserID: user.ID,
		Type:   gen.ScheduleTypeEnumOneTime,
	})
	if err != nil {
		return nil, err
	}

	return &dtos.GetScheduleStatsResponseDTO{
		TotalMissedSchedules:          totalMissedSchedules,
		TotalUpcomingTodaySchedules:   totalUpcomingTodaySchedules,
		TotalTodaysCompletedSchedules: totalTodaysCompletedSchedules,
	}, nil
}
