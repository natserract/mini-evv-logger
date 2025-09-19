package commands

import (
	"context"
	"log"
	"testing"

	"github.com/natserract/mini-evv-logger/config"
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

	suite.handler = NewUpdateTaskHandler(suite.config, suite.logger, suite.db, suite.dal)
}

func TestUpdateTaskSuite(t *testing.T) {
	suite.Run(t, new(testUpdateTask))
}

func (suite *testUpdateTask) TestUpdateTaskHandler_Handle() {
	ctx := context.Background()

	suite.Run("Error: Task should be not found", func() {
		resp, err := suite.handler.Handle(ctx, &UpdateTask{
			ID:    "1",
			Event: statemachine.TaskEventStart,
		})
		suite.Error(err)

		appErr, ok := err.(*apperrs.AppError)
		suite.True(ok, "Error should be an AppError")
		suite.Equal("Task not found", appErr.Error())

		suite.Nil(resp)
	})
}
