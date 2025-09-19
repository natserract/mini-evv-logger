package endpoints

import (
	"context"
	"fmt"

	"github.com/cloudwego/hertz/pkg/app"
	"github.com/cloudwego/hertz/pkg/protocol/consts"
	"github.com/mehdihadeli/go-mediatr"
	"github.com/natserract/mini-evv-logger/internal/schedules/contracts/params"
	"github.com/natserract/mini-evv-logger/internal/schedules/features/visits/v1/commands"
	"github.com/natserract/mini-evv-logger/internal/schedules/features/visits/v1/dtos"
	"github.com/natserract/mini-evv-logger/pkg/apiresponse"
	"github.com/natserract/mini-evv-logger/pkg/apperrs"
	"github.com/natserract/mini-evv-logger/pkg/errs"
	"github.com/natserract/mini-evv-logger/pkg/http/hertz/contracts"
)

type endVisitEndpoint struct {
	params.SchedulesRouteParams
}

func NewEndVisitEndpoint(params params.SchedulesRouteParams) contracts.Endpoint {
	return &endVisitEndpoint{
		SchedulesRouteParams: params,
	}
}

func (ep *endVisitEndpoint) MapEndpoint() {
	ep.SchedulesGroup.POST("/:id/end", ep.handler())
}

func (ep *endVisitEndpoint) handler() app.HandlerFunc {
	return func(ctx context.Context, c *app.RequestContext) {
		scheduleIDParam := c.Param("id")
		scheduleID := scheduleIDParam
		if scheduleID == "" {
			c.JSON(consts.StatusBadRequest, apiresponse.ErrResponse{
				Code:    errs.ErrInvalidRequest.Error(),
				Status:  consts.StatusBadRequest,
				Message: "Schedule ID is required",
			})
			return
		}

		request := &dtos.EndVisitRequestDTO{}
		if err := c.BindAndValidate(request); err != nil {
			ep.Logger.Errorf(fmt.Sprintf("[endVisitEndpoint_handler.Bind] err: %v", err))
			c.JSON(consts.StatusBadRequest, apiresponse.ErrResponse{
				Code:    errs.ErrInvalidRequest.Error(),
				Status:  consts.StatusBadRequest,
				Message: err.Error(),
			})
			return
		}

		command, err := commands.NewEndVisit(&commands.EndVisit{
			ScheduleID:   scheduleID,
			OccurrenceID: request.OccurrenceID,
			CheckOutTime: request.CheckOutTime,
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
			ep.Logger.Errorf(fmt.Sprintf("[endVisitEndpoint_handler.StructCtx] err: %v", err))
			c.JSON(consts.StatusBadRequest, apiresponse.ErrResponse{
				Code:    errs.ErrInvalidRequest.Error(),
				Status:  consts.StatusBadRequest,
				Message: err.Error(),
			})
			return
		}

		result, err := mediatr.Send[*commands.EndVisit, *dtos.EndVisitResponseDTO](
			ctx,
			command,
		)
		if err != nil {
			apperrs.HTTPError(c, err, ep.Logger)
			return
		}

		c.JSON(consts.StatusOK, apiresponse.OKResponse[*dtos.EndVisitResponseDTO]{
			Code:    string(apiresponse.CodeStatusOK),
			Status:  consts.StatusOK,
			Message: "Successfully ended visit",
			Data:    result,
		})
	}
}
