package configuration

import (
	"context"

	"github.com/cloudwego/hertz/pkg/route"
	"github.com/go-playground/validator"
	"github.com/natserract/mini-evv-logger/config"
	"github.com/natserract/mini-evv-logger/internal/schedules/contracts/params"
	getScheduleEndpointV1 "github.com/natserract/mini-evv-logger/internal/schedules/features/get_schedule/v1/endpoints"
	getSchedulesEndpointV1 "github.com/natserract/mini-evv-logger/internal/schedules/features/get_schedules/v1/endpoints"
	getScheduleStatsEndpointV1 "github.com/natserract/mini-evv-logger/internal/schedules/features/get_stats/v1/endpoints"
	visitsEndpointV1 "github.com/natserract/mini-evv-logger/internal/schedules/features/visits/v1/endpoints"
	"github.com/natserract/mini-evv-logger/pkg/database/postgres"
	"github.com/natserract/mini-evv-logger/pkg/http/hertz"
	"github.com/natserract/mini-evv-logger/pkg/http/hertz/contracts"
	"github.com/natserract/mini-evv-logger/pkg/logger"
	"github.com/natserract/mini-evv-logger/schema/postgres/gen"
	"go.uber.org/fx"
)

func ConfigureEndpoints(
	lc fx.Lifecycle,
	r contracts.HertzHttpServer,
	cfg *config.Config,
	logger logger.Logger,
	validator *validator.Validate,
	db *postgres.Postgres,
	dal gen.Querier,
) {
	lc.Append(fx.Hook{
		OnStart: func(ctx context.Context) error {
			// Route group for /v1
			var g *route.RouterGroup
			r.RouteBuilder().RegisterGroupFunc("/v1", func(v1 *route.RouterGroup) {
				group := v1.Group("/schedules")
				g = group
			})

			// Register endpoints
			routeParams := params.SchedulesRouteParams{
				Cfg:            cfg,
				Logger:         logger,
				SchedulesGroup: g,
				Validator:      validator,
			}
			endpoint := []contracts.Endpoint{
				getScheduleStatsEndpointV1.NewGetScheduleStatsEndpoint(routeParams),
				getSchedulesEndpointV1.NewGetSchedulesEndpoint(routeParams),
				getScheduleEndpointV1.NewGetScheduleEndpoint(routeParams),
				visitsEndpointV1.NewStartVisitEndpoint(routeParams),
				visitsEndpointV1.NewEndVisitEndpoint(routeParams),
				visitsEndpointV1.NewCancelVisitEndpoint(routeParams),
			}
			hertz.RegisterEndpoints(endpoint)

			return nil
		},
	})
}
