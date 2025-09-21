package endpoints

import (
	"context"
	"fmt"

	"github.com/cloudwego/hertz/pkg/app"
	"github.com/cloudwego/hertz/pkg/protocol/consts"
	"github.com/mehdihadeli/go-mediatr"
	"github.com/natserract/mini-evv-logger/internal/schedules/contracts/params"
	"github.com/natserract/mini-evv-logger/internal/schedules/features/get_schedule/v1/queries"
	"github.com/natserract/mini-evv-logger/internal/schedules/features/visits/v1/commands"
	"github.com/natserract/mini-evv-logger/internal/schedules/features/visits/v1/dtos"
	"github.com/natserract/mini-evv-logger/pkg/apiresponse"
	"github.com/natserract/mini-evv-logger/pkg/apperrs"
	"github.com/natserract/mini-evv-logger/pkg/errs"
	"github.com/natserract/mini-evv-logger/pkg/http/hertz/contracts"
)

type startVisitEndpoint struct {
	params.SchedulesRouteParams
}

func NewStartVisitEndpoint(params params.SchedulesRouteParams) contracts.Endpoint {
	return &startVisitEndpoint{
		SchedulesRouteParams: params,
	}
}

func (ep *startVisitEndpoint) MapEndpoint() {
	ep.SchedulesGroup.POST("/:id/occurrences/:occurrence_id/start", ep.handler())
}

func (ep *startVisitEndpoint) getId(ctx context.Context, c *app.RequestContext) *queries.GetSchedule {
	scheduleIdParam := c.Param("id")
	if scheduleIdParam == "" {
		c.Next(ctx)
		return nil
	}

	occurrenceIdParam := c.Param("occurrence_id")
	if occurrenceIdParam == "" {
		c.AbortWithMsg("Missing occurrence ID", consts.StatusNotFound)
		return nil
	}

	return &queries.GetSchedule{
		ID:           scheduleIdParam,
		OccurrenceID: occurrenceIdParam,
	}
}

func (ep *startVisitEndpoint) handler() app.HandlerFunc {
	return func(ctx context.Context, c *app.RequestContext) {
		q := ep.getId(ctx, c)
		if q == nil {
			c.JSON(consts.StatusBadRequest, apiresponse.ErrResponse{
				Code:    errs.ErrInvalidRequest.Error(),
				Status:  consts.StatusBadRequest,
				Message: "Schedule ID and Occurrence ID are required",
			})
			return
		}

		request := &dtos.StartVisitRequestDTO{}
		if err := c.BindAndValidate(request); err != nil {
			ep.Logger.Errorf(fmt.Sprintf("[startVisitEndpoint_handler.Bind] err: %v", err))
			c.JSON(consts.StatusBadRequest, apiresponse.ErrResponse{
				Code:    errs.ErrInvalidRequest.Error(),
				Status:  consts.StatusBadRequest,
				Message: err.Error(),
			})
			return
		}

		command, err := commands.NewStartVisit(&commands.StartVisit{
			ScheduleID:   q.ID,
			OccurrenceID: q.OccurrenceID,
			CheckInTime:  request.CheckInTime,
			Latitude:     request.Latitude,
			Longitude:    request.Longitude,
			Address:      request.Address,
			City:         request.City,
			Region:       request.Region,
			State:        request.State,
			Country:      request.Country,
			PostCode:     request.PostCode,
			TimeZone:     request.TimeZone,
			GMapIFrame:   request.GMapIFrame,
		})
		if err != nil {
			ep.Logger.Errorf(fmt.Sprintf("[startVisitEndpoint_handler.StructCtx] err: %v", err))
			c.JSON(consts.StatusBadRequest, apiresponse.ErrResponse{
				Code:    errs.ErrInvalidRequest.Error(),
				Status:  consts.StatusBadRequest,
				Message: err.Error(),
			})
			return
		}

		result, err := mediatr.Send[*commands.StartVisit, *dtos.StartVisitResponseDTO](
			ctx,
			command,
		)
		if err != nil {
			apperrs.HTTPError(c, err, ep.Logger)
			return
		}

		c.JSON(consts.StatusOK, apiresponse.OKResponse[*dtos.StartVisitResponseDTO]{
			Code:    string(apiresponse.CodeStatusOK),
			Status:  consts.StatusOK,
			Message: "Successfully started visit",
			Data:    result,
		})
	}
}
