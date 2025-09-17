package contracts

import (
	"context"

	"github.com/cloudwego/hertz/pkg/app"
	"github.com/cloudwego/hertz/pkg/app/server"
	"github.com/cloudwego/hertz/pkg/route"
	"github.com/natserract/mini-evv-logger/pkg/http/hertz/config"
	"github.com/natserract/mini-evv-logger/pkg/logger"
)

type HertzHttpServer interface {
	RunHttpServer(configHertz ...func(hertz *server.Hertz)) error
	GracefulShutdown(ctx context.Context) error
	GetHertzInstance() *server.Hertz
	Logger() logger.Logger
	Cfg() *config.HertzHttpOptions
	SetupDefaultMiddlewares()
	RouteBuilder() *RouteBuilder
	AddMiddlewares(middlewares ...app.HandlerFunc)
	ConfigGroup(groupName string, groupFunc func(group *route.RouterGroup))
}
