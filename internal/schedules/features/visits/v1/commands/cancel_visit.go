package commands

import (
	validation "github.com/go-ozzo/ozzo-validation"
)

type CancelVisit struct {
	ScheduleID   string
	OccurrenceID string
}

func NewCancelVisit(command *CancelVisit) (*CancelVisit, error) {
	err := command.Validate()
	if err != nil {
		return nil, err
	}

	return command, nil
}

func (dto *CancelVisit) Validate() error {
	return validation.ValidateStruct(dto,
		validation.Field(&dto.ScheduleID, validation.Required),
		validation.Field(&dto.OccurrenceID, validation.Required),
	)
}
