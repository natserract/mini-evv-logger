package queries

import (
	"context"
	"time"

	"github.com/cloudwego/hertz/pkg/protocol/consts"
	"github.com/natserract/mini-evv-logger/config"
	"github.com/natserract/mini-evv-logger/internal/schedules/features/get_schedule/v1/dtos"
	taskModel "github.com/natserract/mini-evv-logger/internal/tasks/models"
	userModel "github.com/natserract/mini-evv-logger/internal/users/models"
	"github.com/natserract/mini-evv-logger/pkg/apperrs"
	"github.com/natserract/mini-evv-logger/pkg/database/postgres"
	"github.com/natserract/mini-evv-logger/pkg/errs"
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
	user, err := h.dal.GetCurrentUser(ctx, h.db.Db)
	if err != nil {
		if postgres.IsNoRows(err) {
			return nil, apperrs.NewAppError("User not found", errs.ErrServerError, consts.StatusInternalServerError)
		}

		return nil, err
	}

	schedule, err := h.dal.GetSchedule(ctx, h.db.Db, gen.GetScheduleParams{
		UserID:       user.ID,
		ScheduleID:   query.ID,
		OccurrenceID: query.OccurrenceID,
		Type:         gen.ScheduleTypeEnumOneTime, // Currently, we only use one-time schedule
	})
	if err != nil {
		if postgres.IsNoRows(err) {
			return nil, apperrs.NewAppError("Schedule not found", errs.ErrDataNotFound, consts.StatusBadRequest)
		}

		return nil, err
	}

	startDate, ok := schedule.OccurrenceStart.(time.Time)
	if !ok {
		return nil, apperrs.NewAppError("Invalid schedule start date", errs.ErrServerError, consts.StatusInternalServerError)
	}
	endDate, ok := schedule.OccurrenceEnd.(time.Time)
	if !ok {
		return nil, apperrs.NewAppError("Invalid schedule end date", errs.ErrServerError, consts.StatusInternalServerError)
	}

	var tasksRead = make([]*taskModel.TaskReadModel, 0)
	tasks, err := h.dal.GetAllTasksByScheduleID(ctx, h.db.Db, schedule.ScheduleID)
	if err != nil {
		return nil, apperrs.NewAppError("Failed to fetch tasks", errs.ErrServerError, consts.StatusInternalServerError)
	}
	for _, task := range tasks {
		tasksRead = append(tasksRead, &taskModel.TaskReadModel{
			ID:          task.ID,
			Name:        task.Name,
			Status:      string(task.Status),
			Description: task.Description,
		})
	}

	return &dtos.GetScheduleResponseDTO{
		ID:           schedule.ScheduleID,
		Name:         schedule.Name,
		OccurrenceID: schedule.OccurrenceID,
		Status:       string(schedule.Status),
		StartDate:    startDate,
		EndDate:      endDate,
		StartTime:    schedule.OccurrenceStartTime,
		EndTime:      schedule.OccurrenceEndTime,
		Latitude:     schedule.Latitude.Float64,
		Longitude:    schedule.Longitude.Float64,
		Address:      schedule.Address.String,
		City:         schedule.City.String,
		Region:       schedule.Region.String,
		State:        schedule.State.String,
		Country:      schedule.Country.String,
		PostCode:     schedule.Postcode.String,
		TimeZone:     schedule.Timezone.String,
		GMapIFrame:   schedule.GmapIframe,
		Notes:        schedule.Notes.String,
		User: &userModel.UserReadModel{
			Name:           user.Name,
			Email:          user.Email,
			PhoneNumber:    user.PhoneNumber.String,
			WhatsappNumber: user.WhatsappNumber.String,
			AvatarUrl:      user.AvatarUrl.String,
		},
		Tasks: tasksRead,
	}, nil
}
