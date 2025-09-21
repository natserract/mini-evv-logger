package queries

import (
	"context"
	"time"

	"github.com/cloudwego/hertz/pkg/protocol/consts"
	"github.com/natserract/mini-evv-logger/config"
	"github.com/natserract/mini-evv-logger/internal/schedules/features/get_schedules/v1/dtos"
	"github.com/natserract/mini-evv-logger/internal/schedules/models"
	userModel "github.com/natserract/mini-evv-logger/internal/users/models"
	"github.com/natserract/mini-evv-logger/pkg/apperrs"
	"github.com/natserract/mini-evv-logger/pkg/database/postgres"
	"github.com/natserract/mini-evv-logger/pkg/errs"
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
	return &GetSchedulesHandler{
		cfg: cfg,
		log: log,
		db:  db,
		dal: dal,
	}
}

func (h *GetSchedulesHandler) Handle(ctx context.Context, query *GetSchedules) (*dtos.GetSchedulesResponseDTO, error) {
	var (
		results = make([]models.ScheduleReadModel, 0)
	)

	user, err := h.dal.GetCurrentUser(ctx, h.db.Db)
	if err != nil {
		if postgres.IsNoRows(err) {
			return nil, apperrs.NewAppError("User not found", errs.ErrServerError, consts.StatusInternalServerError)
		}

		return nil, err
	}

	getSchedulesInput := gen.GetAllSchedulesParams{
		UserID: user.ID,
		Type:   gen.ScheduleTypeEnumOneTime, // Currently, we only use one-time schedule
	}
	if query.Filter != nil {
		if query.Filter.Today != "" {
			getSchedulesInput.ByToday = postgres.ToBool(true)
		}
	}

	schedules, err := h.dal.GetAllSchedules(ctx, h.db.Db, getSchedulesInput)
	if err != nil && !postgres.IsNoRows(err) {
		return nil, err
	}

	for _, schedule := range schedules {
		startDate, ok := schedule.OccurrenceStart.(time.Time)
		if !ok {
			return nil, apperrs.NewAppError("Invalid schedule start date", errs.ErrServerError, consts.StatusInternalServerError)
		}
		endDate, ok := schedule.OccurrenceEnd.(time.Time)
		if !ok {
			return nil, apperrs.NewAppError("Invalid schedule end date", errs.ErrServerError, consts.StatusInternalServerError)
		}

		results = append(results, models.ScheduleReadModel{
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
			User: &userModel.UserReadModel{
				Name:           user.Name,
				Email:          user.Email,
				PhoneNumber:    user.PhoneNumber.String,
				WhatsappNumber: user.WhatsappNumber.String,
				AvatarUrl:      user.AvatarUrl.String,
			},
		})
	}

	return &results, nil
}
