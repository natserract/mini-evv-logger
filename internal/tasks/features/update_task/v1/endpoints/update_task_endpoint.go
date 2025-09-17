package endpoints

import (
	"context"
	"fmt"

	"github.com/cloudwego/hertz/pkg/app"
	"github.com/natserract/mini-evv-logger/internal/tasks/contracts/params"
	"github.com/natserract/mini-evv-logger/pkg/http/hertz/contracts"
)

type updateTaskEndpoint struct {
	params.TasksRouteParams
}

func NewUpdateTaskEndpoint(params params.TasksRouteParams) contracts.Endpoint {
	return &updateTaskEndpoint{
		TasksRouteParams: params,
	}
}

func (ep *updateTaskEndpoint) MapEndpoint() {
	ep.TasksGroup.PATCH("/:id", ep.handler())
}

func (ep *updateTaskEndpoint) handler() app.HandlerFunc {
	return func(ctx context.Context, c *app.RequestContext) {
		taskIdParam := c.Param("id")
		if taskIdParam == "" {
			c.Next(ctx)
			return
		}

		taskId := taskIdParam
		fmt.Println(taskId)
	}
}
