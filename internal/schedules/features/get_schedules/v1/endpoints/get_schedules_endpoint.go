package endpoints

import (
	"context"

	"github.com/cloudwego/hertz/pkg/app"
	"github.com/natserract/mini-evv-logger/internal/schedules/contracts/params"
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

	}
}
