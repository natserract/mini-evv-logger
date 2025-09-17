package contracts

import (
	hertz "github.com/cloudwego/hertz/pkg/app/server"
	"github.com/cloudwego/hertz/pkg/route"
)

type RouteBuilder struct {
	hertz *hertz.Hertz
}

func NewRouteBuilder(h *hertz.Hertz) *RouteBuilder {
	return &RouteBuilder{hertz: h}
}

func (r *RouteBuilder) RegisterRoutes(builder func(e *hertz.Hertz)) *RouteBuilder {
	builder(r.hertz)

	return r
}

func (r *RouteBuilder) RegisterGroupFunc(groupName string, builder func(g *route.RouterGroup)) *RouteBuilder {
	builder(r.hertz.Group(groupName))

	return r
}

func (r *RouteBuilder) RegisterGroup(groupName string) *RouteBuilder {
	r.hertz.Group(groupName)

	return r
}

func (r *RouteBuilder) Build() *hertz.Hertz {
	return r.hertz
}
