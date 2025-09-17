package hertz

import (
	"fmt"

	"github.com/natserract/mini-evv-logger/pkg/http/hertz/contracts"
	"go.uber.org/fx"
)

// when we register multiple handlers with output type `app.HandlerFunc` we get exception `type already provided`, so we should use tags annotation

// AsRoute annotates the given constructor to state that
// it provides a route to the "routes" group.
func AsRoute(handler interface{}, routeGroupName string) interface{} {
	return fx.Annotate(
		handler,
		fx.As(new(contracts.Endpoint)),
		fx.ResultTags(fmt.Sprintf(`group:"%s"`, routeGroupName)),
	)
}

func RegisterEndpoints(endpoints []contracts.Endpoint) {
	for _, endpoint := range endpoints {
		endpoint.MapEndpoint()
	}
}
