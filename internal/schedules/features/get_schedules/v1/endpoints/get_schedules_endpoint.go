package endpoints

import (
	"context"
	"fmt"

	"github.com/cloudwego/hertz/pkg/app"
	"github.com/cloudwego/hertz/pkg/protocol/consts"
	"github.com/mehdihadeli/go-mediatr"
	"github.com/natserract/mini-evv-logger/internal/schedules/contracts/params"
	"github.com/natserract/mini-evv-logger/internal/schedules/features/get_schedules/v1/dtos"
	"github.com/natserract/mini-evv-logger/internal/schedules/features/get_schedules/v1/queries"
	"github.com/natserract/mini-evv-logger/pkg/apiresponse"
	"github.com/natserract/mini-evv-logger/pkg/apperrs"
	"github.com/natserract/mini-evv-logger/pkg/errs"
	"github.com/natserract/mini-evv-logger/pkg/http/hertz/contracts"
)

type getSchedulesEndpoint struct {
	params.SchedulesRouteParams
}

func NewGetSchedulesEndpoint(params params.SchedulesRouteParams) contracts.Endpoint {
	return &getSchedulesEndpoint{
		SchedulesRouteParams: params,
	}
}

func (ep *getSchedulesEndpoint) MapEndpoint() {
	ep.SchedulesGroup.GET("", ep.handler())
}

func (ep *getSchedulesEndpoint) handler() app.HandlerFunc {
	return func(ctx context.Context, c *app.RequestContext) {
		var filter dtos.GetSchedulesQueryDTO
		if err := c.Bind(&filter); err != nil {
			c.JSON(consts.StatusBadRequest, apiresponse.ErrResponse{
				Code:    errs.ErrInvalidRequest.Error(),
				Status:  consts.StatusBadRequest,
				Message: err.Error(),
			})
			return
		}

		query, err := queries.NewGetSchedules(&queries.GetSchedules{
			Filter: &filter,
		})
		if err != nil {
			ep.Logger.Errorf(fmt.Sprintf("[getSchedulesEndpoint_handler.StructCtx] err: %v", err))
			c.JSON(consts.StatusBadRequest, apiresponse.ErrResponse{
				Code:    errs.ErrInvalidRequest.Error(),
				Status:  consts.StatusBadRequest,
				Message: err.Error(),
			})
			return
		}

		result, err := mediatr.Send[*queries.GetSchedules, *dtos.GetSchedulesResponseDTO](
			ctx,
			query,
		)
		if err != nil {
			apperrs.HTTPError(c, err, ep.Logger)
			return
		}

		c.JSON(consts.StatusOK, apiresponse.OKResponse[*dtos.GetSchedulesResponseDTO]{
			Code:    string(apiresponse.CodeStatusOK),
			Status:  consts.StatusOK,
			Message: "Schedules successfully retrieved",
			Data:    result,
		})
	}
}
