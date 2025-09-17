package fxapptest

import (
	"context"
	"time"

	"github.com/natserract/mini-evv-logger/pkg/config"
	"github.com/natserract/mini-evv-logger/pkg/environment"
	"github.com/natserract/mini-evv-logger/pkg/logger"
	"go.uber.org/fx"
	"go.uber.org/fx/fxtest"
)

type App struct {
	*fxtest.App

	tb fxtest.TB
}

func NewMockApp(
	tb fxtest.TB,
	options []fx.Option,
) *App {
	var opts []fx.Option
	options = append(options, opts...)

	AppModule := fx.Module("fxtestapp",
		options...,
	)
	duration := 60 * time.Second

	// build phase of container will do in this stage, containing provides and invokes but app not started yet and will be started in the future with `fxApp.Register`
	log := logger.NewLogger("debug", environment.Test)
	fxApp := fxtest.New(
		tb,
		fx.StartTimeout(duration),
		logger.ModuleFunc(log),
		config.ModuleFunc(environment.Test),
		AppModule,
	)

	return &App{
		App: fxApp,
		tb:  tb,
	}
}

// RequireStart calls Start, failing the test if an error is encountered.
// It also sleep 5 seconds to wait for the server to start.
func (app *App) RequireStart() *App {
	if err := app.Start(context.Background()); err != nil {
		app.tb.Errorf("application didn't start cleanly: %v", err)
		app.tb.FailNow()
	}
	time.Sleep(5 * time.Second)
	return app
}

// RequireStop calls Stop, failing the test if an error is encountered.
func (app *App) RequireStop() {
	if err := app.Stop(context.Background()); err != nil {
		app.tb.Errorf("application didn't stop cleanly: %v", err)
		app.tb.FailNow()
	}
}
