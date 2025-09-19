package endpoints

import (
	"context"
	"fmt"

	"github.com/cloudwego/hertz/pkg/app"
	"github.com/cloudwego/hertz/pkg/protocol/consts"
	"github.com/mehdihadeli/go-mediatr"
	"github.com/natserract/mini-evv-logger/internal/tasks/contracts/params"
	"github.com/natserract/mini-evv-logger/internal/tasks/features/update_task/v1/commands"
	"github.com/natserract/mini-evv-logger/internal/tasks/features/update_task/v1/dtos"
	"github.com/natserract/mini-evv-logger/pkg/apiresponse"
	"github.com/natserract/mini-evv-logger/pkg/apperrs"
	"github.com/natserract/mini-evv-logger/pkg/errs"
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
	ep.TasksGroup.POST("/:id/update", ep.handler())
}

func (ep *updateTaskEndpoint) getId(ctx context.Context, c *app.RequestContext) string {
	taskIdParam := c.Param("id")
	if taskIdParam == "" {
		c.Next(ctx)
		return ""
	}

	return taskIdParam
}

func (ep *updateTaskEndpoint) handler() app.HandlerFunc {
	return func(ctx context.Context, c *app.RequestContext) {
		taskId := ep.getId(ctx, c)
		if taskId == "" {
			return
		}

		request := &dtos.UpdateTaskRequestDTO{}
		if err := c.BindAndValidate(request); err != nil {
			ep.Logger.Errorf(fmt.Sprintf("[updateTaskEndpoint_handler.Bind] err: %v", err))
			c.JSON(consts.StatusBadRequest, apiresponse.ErrResponse{
				Code:    errs.ErrInvalidRequest.Error(),
				Status:  consts.StatusBadRequest,
				Message: err.Error(),
			})
			return
		}

		command, err := commands.NewUpdateTask(&commands.UpdateTask{
			ID:    taskId,
			Event: request.Event,
			Notes: request.Notes,
		})
		if err != nil {
			ep.Logger.Errorf(fmt.Sprintf("[updateTaskEndpoint_handler.StructCtx] err: %v", err))
			c.JSON(consts.StatusBadRequest, apiresponse.ErrResponse{
				Code:    errs.ErrInvalidRequest.Error(),
				Status:  consts.StatusBadRequest,
				Message: err.Error(),
			})
			return
		}

		result, err := mediatr.Send[*commands.UpdateTask, *dtos.UpdateTaskResponseDTO](
			ctx,
			command,
		)
		if err != nil {
			apperrs.HTTPError(c, err, ep.Logger)
			return
		}

		c.JSON(consts.StatusOK, apiresponse.OKResponse[*dtos.UpdateTaskResponseDTO]{
			Code:    string(apiresponse.CodeStatusOK),
			Status:  consts.StatusOK,
			Message: "Successfully updated task",
			Data:    result,
		})
	}
}
