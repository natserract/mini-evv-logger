package params

import (
	"github.com/cloudwego/hertz/pkg/route"
	"github.com/go-playground/validator"
	"github.com/natserract/mini-evv-logger/config"
	"github.com/natserract/mini-evv-logger/pkg/logger"
)

type SchedulesRouteParams struct {
	Cfg            *config.Config
	Logger         logger.Logger
	SchedulesGroup *route.RouterGroup
	Validator      *validator.Validate
}
