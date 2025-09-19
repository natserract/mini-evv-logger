package commands

import (
	"context"
	"fmt"
	"log"
	"sync"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/natserract/mini-evv-logger/config"
	"github.com/natserract/mini-evv-logger/internal/tasks/features/update_task/v1/dtos"
	statemachine "github.com/natserract/mini-evv-logger/internal/tasks/state_machine"
	"github.com/natserract/mini-evv-logger/pkg/apperrs"
	"github.com/natserract/mini-evv-logger/pkg/database/postgres"
	"github.com/natserract/mini-evv-logger/pkg/environment"
	"github.com/natserract/mini-evv-logger/pkg/logger"
	"github.com/natserract/mini-evv-logger/pkg/testutil"
	"github.com/natserract/mini-evv-logger/schema/postgres/gen"
	"github.com/stretchr/testify/suite"
)

type testUpdateTask struct {
	suite.Suite
	db      *postgres.Postgres
	dal     gen.Querier
	config  *config.Config
	logger  logger.Logger
	handler *UpdateTaskHandler

	userID string
	taskID string
}

func (suite *testUpdateTask) SetupSuite() {
	env := environment.ConfigAppEnv()
	suite.config = config.MustNewConfig(env)
	suite.dal = gen.New()
	suite.logger = logger.NewLogger("debug", env)

	// Get shared test DB (setup and migrations happen only once)
	var err error
	suite.db, err = testutil.SetupTestDB()
	if err != nil {
		log.Fatalf("Could not set up test DB: %s", err)
	}

	// Setup user
	user, err := suite.dal.GetCurrentUser(context.Background(), suite.db.Db)
	suite.NoError(err)
	suite.userID = user.ID

	// Get task
	task, err := getTaskInProgress(context.Background(), suite.db.Db)
	suite.NoError(err)
	suite.taskID = task.ID

	suite.handler = NewUpdateTaskHandler(suite.config, suite.logger, suite.db, suite.dal)
}

func TestUpdateTaskSuite(t *testing.T) {
	suite.Run(t, new(testUpdateTask))
}

