package commands

import (
	"context"
	"time"

	"github.com/cloudwego/hertz/pkg/protocol/consts"
	"github.com/jackc/pgx/v5"
	"github.com/natserract/mini-evv-logger/config"
	"github.com/natserract/mini-evv-logger/internal/schedules/features/visits/v1/dtos"
	"github.com/natserract/mini-evv-logger/pkg/apperrs"
	"github.com/natserract/mini-evv-logger/pkg/database/postgres"
	"github.com/natserract/mini-evv-logger/pkg/errs"
	"github.com/natserract/mini-evv-logger/pkg/logger"
	"github.com/natserract/mini-evv-logger/schema/postgres/gen"
)

type CancelVisitHandler struct {
	cfg *config.Config
	log logger.Logger
	db  *postgres.Postgres
	dal gen.Querier
}

func NewCancelVisitHandler(cfg *config.Config, log logger.Logger, db *postgres.Postgres, dal gen.Querier) *CancelVisitHandler {
	return &CancelVisitHandler{
		cfg: cfg,
		log: log,
		db:  db,
		dal: dal,
	}
}

func (h *CancelVisitHandler) Handle(ctx context.Context, command *CancelVisit) (*dtos.CancelVisitResponseDTO, error) {
	// Get user
	user, err := h.dal.GetCurrentUser(ctx, h.db.Db)
	if err != nil {
		if postgres.IsNoRows(err) {
			return nil, apperrs.NewAppError("User not found", errs.ErrServerError, consts.StatusInternalServerError)
		}

		return nil, err
	}

	// Get schedule
	schedule, err := h.dal.GetSchedule(ctx, h.db.Db, gen.GetScheduleParams{
		UserID:       user.ID,
		Type:         gen.ScheduleTypeEnumOneTime,
		ScheduleID:   command.ScheduleID,
		OccurrenceID: command.OccurrenceID,
	})
	if err != nil {
		if postgres.IsNoRows(err) {
			return nil, apperrs.NewAppError("Schedule not found", errs.ErrDataNotFound, consts.StatusBadRequest)
		}

		return nil, err
	}

	// Get schedule occurrence
	scheduleOccurrence, err := h.dal.GetScheduleOccurrence(ctx, h.db.Db, gen.GetScheduleOccurrenceParams{
		ID:         command.OccurrenceID,
		ScheduleID: schedule.ScheduleID,
	})
	if err != nil {
		if postgres.IsNoRows(err) {
			return nil, apperrs.NewAppError("Schedule occurrence not found", errs.ErrDataNotFound, consts.StatusBadRequest)
		}

		return nil, err
	}

	// Validate cancel status
	if scheduleOccurrence.Status != gen.OccurrenceStatusEnumInProgress {
		return nil, apperrs.NewAppError(
			"The schedule is not actively yet",
			errs.ErrInvalidRequest,
			consts.StatusBadRequest,
		)
	}

	if scheduleOccurrence.Status == gen.OccurrenceStatusEnumCancelled {
		return nil, apperrs.NewAppError(
			"The schedule is already cancelled.",
			errs.ErrInvalidRequest,
			consts.StatusBadRequest,
		)
	}

	if err := h.db.WithTx(ctx, nil, func(tx pgx.Tx) error {
		err := h.dal.LogCheckInOut(ctx, tx, gen.LogCheckInOutParams{
			OccurrenceID: scheduleOccurrence.ID,
			CheckType:    gen.CheckTypeEnumCancel,
			CheckTime:    postgres.TimestamptzFromTime(time.Now()),
			Latitude:     0,
			Longitude:    0,
			Address:      "",
		})
		if err != nil {
			return err
		}

		return nil
	}); err != nil {
		return nil, err
	}

	return &dtos.CancelVisitResponseDTO{}, nil
}
