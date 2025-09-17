package schedules

import (
	"github.com/natserract/mini-evv-logger/internal/schedules/configuration"
	"go.uber.org/fx"
)

var Module = fx.Module(
	"schedules_fx",
	fx.Invoke(configuration.ConfigureMediator),
	fx.Invoke(configuration.ConfigureEndpoints),
)
