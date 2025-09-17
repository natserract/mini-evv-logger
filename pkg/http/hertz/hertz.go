package hertz

import (
	"context"
	"fmt"
	"os"

	"github.com/cloudwego/hertz/pkg/app"
	"github.com/cloudwego/hertz/pkg/app/server"
	"github.com/cloudwego/hertz/pkg/network/standard"
	"github.com/cloudwego/hertz/pkg/route"
	"github.com/google/uuid"
	"github.com/hertz-contrib/requestid"
	"github.com/natserract/mini-evv-logger/pkg/constants"
	"github.com/natserract/mini-evv-logger/pkg/http/hertz/config"
	"github.com/natserract/mini-evv-logger/pkg/http/hertz/contracts"
	"github.com/natserract/mini-evv-logger/pkg/logger"
)

type Hertz = server.Hertz

type hertzHttpServer struct {
	hertz        *Hertz
	config       *config.HertzHttpOptions
	log          logger.Logger
	routeBuilder *contracts.RouteBuilder
}

func NewHertzHttpServer(
	config *config.HertzHttpOptions,
) contracts.HertzHttpServer {
	h := server.Default(
		server.WithHostPorts(fmt.Sprintf("%s:%v", config.Host, config.Port)),
		server.WithTransport(standard.NewTransporter),
		server.WithMaxRequestBodySize(50*1024*1024), // 50mb
	)

	return &hertzHttpServer{
		hertz:        h,
		config:       config,
		routeBuilder: contracts.NewRouteBuilder(h),
	}
}

func (s *hertzHttpServer) RunHttpServer(
	configHertz ...func(hertz *server.Hertz),
) error {
	s.hertz.GetOptions().ReadTimeout = constants.ReadTimeout
	s.hertz.GetOptions().WriteTimeout = constants.WriteTimeout

	if len(configHertz) > 0 {
		hertzFunc := configHertz[0]
		if hertzFunc != nil {
			configHertz[0](s.hertz)
		}
	}

	return s.hertz.Run()
}

func (s *hertzHttpServer) Logger() logger.Logger {
	return s.log
}

func (s *hertzHttpServer) Cfg() *config.HertzHttpOptions {
	return s.config
}

func (s *hertzHttpServer) RouteBuilder() *contracts.RouteBuilder {
	return s.routeBuilder
}

func (s *hertzHttpServer) ConfigGroup(
	groupName string,
	groupFunc func(group *route.RouterGroup),
) {
	groupFunc(s.hertz.Group(groupName))
}

func (s *hertzHttpServer) AddMiddlewares(middlewares ...app.HandlerFunc) {
	if len(middlewares) > 0 {
		s.hertz.Use(middlewares...)
	}
}

func (s *hertzHttpServer) GracefulShutdown(ctx context.Context) error {
	err := s.hertz.Shutdown(ctx)
	if err != nil {
		return err
	}

	return nil
}

func (s *hertzHttpServer) SetupDefaultMiddlewares() {
	s.hertz.Use(requestid.New(
		requestid.WithGenerator(func(ctx context.Context, c *app.RequestContext) string {
			hostname, _ := os.Hostname() //nolint
			uid := uuid.New()

			return fmt.Sprintf("%s-%s", hostname, uid)
		}),
		requestid.WithCustomHeaderStrKey("Davvel-X-RequestId"),
	))
}

func (s *hertzHttpServer) GetHertzInstance() *server.Hertz {
	return s.hertz
}
