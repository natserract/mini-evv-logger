package tasks

import (
	"github.com/natserract/mini-evv-logger/internal/tasks/configuration"
	"go.uber.org/fx"
)

var Module = fx.Module(
	"tasks_fx",
	fx.Invoke(configuration.ConfigureMediator),
	fx.Invoke(configuration.ConfigureEndpoints),
)
