package commands

import (
	"context"
	"time"

	"github.com/cloudwego/hertz/pkg/protocol/consts"
	"github.com/jackc/pgx/v5"
	"github.com/natserract/mini-evv-logger/config"
	"github.com/natserract/mini-evv-logger/internal/tasks/features/update_task/v1/dtos"
	statemachine "github.com/natserract/mini-evv-logger/internal/tasks/state_machine"
	"github.com/natserract/mini-evv-logger/pkg/apperrs"
	"github.com/natserract/mini-evv-logger/pkg/database/postgres"
	"github.com/natserract/mini-evv-logger/pkg/errs"
	"github.com/natserract/mini-evv-logger/pkg/logger"
	"github.com/natserract/mini-evv-logger/schema/postgres/gen"
)

type UpdateTaskHandler struct {
	cfg *config.Config
	log logger.Logger
	db  *postgres.Postgres
	dal gen.Querier
}

func NewUpdateTaskHandler(
	cfg *config.Config,
	log logger.Logger,
	db *postgres.Postgres,
	dal gen.Querier,
) *UpdateTaskHandler {
	return &UpdateTaskHandler{
		cfg: cfg,
		log: log,
		db:  db,
		dal: dal,
	}
}

func (h *UpdateTaskHandler) Handle(ctx context.Context, command *UpdateTask) (*dtos.UpdateTaskResponseDTO, error) {
	user, err := h.dal.GetCurrentUser(ctx, h.db.Db)
	if err != nil {
		if postgres.IsNoRows(err) {
			return nil, apperrs.NewAppError("User not found", errs.ErrServerError, consts.StatusInternalServerError)
		}

		return nil, err
	}

	// Get task
	task, err := h.dal.GetTask(ctx, h.db.Db, command.ID)
	if err != nil {
		if postgres.IsNoRows(err) {
			return nil, apperrs.NewAppError("Task not found", errs.ErrDataNotFound, consts.StatusBadRequest)
		}

		return nil, err
	}

	// Handle task status transition
	state := statemachine.Task{State: string(task.Status)}
	if err := state.TransitionTo(command.Event, func(_ *statemachine.Task, fromState, toState string) error {
		h.log.Infof("Transitioning from %s to %s", fromState, toState)

		if err := h.db.WithTx(ctx, nil, func(tx pgx.Tx) error {
			updateTaskInput := gen.UpdateTaskStatusParams{
				TaskID: task.ID,
				UserID: user.ID,
				Status: gen.TaskStatusEnum(toState),
			}
			if toState == string(gen.TaskStatusEnumCompleted) {
				updateTaskInput.CompletedAt = postgres.TimestamptzFromTime(time.Now())
			} else if toState == string(gen.TaskStatusEnumCancelled) {
				if command.Notes == nil || *command.Notes == "" {
					return apperrs.NewAppError("notes are required for cancel event", errs.ErrInvalidRequest, consts.StatusBadRequest)
				}

				updateTaskInput.CancelledAt = postgres.TimestamptzFromTime(time.Now())
				updateTaskInput.Notes = postgres.StringToText(*command.Notes)
			}

			if _, err := h.dal.UpdateTaskStatus(ctx, tx, updateTaskInput); err != nil {
				return err
			}

			return nil
		}); err != nil {
			h.log.Errorf("Failed to update task status: %v", err)
			return err
		}

		return nil
	}); err != nil {
		return nil, apperrs.NewAppError(err.Error(), errs.ErrInvalidRequest, consts.StatusBadRequest)
	}

	return &dtos.UpdateTaskResponseDTO{
		ID:        task.ID,
		Status:    string(task.Status),
		UpdatedAt: task.UpdatedAt.Time.Format(time.RFC3339),
	}, nil
}
