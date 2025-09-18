package endpoints

import (
	"context"
	"fmt"

	"github.com/cloudwego/hertz/pkg/app"
	"github.com/cloudwego/hertz/pkg/protocol/consts"
	"github.com/mehdihadeli/go-mediatr"
	"github.com/natserract/mini-evv-logger/internal/schedules/contracts/params"
	"github.com/natserract/mini-evv-logger/internal/schedules/features/get_stats/v1/dtos"
	"github.com/natserract/mini-evv-logger/internal/schedules/features/get_stats/v1/queries"
	"github.com/natserract/mini-evv-logger/pkg/apiresponse"
	"github.com/natserract/mini-evv-logger/pkg/apperrs"
	"github.com/natserract/mini-evv-logger/pkg/errs"
	"github.com/natserract/mini-evv-logger/pkg/http/hertz/contracts"
)

type getScheduleStatsEndpoint struct {
	params.SchedulesRouteParams
}

func NewGetScheduleStatsEndpoint(params params.SchedulesRouteParams) contracts.Endpoint {
	return &getScheduleStatsEndpoint{
		SchedulesRouteParams: params,
	}
}

func (ep *getScheduleStatsEndpoint) MapEndpoint() {
	ep.SchedulesGroup.GET("/stats", ep.handler())
}

func (ep *getScheduleStatsEndpoint) handler() app.HandlerFunc {
	return func(ctx context.Context, c *app.RequestContext) {
		query, err := queries.NewGetScheduleStats(&queries.GetScheduleStats{})
		if err != nil {
			ep.Logger.Errorf(fmt.Sprintf("[getScheduleStatsEndpoint_handler.StructCtx] err: %v", err))
			c.JSON(consts.StatusBadRequest, apiresponse.ErrResponse{
				Code:    errs.ErrInvalidRequest.Error(),
				Status:  consts.StatusBadRequest,
				Message: err.Error(),
			})
			return
		}

		result, err := mediatr.Send[*queries.GetScheduleStats, *dtos.GetScheduleStatsResponseDTO](
			ctx,
			query,
		)
		if err != nil {
			apperrs.HTTPError(c, err, ep.Logger)
			return
		}

		c.JSON(consts.StatusOK, apiresponse.OKResponse[*dtos.GetScheduleStatsResponseDTO]{
			Code:    string(apiresponse.CodeStatusOK),
			Status:  consts.StatusOK,
			Message: "Schedule stats successfully retrieved",
			Data:    result,
		})
	}
}
