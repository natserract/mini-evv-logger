package hertz

import (
	"context"
	"errors"
	"net/http"

	"github.com/natserract/mini-evv-logger/pkg/http/hertz/config"
	"github.com/natserract/mini-evv-logger/pkg/http/hertz/contracts"
	"github.com/natserract/mini-evv-logger/pkg/logger"
	"go.uber.org/fx"
)

var (
	Module = fx.Module(
		"hertzhttpfx",
		httpProviders,
		httpInvokes,
	)

	// - order is not important in provide
	// - provide can have parameter and will resolve if registered
	// - execute its func only if it requested
	httpProviders = fx.Options(fx.Provide( //nolint:gochecknoglobals
		config.ProvideConfig,
		// https://uber-go.github.io/fx/value-groups/consume.html#with-annotated-functions
		// https://uber-go.github.io/fx/annotate.html
		fx.Annotate(
			NewHertzHttpServer,
			fx.ParamTags(``, ``, `optional:"true"`),
		),
	))

	// - execute after registering all of our provided
	// - they execute by their orders
	// - invokes always execute its func compare to provides that only run when we request for them.
	// - return value will be discarded and can not be provided
	httpInvokes = fx.Options(fx.Invoke(registerHooks)) //nolint:gochecknoglobals
)

var ModuleFunc = func(host string, port string) fx.Option {
	return fx.Module("hertzhttpfx",
		fx.Provide(func() contracts.HertzHttpServer {
			return NewHertzHttpServer(&config.HertzHttpOptions{
				Host: host,
				Port: port,
			})
		}),
		httpInvokes,
	)
}

func registerHooks(
	lc fx.Lifecycle,
	hertzServer contracts.HertzHttpServer,
	logger logger.Logger,
) {
	lc.Append(fx.Hook{
		OnStart: func(ctx context.Context) error {
			// https://github.com/uber-go/fx/blob/v1.20.0/app.go#L573
			// this ctx is just for startup dependencies setup and OnStart callbacks, and it has short timeout 15s, and it is not alive in whole lifetime app
			// if we need an app context which is alive until the app context done we should create it manually here
			go func() {
				if err := hertzServer.RunHttpServer(); !errors.Is(
					err,
					http.ErrServerClosed,
				) {
					// do a fatal for going to OnStop process
					logger.Fatalf(
						"(HertzHttpServer.RunHttpServer) error in running server: {%v}",
						err,
					)
				}
			}()

			return nil
		},
		OnStop: func(ctx context.Context) error {
			// https://github.com/uber-go/fx/blob/v1.20.0/app.go#L573
			// this ctx is just for stopping callbacks or OnStop callbacks, and it has short timeout 15s, and it is not alive in whole lifetime app
			// https://medium.com/@mokiat/proper-http-shutdown-in-go-bd3bfaade0f2
			// When Shutdown is called, Serve, ListenAndServe, and ListenAndServeTLS immediately return ErrServerClosed. Make sure the program doesn’t exit and waits instead for Shutdown to return.
			if err := hertzServer.GracefulShutdown(ctx); err != nil {
				hertzServer.Logger().
					Errorf("error shutting down hertz server: %v", err)
			} else {
				hertzServer.Logger().Info("hertz server shutdown gracefully")
			}
			return nil
		},
	})
}
