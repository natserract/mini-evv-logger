package logger

import "go.uber.org/fx"

var Module = fx.Module("loggerfx",
	fx.Provide(
		NewLogger,
		fx.Annotate(
			NewLogger,
			fx.As(new(Logger))),
	),
)

var ModuleFunc = func(l Logger) fx.Option {
	return fx.Module(
		"loggerfx",

		fx.Supply(fx.Annotate(l, fx.As(new(Logger))),
			fx.Supply(fx.Annotate(l, fx.As(NewLogger)))),
	)
}
