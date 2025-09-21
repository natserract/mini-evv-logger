package endpoints

import (
	"context"
	"fmt"

	"github.com/cloudwego/hertz/pkg/app"
	"github.com/cloudwego/hertz/pkg/protocol/consts"
	"github.com/mehdihadeli/go-mediatr"
	"github.com/natserract/mini-evv-logger/internal/schedules/contracts/params"
	"github.com/natserract/mini-evv-logger/internal/schedules/features/get_schedule/v1/dtos"
	"github.com/natserract/mini-evv-logger/internal/schedules/features/get_schedule/v1/queries"
	"github.com/natserract/mini-evv-logger/pkg/apiresponse"
	"github.com/natserract/mini-evv-logger/pkg/apperrs"
	"github.com/natserract/mini-evv-logger/pkg/errs"
	"github.com/natserract/mini-evv-logger/pkg/http/hertz/contracts"
)

type getScheduleEndpoint struct {
	params.SchedulesRouteParams
}

func NewGetScheduleEndpoint(params params.SchedulesRouteParams) contracts.Endpoint {
	return &getScheduleEndpoint{
		SchedulesRouteParams: params,
	}
}

func (ep *getScheduleEndpoint) MapEndpoint() {
	ep.SchedulesGroup.GET("/:id/occurrences/:occurrence_id", ep.handler())
}

func (ep *getScheduleEndpoint) getId(ctx context.Context, c *app.RequestContext) *queries.GetSchedule {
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

func (ep *getScheduleEndpoint) handler() app.HandlerFunc {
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

		query, err := queries.NewGetSchedule(&queries.GetSchedule{
			ID:           q.ID,
			OccurrenceID: q.OccurrenceID,
		})
		if err != nil {
			ep.Logger.Errorf(fmt.Sprintf("[getScheduleEndpoint_handler.StructCtx] err: %v", err))
			c.JSON(consts.StatusBadRequest, apiresponse.ErrResponse{
				Code:    errs.ErrInvalidRequest.Error(),
				Status:  consts.StatusBadRequest,
				Message: err.Error(),
			})
			return
		}

		result, err := mediatr.Send[*queries.GetSchedule, *dtos.GetScheduleResponseDTO](
			ctx,
			query,
		)
		if err != nil {
			apperrs.HTTPError(c, err, ep.Logger)
			return
		}

		c.JSON(consts.StatusOK, apiresponse.OKResponse[*dtos.GetScheduleResponseDTO]{
			Code:    string(apiresponse.CodeStatusOK),
			Status:  consts.StatusOK,
			Message: "Schedule successfully retrieved",
			Data:    result,
		})
	}
}
