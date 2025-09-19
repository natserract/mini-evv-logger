package commands

import (
	"fmt"

	validation "github.com/go-ozzo/ozzo-validation"
	statemachine "github.com/natserract/mini-evv-logger/internal/tasks/state_machine"
)

type UpdateTask struct {
	ID    string
	Event string
	Notes string
}

func NewUpdateTask(command *UpdateTask) (*UpdateTask, error) {
	err := command.Validate()
	if err != nil {
		return nil, err
	}

	// Must passing notes
	if command.Event == statemachine.TaskEventCancel {
		if command.Notes == "" {
			return nil, fmt.Errorf("notes are required for cancel event")
		}
	}

	return command, nil
}

func (dto *UpdateTask) Validate() error {
	return validation.ValidateStruct(dto,
		validation.Field(&dto.ID, validation.Required),
		validation.Field(&dto.Event, validation.Required, validation.In(
			statemachine.TaskEventStart,
			statemachine.TaskEventComplete,
			statemachine.TaskEventCancel,
		).Error("Invalid transition or event not found")),
	)
}
