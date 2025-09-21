package app

import (
	"context"
	"fmt"
	"time"

	"github.com/cloudwego/hertz/pkg/app"
	"github.com/cloudwego/hertz/pkg/app/middlewares/server/recovery"
	"github.com/cloudwego/hertz/pkg/common/hlog"
	"github.com/cloudwego/hertz/pkg/common/utils"
	"github.com/cloudwego/hertz/pkg/protocol/consts"
	"github.com/getsentry/sentry-go"
	"github.com/go-playground/validator"
	"github.com/hertz-contrib/cors"
	"github.com/hertz-contrib/hertzsentry"
	appconfig "github.com/natserract/mini-evv-logger/config"
	backgroundjobs "github.com/natserract/mini-evv-logger/internal/background_jobs"
	"github.com/natserract/mini-evv-logger/internal/schedules"
	"github.com/natserract/mini-evv-logger/internal/tasks"
	"github.com/natserract/mini-evv-logger/pkg/config"
	"github.com/natserract/mini-evv-logger/pkg/database/postgres"
	"github.com/natserract/mini-evv-logger/pkg/environment"
	"github.com/natserract/mini-evv-logger/pkg/fxapp"
	"github.com/natserract/mini-evv-logger/pkg/http/hertz"
	"github.com/natserract/mini-evv-logger/pkg/http/hertz/contracts"
	"github.com/natserract/mini-evv-logger/pkg/http/hertz/middleware/ratelimiter"
	"github.com/natserract/mini-evv-logger/pkg/logger"
	"github.com/natserract/mini-evv-logger/pkg/logger/external/fxlog"
	"github.com/natserract/mini-evv-logger/pkg/sentryutil"
	"github.com/natserract/mini-evv-logger/schema/postgres/gen"
	"github.com/redis/go-redis/v9"
	"go.uber.org/fx"
)

type App struct {
	// changes the application's start timeout.
	timeoutDuration time.Duration
}

func NewApp() *fx.App {
	app := App{
		timeoutDuration: 30 * time.Second,
	}

	// Configure App
	appModule := fx.Module("appfx",
		app.RegisterSharedModules(),
		app.RegisterFeatureModules(),
		app.RegisterRootEndpoints(),
	)

	env := environment.ConfigAppEnv()
	log := logger.NewLogger("debug", env)
	appFx := fx.New(
		fx.Options(
			fx.StartTimeout(app.timeoutDuration),
			config.ModuleFunc(env),
			logger.ModuleFunc(log),
			fxlog.FxLogger,
			fx.ErrorHook(fxapp.NewFxErrorHandler(log)),
			appModule,
		),
	)

	return appFx
}

func (a *App) RegisterSharedModules() fx.Option {
	return fx.Options(
		appconfig.Module,
		hertz.Module,
		postgres.Module,
		fx.Provide(func(cfg *appconfig.Config, env environment.Environment) *redis.Client {
			url := cfg.RedisURL
			opts, err := redis.ParseURL(url) // use v9
			if err != nil {
				panic(err)
			}

			ctx := context.Background()
			client := redis.NewClient(opts)
			if _, err := client.Ping(ctx).Result(); err != nil {
				panic(err)
			}

			return client
		}),
		fx.Provide(validator.New),
		// Register sqlc querier
		fx.Provide(func() gen.Querier {
			return gen.New()
		}),
	)
}

func (a *App) RegisterFeatureModules() fx.Option {
	return fx.Options(
		backgroundjobs.Module,
		schedules.Module,
		tasks.Module,
	)
}

func (a *App) RegisterRootEndpoints() fx.Option {
	return fx.Invoke(
		func(
			lc fx.Lifecycle,
			server contracts.HertzHttpServer,
			cfg *appconfig.Config,
			env environment.Environment,
			log logger.Logger,
			redisClient *redis.Client,
		) error {
			// Initialize sentry
			lc.Append(fx.Hook{
				OnStart: func(context.Context) error {
					sentryutil.InitSentry(cfg.SentryDsn, "mini-evv-logger", env)
					return nil
				},
				OnStop: func(ctx context.Context) error {
					sentry.Flush(time.Second)

					return nil
				},
			})

			// config root endpoint
			server.RouteBuilder().
				RegisterRoutes(func(h *hertz.Hertz) {
					server.SetupDefaultMiddlewares()

					h.Use(cors.New(cors.Config{
						AllowOrigins: []string{
							"http://localhost:3000",
							"http://localhost:3001",
							"http://localhost:3002",
							"http://localhost:3003",
							"http://localhost:3004",
							"http://localhost:3005",
							"https://mini-evv-logger-ui.vercel.app",
						},
						AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "PATCH", "OPTIONS"},
						AllowHeaders:     []string{"*"},
						MaxAge:           86400,
						ExposeHeaders:    []string{"X-Access-Token", "X-Refresh-Token"},
						AllowCredentials: true,
					}))

					h.Use(hertzsentry.NewSentry(
						hertzsentry.WithSendRequest(true),
						hertzsentry.WithRePanic(true),
					))

					// Rate limiter
					// Maximum of 30 requests are allowed every 10 seconds for a user
					h.Use(ratelimiter.RateLimiterMiddleware(log, redisClient, ratelimiter.RateLimiterMiddlewareOptions{
						Count:  30,
						Period: 10 * time.Second,
					}))

					// Recovery with sentry handler
					h.Use(recovery.Recovery(recovery.WithRecoveryHandler(
						func(ctx context.Context, c *app.RequestContext, err interface{}, stack []byte) {
							// send sentry
							sentryutil.SentryErrorWithContext(err.(error), c)
							hlog.SystemLogger().CtxErrorf(ctx, "[Recovery] err=%v\nstack=%s", err, stack)
							c.AbortWithStatus(consts.StatusInternalServerError)
						},
					)))

					h.GET("", func(ctx context.Context, c *app.RequestContext) {
						c.String(consts.StatusOK,
							fmt.Sprintf(
								"%s is running...",
								cfg.AppOptions.GetMicroserviceNameUpper(),
							),
						)
					})

					h.GET("/health", func(ctx context.Context, c *app.RequestContext) {
						c.JSON(consts.StatusOK, utils.H{
							"status":  "ok",
							"version": 1,
						})
					})
				})

			return nil
		},
	)
}