func (suite *testUpdateTask) TestUpdateTaskHandler_Handle() {
	ctx := context.Background()

	suite.Run("Successful transition from Not Started to In Progress", func() {
		// Setup
		_, err := suite.db.Db.Exec(ctx, `UPDATE tasks SET status = $1, notes = NULL, cancelled_at = NULL WHERE id = $2`,
			string(gen.TaskStatusEnumNotStarted), suite.taskID)
		suite.NoError(err)

		resp, err := suite.handler.Handle(ctx, &UpdateTask{
			ID:    suite.taskID,
			Event: statemachine.TaskEventStart,
		})
		suite.NoError(err)
		suite.NotNil(resp)

		// Check stored task
		task, err := suite.dal.GetTask(ctx, suite.db.Db, resp.ID)
		suite.NoError(err)
		suite.Equal(string(gen.TaskStatusEnumInProgress), string(task.Status))
	})

	suite.Run("Error: invalid event from not_started to completed", func() {
		// Setup
		_, err := suite.db.Db.Exec(ctx, `UPDATE tasks SET status = $1, notes = NULL, cancelled_at = NULL WHERE id = $2`,
			string(gen.TaskStatusEnumNotStarted), suite.taskID)
		suite.NoError(err)

		resp, err := suite.handler.Handle(ctx, &UpdateTask{
			ID:    suite.taskID,
			Event: statemachine.TaskEventComplete,
		})
		suite.Error(err)
		appErr, ok := err.(*apperrs.AppError)
		suite.True(ok, "Error should be an AppError")
		suite.Equal(
			"invalid event complete for state not_started",
			appErr.Error(),
		)
		suite.Nil(resp)
	})

	suite.Run("Error: missing notes for cancel event", func() {
		// Setup
		_, err := suite.db.Db.Exec(ctx, `UPDATE tasks SET status = $1, notes = NULL, cancelled_at = NULL WHERE id = $2`,
			string(gen.TaskStatusEnumInProgress), suite.taskID)
		suite.NoError(err)

		resp, err := suite.handler.Handle(ctx, &UpdateTask{
			ID:    suite.taskID,
			Event: statemachine.TaskEventCancel,
		})
		suite.logger.Error(err)
		suite.Error(err)
		suite.Equal(
			"notes are required for cancel event",
			err.Error(),
		)
		suite.Nil(resp)
	})

	suite.Run("Concurrency: Multiple simultaneous updates", func() {
		// Setup: Set task to in_progress state
		_, err := suite.db.Db.Exec(ctx, `UPDATE tasks SET status = $1, notes = NULL, cancelled_at = NULL WHERE id = $2`,
			string(gen.TaskStatusEnumInProgress), suite.taskID)
		suite.NoError(err)

		const numGoroutines = 10
		var wg sync.WaitGroup
		results := make([]struct {
			resp *dtos.UpdateTaskResponseDTO
			err  error
		}, numGoroutines)

		// Launch multiple goroutines attempting to complete the task simultaneously
		for i := 0; i < numGoroutines; i++ {
			wg.Add(1)
			go func(index int) {
				defer wg.Done()
				resp, err := suite.handler.Handle(ctx, &UpdateTask{
					ID:    suite.taskID,
					Event: statemachine.TaskEventComplete,
				})
				results[index] = struct {
					resp *dtos.UpdateTaskResponseDTO
					err  error
				}{resp: resp, err: err}
			}(i)
		}

		// Wait for all goroutines to complete
		wg.Wait()

		// Analyze results
		var successCount int
		var errorCount int

		for _, result := range results {
			if result.err == nil && result.resp != nil {
				successCount++
			} else {
				errorCount++
			}
		}

		// Verify that at least one operation succeeded
		suite.Greater(successCount, 0, "At least one update should succeed")

		// If there were race conditions, some operations might fail
		// The total should equal the number of goroutines
		suite.Equal(numGoroutines, successCount+errorCount, "All operations should be accounted for")

		// Verify final task state is consistent
		finalTask, err := suite.dal.GetTask(ctx, suite.db.Db, suite.taskID)
		suite.NoError(err)
		suite.Equal(string(gen.TaskStatusEnumCompleted), string(finalTask.Status), "Task should be in completed state")
		suite.True(finalTask.CompletedAt.Valid, "CompletedAt should be set")
	})
}

type getTaskRow struct {
	ID          string             `json:"id"`
	ScheduleID  string             `json:"schedule_id"`
	Name        string             `json:"name"`
	Description string             `json:"description"`
	Status      gen.TaskStatusEnum `json:"status"`
	CompletedAt pgtype.Timestamptz `json:"completed_at"`
	CancelledAt pgtype.Timestamptz `json:"cancelled_at"`
	Notes       pgtype.Text        `json:"notes"`
	CreatedAt   pgtype.Timestamptz `json:"created_at"`
	UpdatedAt   pgtype.Timestamptz `json:"updated_at"`
}

// GetTaskInProgress retrieves one task with status 'in_progress' using pgxpool.Pool
func getTaskInProgress(ctx context.Context, db postgres.DBTX) (*getTaskRow, error) {
	query := `
		SELECT id, schedule_id, name, description, status, completed_at, cancelled_at, notes, created_at, updated_at
		FROM tasks
		WHERE status = 'in_progress'
		LIMIT 1
	`
	var task getTaskRow
	err := db.QueryRow(ctx, query).Scan(
		&task.ID,
		&task.ScheduleID,
		&task.Name,
		&task.Description,
		&task.Status,
		&task.CompletedAt,
		&task.CancelledAt,
		&task.Notes,
		&task.CreatedAt,
		&task.UpdatedAt,
	)
	if err == pgx.ErrNoRows {
		return nil, nil // No task found; return nil without error
	}
	if err != nil {
		return nil, fmt.Errorf("failed to query task: %w", err)
	}
	return &task, nil
}
