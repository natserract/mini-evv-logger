package configuration

import (
	"context"

	"github.com/cloudwego/hertz/pkg/route"
	"github.com/go-playground/validator"
	"github.com/natserract/mini-evv-logger/config"
	"github.com/natserract/mini-evv-logger/internal/tasks/contracts/params"
	updateTaskEndpointV1 "github.com/natserract/mini-evv-logger/internal/tasks/features/update_task/v1/endpoints"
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
			// Route group for /auth
			var g *route.RouterGroup
			r.RouteBuilder().RegisterGroupFunc("/tasks", func(v1 *route.RouterGroup) {
				group := v1.Group("/")
				g = group
			})

			// Register endpoints
			routeParams := params.TasksRouteParams{
				Cfg:        cfg,
				Logger:     logger,
				TasksGroup: g,
				Validator:  validator,
			}
			endpoint := []contracts.Endpoint{
				updateTaskEndpointV1.NewUpdateTaskEndpoint(routeParams),
			}
			hertz.RegisterEndpoints(endpoint)

			return nil
		},
	})
}
